import { useState, useMemo, useEffect } from 'react';
import { FileSpreadsheet, X } from 'lucide-react';
import { Button, Input } from '../../ui';
import { useKeuangan } from '../../../context/KeuanganContext';

const BULAN_ID = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
];

const WEEKLY_COLUMNS = [
  { key: 'periode', label: 'Periode' },
  { key: 'bulan', label: 'Bulan' },
  { key: 'minggu', label: 'Minggu' },
  { key: 'mingguKe', label: 'Minggu Ke-' },
  { key: 'tanggalAkhir', label: 'Tanggal akhir' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'idKategori', label: 'ID kategori' },
  { key: 'kategori', label: 'Kategori' },
  { key: 'kelompok', label: 'Kelompok' },
  { key: 'kelompokPelean', label: 'Kelompok Pelean (1 vs 2)' },
  { key: 'nominal', label: 'Nominal' },
  { key: 'pelean1', label: 'Pelean 1 (Pusat)' },
  { key: 'pelean2', label: 'Pelean 2 (Huria & Pend.)' },
  { key: 'huria45', label: 'Huria 45%' },
  { key: 'pusat55', label: 'Pusat 55%' },
  { key: 'status', label: 'Status' },
];

const TARGET_COLUMNS = [
  { key: 'periode', label: 'Periode' },
  { key: 'bulan', label: 'Bulan' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'idKategori', label: 'ID kategori' },
  { key: 'kategori', label: 'Kategori' },
  { key: 'kelompok', label: 'Kelompok' },
  { key: 'kelompokPelean', label: 'Kelompok Pelean (1 vs 2)' },
  { key: 'target', label: 'Target atau anggaran' },
  { key: 'realisasi', label: 'Realisasi' },
  { key: 'persentase', label: 'Persentase' },
  { key: 'selisih', label: 'Selisih' },
];

function getIsoWeekNumber(dateStr) {
  if (!dateStr || !/^\d{4}-\d{2}-\d{2}$/.test(dateStr)) return null;
  const [y, m, d] = dateStr.split('-').map(Number);
  const utcDate = new Date(Date.UTC(y, m - 1, d));
  const dayNum = utcDate.getUTCDay() || 7;
  utcDate.setUTCDate(utcDate.getUTCDate() + 4 - dayNum);
  const yearStart = new Date(Date.UTC(utcDate.getUTCFullYear(), 0, 1));
  return Math.ceil((((utcDate - yearStart) / 86400000) + 1) / 7);
}

function formatBulanLabel(periodeOrDate) {
  if (!periodeOrDate) return '-';
  const parts = String(periodeOrDate).split('-');
  if (parts.length >= 2) {
    const idx = parseInt(parts[1], 10) - 1;
    if (idx >= 0 && idx < 12) return `${BULAN_ID[idx]} ${parts[0]}`;
  }
  return String(periodeOrDate);
}

function classifyPelean(name = '', group = '') {
  const txt = `${name} ${group}`.toLowerCase();
  if (txt.includes('1a') || txt.includes('1b') || txt.includes('pelean 1') || txt.includes('pelean i')) {
    return 'Pelean 1 (Pusat)';
  }
  if (txt.includes('2a') || txt.includes('2b') || txt.includes('pelean 2') || txt.includes('pelean ii')) {
    return 'Pelean 2 (Huria & Pend.)';
  }
  return 'Lainnya';
}

function getMonthsBetween(fromMonth, toMonth) {
  if (!fromMonth || !toMonth) return [];
  const [fy, fm] = fromMonth.split('-').map(Number);
  const [ty, tm] = toMonth.split('-').map(Number);
  if (!fy || !fm || !ty || !tm) return [];

  const list = [];
  let y = fy;
  let m = fm;
  while (y < ty || (y === ty && m <= tm)) {
    list.push(`${y}-${String(m).padStart(2, '0')}`);
    m += 1;
    if (m > 12) {
      m = 1;
      y += 1;
    }
  }
  return list;
}

