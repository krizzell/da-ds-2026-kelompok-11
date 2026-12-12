"""Exercise the actual PG003 HTTP lifecycle on a disposable local MongoDB instance."""
import argparse
from contextlib import contextmanager
from functools import partial
import json
import os
from pathlib import Path
import secrets
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.error
import urllib.request
from urllib.parse import urlencode

ROOT = Path(__file__).resolve().parents[1]
BACKEND = ROOT / 'app' / 'backend'

def unused_port():
    with socket.socket() as listener:
        listener.bind(('127.0.0.1', 0))
        return listener.getsockname()[1]

@contextmanager
def running(cmd, cwd):
    process = subprocess.Popen(cmd, cwd=cwd, stdout=subprocess.DEVNULL)
    try:
        yield process
    finally:
        process.terminate()
        try:
            process.wait(timeout=20)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()

op = urllib.request.build_opener(urllib.request.ProxyHandler({}))

def request(base, path, token=None, data=None, deny=False):
    headers = {'Content-Type': 'application/json'}
    if token:
        headers['Authorization'] = 'Bearer ' + token
    req = urllib.request.Request(base + path, headers=headers, data=json.dumps(data).encode() if data is not None else None)
    try:
        with op.open(req, timeout=30) as resp:
            out = json.load(resp)
    except urllib.error.HTTPError as e:
        if deny and e.code in (400, 403, 409):
            return
        raise ValueError((path, e.code, e.read().decode())) from e
    assert not deny, path
    return out


