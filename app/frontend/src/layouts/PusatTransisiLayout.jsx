import { useState, useEffect, useCallback, useMemo } from 'react';
import { Building2, Landmark, Wallet } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { getPusat, errorText } from '../api/keuanganApi';
import { Sidebar } from '../components/pusat/Sidebar';
import { Card, Input, Button, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Badge } from '../components/ui';
import { PageHeading, Loading, Problem, KPI } from '../components/huria/keuangan/Shared';
import { MasterDirectory } from '../components/wilayah/MasterDirectory';
import { DataTabelPage } from '../pages/pusat/DataTabelPage';
import { wibMonth, money, sumKnown, monthLabel } from '../lib/keuangan';

export default function PusatTransisiLayout() {
    const { logout } = useAuth(),
        [month, setMonth] = useState(wibMonth),
        [collapsed, setCollapsed] = useState(false),
        [mobile, setMobile] = useState(false),
        [path, setPath] = useState('/'),
        [retry, setRetry] = useState(0),
        [state, setState] = useState({ key: '', rows: [], error: '' });

    const normalizeSubpath = useCallback((p = '/') => {
        if (p.startsWith('/wilayah')) return p;
        if (p.startsWith('/data-tabel')) return '/data-tabel';
        return '/';
    }, []);

    const navigate = useCallback((p) => {
        const next = normalizeSubpath(p);
        window.history.pushState({}, '', `/pusat${next === '/' ? '' : next}`);
        setPath(next);
    }, [normalizeSubpath]);

    useEffect(() => {
        const sync = () => {
            const raw = window.location.pathname.replace(/^\/pusat(?=\/|$)/, '');
            const next = normalizeSubpath(raw || '/');
            setPath(next);
            const expectedUrl = `/pusat${next === '/' ? '' : next}`;
            if (window.location.pathname !== expectedUrl) {
                window.history.replaceState({}, '', expectedUrl);
            }
        };
        sync();
        window.addEventListener('popstate', sync);
        return () => window.removeEventListener('popstate', sync);
    }, [normalizeSubpath]);

    const key = `${month}:${retry}`;
    useEffect(() => {
        let live = true;
        getPusat(month)
            .then((rows) => {
                if (live) setState({ key, rows, error: '' });
            })
            .catch((e) => {
                if (live) setState({ key, rows: [], error: errorText(e) });
            });
        return () => {
            live = false;
        };
    }, [month, key]);

    const rows = state.key === key ? state.rows : [];
    const active = path.startsWith('/wilayah')
        ? 'perbandingan'
        : path.startsWith('/data-tabel')
        ? 'data-tabel'
        : 'dashboard';

    // Bangun struktur wilayahData sederhana dari rows agar DataTabelPage bisa merender data & uji ekspor
    const previewWilayahData = useMemo(() => {
        const tanggalSample = `${month}-04`;
        return [
            {
                Pusat: {
                    Distrik: [
                        {
                            IdDistrik: 'D-TRANSISI',
                            NamaDistrik: 'Distrik Transisi (Simulasi)',
                            Resort: [
                                {
                                    IdResort: 'R-TRANSISI',
                                    NamaResort: 'Resort Transisi',
                                    Huria: rows.map((r, idx) => {
                                        const gross = Number(r.gross) || 0;
                                        const local = Number(r.local) || 0;
                                        const central = Number(r.central) || 0;
                                        const p1a = Math.round(central * 0.6);
                                        const p1b = central - p1a;
                                        const p2a = Math.round(local * 0.7);
                                        const p2b = Math.max(0, local - p2a);

                                        return {
                                            IdHuria: r.id || `H-${idx + 1}`,
                                            NamaHuria: r.huria || `Huria ${idx + 1}`,
                                            SesiIbadah: [
                                                {
                                                    IdSesi: `S-${idx + 1}`,
                                                    NamaSesi: 'Ibadah Minggu (Simulasi)',
                                                    Tanggal: tanggalSample,
                                                    JumlahHadir: 150 + idx * 25,
                                                    Pelean: [
                                                        { Jenis: '1a', Nominal: p1a },
                                                        { Jenis: '1b', Nominal: p1b },
                                                        { Jenis: '2a', Nominal: p2a },
                                                        { Jenis: '2b', Nominal: p2b },
                                                    ],
                                                },
                                            ],
                                            PemasukanJemaat: gross > 0 ? [
                                                {
                                                    IdTransaksi: `T-${idx + 1}`,
                                                    Tanggal: tanggalSample,
                                                    IdKategori: 'K-01',
                                                    Nominal: gross,
                                                    Keterangan: `Rekap ${monthLabel(month)} (Simulasi)`,
                                                },
                                            ] : [],
                                            SetoranPusat: central > 0 ? [
                                                {
                                                    IdSetoran: `SP-${idx + 1}`,
                                                    Periode: month,
                                                    TanggalSetor: `${month}-11`,
                                                    TotalSetoran: central,
                                                    Keterangan: `Alokasi Pusat ${monthLabel(month)}`,
                                                },
                                            ] : [],
                                            KategoriPemasukan: [
                                                { IdKategori: 'K-01', NamaKategori: 'Pelean Minggu', IdKategoriInduk: '-' },
                                            ],
                                            Lunggu: [],
                                            AlokasiTransaksi: [],
                                            RincianSetoranPusat: [],
                                        };
                                    }),
                                },
                            ],
                        },
                    ],
                },
            },
        ];
    }, [rows, month]);

    const previewFilters = useMemo(() => {
        const [yr, mo] = String(month || '').split('-');
        return {
            tahun: yr || '',
            bulan: mo || '',
        };
    }, [month]);

    const headerTitle =
        active === 'perbandingan'
            ? 'Wilayah'
            : active === 'data-tabel'
            ? 'Data Tabel'
            : 'Rekap transisi';

    return (
        <div className="min-h-screen flex bg-canvas font-sans text-ink">
            <Sidebar
                availableTabs={['dashboard', 'perbandingan']}
                activeTab={active === 'perbandingan' ? 'perbandingan' : 'dashboard'}
                onSelectTab={(t) => navigate(t === 'perbandingan' ? '/wilayah' : '/')}
                isCollapsed={collapsed}
                onToggleCollapse={() => setCollapsed((v) => !v)}
                isMobileOpen={mobile}
                onCloseMobile={() => setMobile(false)}
            />
            <div className="flex-1 min-w-0">
                <header className="flex items-center justify-between gap-2 p-4 bg-surface border-b border-line sticky top-0 z-30">
                    <div className="flex gap-2 items-center">
                        <Button variant="outline" className="md:hidden" onClick={() => setMobile(true)}>Menu</Button>
                        <b>Pusat HKBP / {headerTitle}</b>
                    </div>
                    <Button variant="outline" onClick={logout}>Keluar</Button>
                </header>
                <main className="p-5 sm:p-7 lg:p-8 flex flex-col gap-5">
                    <div className="rounded-xl border border-primary-100 bg-primary-50 p-4 text-sm text-primary">
                        Workspace transisi. Fitur Pusat lengkap belum dikembangkan; API lama tidak diaktifkan oleh backend baru. Data finansial berikut adalah simulasi.
                    </div>
                    {active === 'perbandingan' ? (
                        <MasterDirectory key={path} path={path} onNavigate={navigate} />
                    ) : active === 'data-tabel' ? (
                        <DataTabelPage wilayahData={previewWilayahData} filters={previewFilters} />
                    ) : (
                        <>
                            <PageHeading
                                title="Rekap Alokasi Pusat"
                                subtitle="Rekap dua Huria yang memiliki data simulasi. Alokasi tidak sama dengan pembayaran setoran."
                                actions={
                                    <Input
                                        type="month"
                                        aria-label="Bulan"
                                        min="2024-01"
                                        max={wibMonth()}
                                        value={month}
                                        onChange={(e) => {
                                            if (e.target.value) setMonth(e.target.value);
                                        }}
                                    />
                                }
                            />
                            <h2 className="font-bold text-lg">{monthLabel(month)}</h2>
                            {state.key !== key ? (
                                <Loading />
                            ) : state.error ? (
                                <Problem error={state.error} retry={() => setRetry((n) => n + 1)} />
                            ) : (
                                <>
                                    <div className="grid sm:grid-cols-3 gap-4">
                                        <KPI label="Huria tersedia" value={rows.length} icon={Building2} />
                                        <KPI label="Total pemasukan tercatat" value={money(sumKnown(rows.map((r) => r.gross)))} icon={Wallet} />
                                        <KPI primary label="Alokasi Pusat tercatat" value={money(sumKnown(rows.map((r) => r.central)))} icon={Landmark} />
                                    </div>
                                    <Card>
                                        <Table>
                                            <TableHeader>
                                                <TableRow>
                                                    {['Huria', 'Total pemasukan', 'Bagian Huria', 'Alokasi Pusat', 'Laporan pemasukan', 'Status'].map((h) => (
                                                        <TableHead key={h}>{h}</TableHead>
                                                    ))}
                                                </TableRow>
                                            </TableHeader>
                                            <TableBody>
                                                {rows.map((r) => (
                                                    <TableRow key={r.id}>
                                                        <TableCell>{r.huria}</TableCell>
                                                        <TableCell>{money(r.gross)}</TableCell>
                                                        <TableCell>{money(r.local)}</TableCell>
                                                        <TableCell>{money(r.central)}</TableCell>
                                                        <TableCell>{r.reported}/{r.expected}</TableCell>
                                                        <TableCell>
                                                            <Badge variant={r.closed ? 'muted' : 'primary'}>
                                                                {r.closed ? 'Ditutup' : 'Terbuka'}
                                                            </Badge>
                                                        </TableCell>
                                                    </TableRow>
                                                ))}
                                            </TableBody>
                                        </Table>
                                    </Card>
                                </>
                            )}
                        </>
                    )}
                </main>
            </div>
        </div>
    );
}