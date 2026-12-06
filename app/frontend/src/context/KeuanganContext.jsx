import { createContext, useContext, useState, useEffect, useCallback, useRef } from 'react';
import { getFinance, getMonth, changeFinance, errorText } from '../api/keuanganApi';
import { wibMonth } from '../lib/keuangan';
const Context = createContext(null);
export function KeuanganProvider({ children }) {
    const [data, setData] = useState(null);
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(true);
    const [month, setMonth] = useState(wibMonth);
    const [busy, setBusy] = useState(false);
    const [notice, setNotice] = useState('');
    const lock = useRef(false);
    const sequence = useRef(0);
    const refresh = useCallback(async () => {
        const id = ++sequence.current;
        setLoading(true);
        setError('');
        try {
            const result = await getFinance();
            if (id !== sequence.current)
                return;
            setData(result);
            setMonth(m => m < result.finance.start.slice(0, 7) || m > result.today.slice(0, 7) ? result.today.slice(0, 7) : m);
        }
        catch (e) {
            if (id === sequence.current)
                setError(errorText(e));
            throw e;
        }
        finally {
            if (id === sequence.current)
                setLoading(false);
        }
    }, []);
    useEffect(() => { refresh().catch(() => { }); return () => { sequence.current++; }; }, [refresh]);
    const mutate = async (action, fields, version = data?.finance.version) => {
        if (lock.current)
            throw new Error('Permintaan lain sedang diproses.');
        lock.current = true;
        setBusy(true);
        ++sequence.current; // invalidate an earlier read
        setLoading(false);
        try {
            const result = await changeFinance(action, { ...fields, version });
            setData(result);
            setNotice('Perubahan berhasil disimpan.');
            return result;
        }
        catch (e) {
            if (e.response?.status === 409 || !e.response || e.response.status >= 500) {
                await refresh().catch(() => { });
                throw new Error(`${errorText(e)}. Data dimuat ulang; tutup form dan periksa hasil sebelum mencoba lagi.`);
            }
            throw e;
        }
        finally {
            lock.current = false;
            setBusy(false);
        }
    };
    return <Context.Provider value={{ data, error, loading, refresh, month, setMonth, busy, mutate, notice, setNotice }}>{children}</Context.Provider>;
}
export const useKeuangan = () => useContext(Context);
export function useMonth(month) {
    const { data } = useKeuangan();
    const [state, setState] = useState({ key: '', value: null, error: '' });
    const [retry, setRetry] = useState(0);
    const key = `${month}:${data?.finance.version}:${retry}`;
    useEffect(() => {
        let live = true;
        getMonth(month).then(value => { if (live)
            setState({ key, value, error: '' }); }).catch(e => { if (live)
            setState({ key, value: null, error: errorText(e) }); });
        return () => { live = false; };
    }, [month, key]);
    return { value: state.key === key ? state.value : null, error: state.key === key ? state.error : '', loading: state.key !== key, retry: () => setRetry(n => n + 1) };
}