def scenario(call, pw):
    h = call('/auth/login', data={'email': 'balige@hkbp.test', 'password': pw['BALIGE']})['token']
    c = call('/auth/login', data={'email': 'pusat@hkbp.test', 'password': pw['PUSAT']})['token']
    local = '/keuangan/huria'
    central = '/keuangan/pusat'
    month = '2026-11'
    hid = 'H-1657'

    def fin():
        return call(local + '/finance', h)

    def review():
        return call(central + '/reporting/review?' + urlencode({'month': month, 'huriaId': hid}), c)['review']

    def report(week, amt, mode='create', deny=False):
        f = fin()['finance']
        return call(local + '/commands/report', h, {'version': f['version'], 'week': week, 'kind': 'PEMASUKAN', 'mode': mode, 'rows': [{'id': 'I-1A', 'amount': amt, 'checked': True}]}, deny)
    for day in [1, 8, 15, 22, 29]:
        report(f'{month}-{day:02d}', 100000)
    cash = fin()['balance']['cash']
    assert cash == 525000, cash
    r = review()
    assert r['canApprove'] and r['reportedCentral'] == 275000
    body = {'version': r['version'], 'reviewToken': r['reviewToken'], 'huriaId': hid, 'month': month}
    call(central + '/reporting/approve', c, body)
    assert review()['acceptedCentral'] == 275000 and fin()['balance']['cash'] == cash
    call(central + '/reporting/approve', c, body)
    assert review()['acceptedCentral'] == 275000
    report(month + '-01', 120000, 'update', True)
    call(central + '/reporting/reopen', c, {'version': review()['version'], 'huriaId': hid, 'month': month, 'reason': 'QA koreksi laporan'})
    assert review()['acceptedCentral'] is None
    report(month + '-01', 120000, 'update')
    r = review()
    call(central + '/reporting/approve', c, dict(body, version=r['version'], reviewToken=r['reviewToken']))
    assert review()['acceptedCentral'] == 286000 and fin()['balance']['cash'] == 534000
    dash = call(central + '/dashboard', c, {'period': month, 'endYear': 2027, 'huriaIds': [hid]})
    assert dash['totalKpi']['current'] == 286000
    target = call(central + '/target?huriaId=H-1657&endYear=2027', c)
    call(central + '/target/set', c, {'huriaId': hid, 'endYear': 2027, 'version': target['version'], 'amount': 750000, 'reason': 'Uji alur QA'})
    assert call(central + '/target/cycles?huriaId=H-1657', c)['cycles'][0]['amount'] == 750000
    events = call(central + '/decision-history?huriaId=' + hid, c)['events']
    approvals = [e for e in events if e['action'] == 'central-approve']
    assert len(approvals) == 2

    def old_amount(e):
        return call(central + '/decision-revision?huriaId=' + hid + '&version=' + str(e['version']), c)['amount']
    assert [old_amount(e) for e in approvals] == [286000, 275000]
    assert old_amount(next((e for e in events if e['action'] == 'central-target'))) == 750000
    call(local + '/finance', c, deny=True)
    call(central + '/forecast?huriaId=H-1657', h, deny=True)
    print('E2E PASS: 5 laporan; kas 525000; penerimaan 275000; approve berulang; kunci; reopen; koreksi; approve ulang; kas 534000; penerimaan 286000; dashboard, target, RBAC.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--mongod', default=shutil.which('mongod'), help='Path to the local MongoDB server binary')
    parser.add_argument('--bin-dir', type=Path, help='Optional directory with prebuilt initialize and serve binaries')
    options = parser.parse_args()
    if not options.mongod:
        parser.error('Sertakan --mongod dengan path ke mongod.exe atau tambahkan mongod ke PATH.')
    with tempfile.TemporaryDirectory(prefix='pg003-qa-') as temp:
        work = Path(temp)
        suffix = '.exe' if os.name == 'nt' else ''
        binaries = {}
        for name, cmd in [('serve','serve-final'),('initialize','initialize-final')]:
            binary = (options.bin_dir or work).resolve() / (name + suffix)
            if not options.bin_dir:
                subprocess.run(['go','build','-o',binary,'./cmd/'+cmd],cwd=BACKEND,check=True)
            binaries[name] = binary
        db_dir = work / 'data'
        db_dir.mkdir()
        mongo_port = unused_port()
        command = [options.mongod,'--dbpath',str(db_dir),'--bind_ip','127.0.0.1','--port',str(mongo_port),
                   '--logpath',str(work/'mongo.log'),'--setParameter','diagnosticDataCollectionEnabled=false']
        if os.name != 'nt':
            command.append('--nounixsocket')
        with running(command, work) as mongo:
            for attempt in range(120):
                if mongo.poll() is not None:
                    raise RuntimeError('MongoDB uji berhenti saat startup. '+(work/'mongo.log').read_text(errors='replace')[-1200:])
                try:
                    with socket.create_connection(('127.0.0.1',mongo_port),timeout=1):
                        break
                except OSError:
                    time.sleep(0.25)
            else:
                raise RuntimeError('MongoDB uji belum siap.')
            port = unused_port()
            cfg = work/'test.env'
            cfg.write_text(f'HKBP_FINAL_MONGO_URI=mongodb://127.0.0.1:{mongo_port}\n'
                           f'HKBP_FINAL_DB=hkbp_pg003_qa_{secrets.token_hex(6)}\nHKBP_BACKEND_PORT={port}\n')
            pw = {key:secrets.token_hex(16) for key in ('BALIGE','PUSAT','SIMAREMARE')}
            env = {**os.environ, **{'HKBP_FINAL_'+k+'_PASSWORD':v for k,v in pw.items()}}
            subprocess.run([binaries['initialize'],'-config',cfg,'-mode','initialize','-balige-opening','300000',
                            '-simaremare-opening','300000'], cwd=BACKEND,env=env,check=True)
            call = partial(request, f'http://127.0.0.1:{port}/api')
            with running([binaries['serve'],'-config',cfg],BACKEND) as server:
                for attempt in range(100):
                    if server.poll() is not None:
                        raise RuntimeError('Server uji berhenti saat startup.')
                    try:
                        call('/health')
                        break
                    except OSError:
                        time.sleep(.2)
                else:
                    raise RuntimeError('API uji belum siap.')
                scenario(call,pw)

if __name__ == '__main__':
    main()
