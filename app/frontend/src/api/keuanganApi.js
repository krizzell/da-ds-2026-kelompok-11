import client from './client';
const root = '/keuangan';
const normalizedFinance = data => ({ ...data, reminders: data.reminders || [], finance: { ...data.finance, categories: data.finance.categories || [], reports: data.finance.reports || [], plans: data.finance.plans || [], closed: data.finance.closed || [] } });
export const getFinance = async () => normalizedFinance((await client.get(`${root}/finance`)).data);
export const getHierarchy = async () => (await client.get(`${root}/hierarchy`)).data;
export const getMonth = async (month) => (await client.get(`${root}/month`, { params: { month } })).data;
export const getPusat = async (month) => (await client.get(`${root}/pusat`, { params: { month } })).data;
export const getHistory = async () => (await client.get(`${root}/history`)).data;
export const changeFinance = async (action, payload) => normalizedFinance((await client.post(`${root}/${action}`, payload)).data);
export async function getSeries({ from, to, kind, basis, mode, categoryIds }) {
    // An empty selection must never be sent: the API interprets it as all categories.
    if (!categoryIds.length)
        return { series: [] };
    const query = new URLSearchParams({ from, to, kind, basis, mode });
    categoryIds.forEach(id => query.append('categoryId', id));
    return (await client.get(`${root}/series?${query}`)).data;
}
export async function exportFinance(payload) {
    try {
        const res = await client.post(`${root}/export`, payload, { responseType: 'blob' });
        if (!res.headers['content-type']?.includes('spreadsheetml'))
            throw new Error('Respons bukan file Excel');
        const url = URL.createObjectURL(res.data);
        const a = document.createElement('a');
        a.href = url;
        a.download = `HKBP_Keuangan_${payload.from}_${payload.to}.xlsx`;
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
    }
    catch (error) {
        if (error.response?.data instanceof Blob) {
            let message;
            try {
                message = JSON.parse(await error.response.data.text()).error;
            }
            catch { /* not JSON */ }
            if (message)
                throw new Error(message);
        }
        throw error;
    }
}
export const errorText = error => error?.response?.data?.error || error?.message || 'Permintaan gagal.';