function pickSelectedColumns(rowObj, orderedCols) {
  const result = {};
  orderedCols.forEach((col) => {
    result[col.label] = rowObj[col.key] ?? '';
  });
  return result;
}

function escapeXml(value) {
  return String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

function sanitizeSheetName(name) {
  return String(name || 'Sheet')
    .replace(/[\\/?*[\]:]/g, '-')
    .substring(0, 31);
}

function rowsToXmlWorksheet(sheetName, rows) {
  const safeName = escapeXml(sanitizeSheetName(sheetName));
  const list = Array.isArray(rows) && rows.length > 0 ? rows : [{ Keterangan: 'Tidak ada data' }];
  const headers = Object.keys(list[0]);

  const headerXml = `<Row>${headers
    .map((h) => `<Cell><Data ss:Type="String">${escapeXml(h)}</Data></Cell>`)
    .join('')}</Row>`;

  const bodyXml = list
    .map((row) => {
      const cells = headers
        .map((h) => {
          const val = row[h];
          if (val === null || val === undefined || val === '') {
            return '<Cell><Data ss:Type="String"></Data></Cell>';
          }
          if (typeof val === 'number' && Number.isFinite(val)) {
            return `<Cell><Data ss:Type="Number">${val}</Data></Cell>`;
          }
          return `<Cell><Data ss:Type="String">${escapeXml(val)}</Data></Cell>`;
        })
        .join('');
      return `<Row>${cells}</Row>`;
    })
    .join('');

  return `<Worksheet ss:Name="${safeName}"><Table>${headerXml}${bodyXml}</Table></Worksheet>`;
}

function downloadExcelXmlWorkbook(sheetsArray, filename) {
  const worksheetsXml = sheetsArray.map(({ name, rows }) => rowsToXmlWorksheet(name, rows)).join('');
  const xml = `<?xml version="1.0"?>
<?mso-application progid="Excel.Sheet"?>
<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet"
 xmlns:o="urn:schemas-microsoft-com:office:office"
 xmlns:x="urn:schemas-microsoft-com:office:excel"
 xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"
 xmlns:html="http://www.w3.org/TR/REC-html40">
${worksheetsXml}
</Workbook>`;

  const blob = new Blob([xml], { type: 'application/vnd.ms-excel;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', filename);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

export function ExportDialog({ request = {}, onClose }) {
  const keuanganCtx = useKeuangan?.() || {};

  const categories = useMemo(() => {
    const rawCats =
      (Array.isArray(request.categories) && request.categories.length > 0
        ? request.categories
        : keuanganCtx.categories ||
          keuanganCtx.incomeCategories ||
          keuanganCtx.expenseCategories ||
          []) || [];

    if (rawCats.length > 0) {
      return rawCats.map((c) => ({
        id: c.id ?? c.IdKategori ?? c.code,
        name: c.name ?? c.NamaKategori ?? String(c.id ?? c.IdKategori ?? ''),
        group: c.group ?? c.Kelompok ?? '-',
      }));
    }

    if (Array.isArray(request.series) && request.series.length > 0) {
      return request.series.map((s) => ({
        id: s.id ?? s.categoryId,
        name: s.name ?? s.categoryName ?? String(s.id ?? s.categoryId ?? ''),
        group: s.group ?? '-',
      }));
    }

    if (Array.isArray(request.categoryIds) && request.categoryIds.length > 0) {
      return request.categoryIds.map((id) => ({ id, name: String(id), group: '-' }));
    }

    return [];
  }, [request.categories, request.series, request.categoryIds, keuanganCtx]);

  const rawSeries = useMemo(() => {
    if (Array.isArray(request.series) && request.series.length > 0) {
      return request.series;
    }
    return keuanganCtx.series || keuanganCtx.weeklyRows || [];
  }, [request.series, keuanganCtx]);

  const rawTargets = keuanganCtx.targets || keuanganCtx.budgetRows || [];
  const rawCash = keuanganCtx.cashSummary || keuanganCtx.summary || null;

  const [fromMonth, setFromMonth] = useState(request.from || '2026-01');
  const [toMonth, setToMonth] = useState(request.to || '2026-12');
  const [kind, setKind] = useState(request.kind || 'INCOME');
  const [catSearch, setCatSearch] = useState('');

  const allCatIds = useMemo(() => categories.map((c) => c.id), [categories]);
  const [selectedCats, setSelectedCats] = useState(() =>
    request.categoryIds?.length ? request.categoryIds : allCatIds
  );

  useEffect(() => {
    if (request.from) setFromMonth(request.from);
    if (request.to) setToMonth(request.to);
    if (request.kind) setKind(request.kind);
    if (Array.isArray(request.categoryIds) && request.categoryIds.length > 0) {
      setSelectedCats(request.categoryIds);
    } else if (allCatIds.length > 0) {
      setSelectedCats((prev) => (prev.length > 0 ? prev : allCatIds));
    }
  }, [request.from, request.to, request.kind, request.categoryIds, allCatIds]);

  const [includeCashSummary, setIncludeCashSummary] = useState(false);
  const [includeWeekly, setIncludeWeekly] = useState(true);
  const [includeTarget, setIncludeTarget] = useState(true);
  const [includeReportingStatus, setIncludeReportingStatus] = useState(false);

  const [weeklyCols, setWeeklyCols] = useState([
    'periode', 'bulan', 'minggu', 'mingguKe', 'tanggalAkhir',
    'jenis', 'idKategori', 'kategori', 'kelompok', 'kelompokPelean',
    'nominal', 'pelean1', 'pelean2', 'huria45', 'pusat55', 'status',
  ]);

  const [targetCols, setTargetCols] = useState([
    'periode', 'bulan', 'jenis', 'idKategori', 'kategori',
    'kelompok', 'kelompokPelean', 'target', 'realisasi', 'persentase', 'selisih',
  ]);

  const filteredCategories = useMemo(
    () =>
      categories.filter((c) =>
        (c.name || '').toLowerCase().includes(catSearch.toLowerCase())
      ),
    [categories, catSearch]
  );

  const toggleCat = (id) => {
    setSelectedCats((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
    );
  };

  const toggleCol = (setter, key) => {
    setter((prev) => (prev.includes(key) ? prev.filter((x) => x !== key) : [...prev, key]));
  };

  const handleDownloadExcel = () => {
    const allowedCats = new Set(selectedCats.map(String));
    const monthsInRange = new Set(getMonthsBetween(fromMonth, toMonth));
    const kindLabel = kind === 'EXPENSE' ? 'PENGELUARAN' : 'PEMASUKAN';

    const sheetsToBuild = [];

    const selectedCategoryNames = categories
      .filter((c) => allowedCats.has(String(c.id)))
      .map((c) => `${c.id} (${c.name})`)
      .join(', ');

    const infoRows = [
      { Keterangan: 'Periode', Nilai: `${fromMonth} - ${toMonth}` },
      { Keterangan: 'Jenis', Nilai: kindLabel },
      { Keterangan: 'Kategori Dipilih', Nilai: selectedCategoryNames || '-' },
      {
        Keterangan: 'Sheet Aktif',
        Nilai:
          [
            includeCashSummary ? 'Ringkasan & posisi kas' : null,
            includeWeekly ? 'Rincian mingguan' : null,
            includeTarget ? 'Target dan anggaran' : null,
            includeReportingStatus ? 'Status pelaporan' : null,
          ]
            .filter(Boolean)
            .join(', ') || '-',
      },
    ];
    sheetsToBuild.push({ name: 'Informasi', rows: infoRows });

    if (includeCashSummary) {
      const cashRows =
        Array.isArray(rawCash) && rawCash.length > 0
          ? rawCash.filter((r) => !r.periode || monthsInRange.has(r.periode))
          : [
              {
                Periode: `${fromMonth} - ${toMonth}`,
                'Uang kas awal': rawCash?.opening ?? 0,
                'Pemasukan Huria': rawCash?.local ?? 0,
                Pengeluaran: rawCash?.expense ?? 0,
                'Uang kas akhir': rawCash?.cash ?? 0,
              },
            ];
      sheetsToBuild.push({ name: 'Ringkasan & posisi kas', rows: cashRows });
    }

    if (includeWeekly) {
      const orderedWeeklyCols = WEEKLY_COLUMNS.filter((c) => weeklyCols.includes(c.key));
      const flatWeekly = [];

      rawSeries.forEach((s) => {
        const catId = s.categoryId || s.id;
        if (allowedCats.size > 0 && !allowedCats.has(String(catId))) return;
        const catName = s.categoryName || s.name || catId;
        const groupName = s.group || '-';
        const grpPelean = classifyPelean(catName, groupName);

        (s.points || []).forEach((pt) => {
          const rawPeriod = String(pt.periode || pt.period || '');
          const period = rawPeriod.length >= 7 ? rawPeriod.substring(0, 7) : rawPeriod;
          if (monthsInRange.size > 0 && period && !monthsInRange.has(period)) return;

          const tglAkhir =
            pt.tanggalAkhir ||
            (rawPeriod.length === 10 ? rawPeriod : period ? `${period}-01` : '-');
          const nominal = Number(pt.value ?? pt.nominal ?? 0);
          const mingguKe = getIsoWeekNumber(tglAkhir);

          const fullRow = {
            periode: period,
            bulan: formatBulanLabel(period || tglAkhir),
            minggu: pt.minggu ?? pt.week ?? mingguKe ?? '-',
            mingguKe: mingguKe ? `Minggu ke-${mingguKe}` : '-',
            tanggalAkhir: tglAkhir,
            jenis: kindLabel,
            idKategori: catId,
            kategori: catName,
            kelompok: groupName,
            kelompokPelean: grpPelean,
            nominal,
            pelean1: grpPelean === 'Pelean 1 (Pusat)' ? nominal : 0,
            pelean2: grpPelean === 'Pelean 2 (Huria & Pend.)' ? nominal : 0,
            huria45: Math.round(nominal * 0.45),
            pusat55: Math.round(nominal * 0.55),
            status: pt.status || 'TERCATAT',
          };

          flatWeekly.push(pickSelectedColumns(fullRow, orderedWeeklyCols));
        });
      });

      sheetsToBuild.push({
        name: 'Rincian mingguan',
        rows: flatWeekly.length ? flatWeekly : [{ Keterangan: 'Tidak ada data rincian mingguan' }],
      });
    }

    if (includeTarget) {
      const orderedTargetCols = TARGET_COLUMNS.filter((c) => targetCols.includes(c.key));
      const filteredTargets = (rawTargets || [])
        .filter((r) => {
          const period = r.periode || '';
          const catId = r.idKategori || r.categoryId;
          const periodOk = monthsInRange.size === 0 || !period || monthsInRange.has(period);
          const catOk = allowedCats.size === 0 || !catId || allowedCats.has(String(catId));
          return periodOk && catOk;
        })
        .map((r) => {
          const catName = r.kategori || r.categoryName || '';
          const grpName = r.kelompok || r.group || '-';
          const targetVal = Number(r.target ?? r.targetAnggaran ?? 0);
          const realVal = r.realisasi == null ? null : Number(r.realisasi);
          const pctVal =
            r.persentase != null
              ? Number(r.persentase)
              : realVal != null && targetVal > 0
              ? Number(((realVal / targetVal) * 100).toFixed(2))
              : null;
          const selisihVal =
            r.selisih != null ? Number(r.selisih) : realVal != null ? targetVal - realVal : null;

          const fullRow = {
            periode: r.periode || '',
            bulan: formatBulanLabel(r.periode),
            jenis: kindLabel,
            idKategori: r.idKategori || r.categoryId || '',
            kategori: catName,
            kelompok: grpName,
            kelompokPelean: classifyPelean(catName, grpName),
            target: targetVal,
            realisasi: realVal,
            persentase: pctVal,
            selisih: selisihVal,
          };

          return pickSelectedColumns(fullRow, orderedTargetCols);
        });

      sheetsToBuild.push({
        name: 'Target dan anggaran',
        rows: filteredTargets.length
          ? filteredTargets
          : [{ Keterangan: 'Tidak ada data target & anggaran' }],
      });
    }

    if (includeReportingStatus) {
      const statusRows = [...monthsInRange]
        .filter(
          (m) =>
            !rawSeries.length ||
            rawSeries.some((s) =>
              (s.points || []).some(
                (p) => (p.periode || String(p.period || '').substring(0, 7)) === m
              )
            )
        )
        .map((m) => ({
          Periode: m,
          Bulan: formatBulanLabel(m),
          Jenis: kindLabel,
          Status: 'TERSEDIA',
        }));

      sheetsToBuild.push({
        name: 'Status pelaporan',
        rows: statusRows.length
          ? statusRows
          : [{ Periode: `${fromMonth} - ${toMonth}`, Status: 'TIDAK ADA DATA' }],
      });
    }

    downloadExcelXmlWorkbook(sheetsToBuild, `HKBP_Keuangan_${fromMonth}_${toMonth}.xls`);
    onClose?.();
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
      <div className="bg-surface rounded-2xl border border-line shadow-xl w-full max-w-3xl max-h-[90vh] flex flex-col overflow-hidden">
        <div className="px-5 py-4 border-b border-line flex items-center justify-between">
          <h2 className="text-base font-bold text-ink">Custom Export Excel</h2>
          <button
            type="button"
            onClick={onClose}
            className="p-1 rounded-lg text-muted hover:text-ink cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="p-5 overflow-y-auto space-y-5 text-xs">
          <div className="grid sm:grid-cols-3 gap-3">
            <div>
              <label className="block font-bold text-ink mb-1">Dari bulan</label>
              <Input type="month" value={fromMonth} onChange={(e) => setFromMonth(e.target.value)} />
            </div>
            <div>
              <label className="block font-bold text-ink mb-1">Sampai bulan</label>
              <Input type="month" value={toMonth} onChange={(e) => setToMonth(e.target.value)} />
            </div>
            <div>
              <label className="block font-bold text-ink mb-1">Jenis</label>
              <select
                value={kind}
                onChange={(e) => setKind(e.target.value)}
                className="w-full h-9 px-3 rounded-xl border border-line bg-surface text-ink font-semibold"
              >
                <option value="INCOME">Pemasukan</option>
                <option value="EXPENSE">Pengeluaran</option>
              </select>
            </div>
          </div>

          <div className="grid md:grid-cols-[240px_1fr] gap-5">
            <div className="border border-line rounded-xl p-3 space-y-2">
              <div className="font-bold text-ink">Kategori</div>
              <Input
                placeholder="Cari kategori..."
                value={catSearch}
                onChange={(e) => setCatSearch(e.target.value)}
              />
              <div className="flex items-center justify-between text-[11px]">
                <button
                  type="button"
                  onClick={() => setSelectedCats(allCatIds)}
                  className="text-primary font-semibold hover:underline cursor-pointer"
                >
                  Pilih semua
                </button>
                <button
                  type="button"
                  onClick={() => setSelectedCats([])}
                  className="text-muted hover:text-ink cursor-pointer"
                >
                  Kosongkan
                </button>
              </div>
              <div className="text-[11px] font-semibold text-primary">
                {selectedCats.length} / {categories.length} kategori dipilih
              </div>
              <div className="max-h-52 overflow-y-auto space-y-1 pt-1">
                {filteredCategories.map((c) => (
                  <label
                    key={c.id}
                    className="flex items-center gap-2 py-1 px-1.5 rounded-lg hover:bg-canvas cursor-pointer"
                  >
                    <input
                      type="checkbox"
                      checked={selectedCats.includes(c.id)}
                      onChange={() => toggleCat(c.id)}
                      className="accent-primary cursor-pointer"
                    />
                    <span className="truncate">{c.name}</span>
                  </label>
                ))}
              </div>
            </div>

            <div className="space-y-4">
              <div className="font-bold text-ink">Tabel dan kolom Excel</div>

              <label className="flex items-center gap-2 font-semibold text-ink cursor-pointer">
                <input
                  type="checkbox"
                  checked={includeCashSummary}
                  onChange={(e) => setIncludeCashSummary(e.target.checked)}
                  className="accent-primary cursor-pointer"
                />
                <span>Ringkasan & posisi kas</span>
              </label>

              <div className="border border-line rounded-xl p-3 space-y-2">
                <label className="flex items-center gap-2 font-bold text-ink cursor-pointer">
                  <input
                    type="checkbox"
                    checked={includeWeekly}
                    onChange={(e) => setIncludeWeekly(e.target.checked)}
                    className="accent-primary cursor-pointer"
                  />
                  <span>Rincian transaksi mingguan</span>
                </label>

                {includeWeekly && (
                  <div className="grid grid-cols-2 gap-1.5 pl-5 pt-1">
                    {WEEKLY_COLUMNS.map((col) => (
                      <label key={col.key} className="flex items-center gap-2 cursor-pointer text-ink">
                        <input
                          type="checkbox"
                          checked={weeklyCols.includes(col.key)}
                          onChange={() => toggleCol(setWeeklyCols, col.key)}
                          className="accent-primary cursor-pointer"
                        />
                        <span>{col.label}</span>
                      </label>
                    ))}
                  </div>
                )}
              </div>

              <div className="border border-line rounded-xl p-3 space-y-2">
                <label className="flex items-center gap-2 font-bold text-ink cursor-pointer">
                  <input
                    type="checkbox"
                    checked={includeTarget}
                    onChange={(e) => setIncludeTarget(e.target.checked)}
                    className="accent-primary cursor-pointer"
                  />
                  <span>Target dan realisasi anggaran</span>
                </label>

                {includeTarget && (
                  <div className="grid grid-cols-2 gap-1.5 pl-5 pt-1">
                    {TARGET_COLUMNS.map((col) => (
                      <label key={col.key} className="flex items-center gap-2 cursor-pointer text-ink">
                        <input
                          type="checkbox"
                          checked={targetCols.includes(col.key)}
                          onChange={() => toggleCol(setTargetCols, col.key)}
                          className="accent-primary cursor-pointer"
                        />
                        <span>{col.label}</span>
                      </label>
                    ))}
                  </div>
                )}
              </div>

              <label className="flex items-center gap-2 font-semibold text-ink cursor-pointer">
                <input
                  type="checkbox"
                  checked={includeReportingStatus}
                  onChange={(e) => setIncludeReportingStatus(e.target.checked)}
                  className="accent-primary cursor-pointer"
                />
                <span>Status pelaporan</span>
              </label>
            </div>
          </div>
        </div>

        <div className="px-5 py-3.5 border-t border-line flex items-center justify-end gap-2 bg-canvas/50">
          <Button variant="outline" onClick={onClose}>
            Batal
          </Button>
          <Button
            onClick={handleDownloadExcel}
            disabled={categories.length > 0 && selectedCats.length === 0}
          >
            <FileSpreadsheet className="w-4 h-4" />
            Unduh Excel
          </Button>
        </div>
      </div>
    </div>
  );
}