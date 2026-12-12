import {Shell} from '../components/final/Shell.jsx'
import {DashboardPage} from '../pages/huria/DashboardPage.jsx'
import {DataTabelPage} from '../pages/huria/DataTabelPage.jsx'
import {StudioVisualisasiPage} from '../pages/huria/StudioVisualisasiPage.jsx'
import {KelolaKategoriPage} from '../pages/huria/KelolaKategoriPage.jsx'
import {KelolaKeuanganPage} from '../pages/huria/KelolaKeuanganPage.jsx'
import {AnggaranPage} from '../pages/huria/AnggaranPage.jsx'
import {FasilitasGerejaPage} from '../pages/huria/FasilitasGerejaPage.jsx'
import {WilayahLevelPage} from '../pages/huria/WilayahLevelPage.jsx'
const menus=[['dashboard','Dashboard',DashboardPage],['tabel','Data Tabel',DataTabelPage],['studio-visualisasi','Visualisasi',StudioVisualisasiPage],['kategori','Kelola Kategori',KelolaKategoriPage],['keuangan','Kelola Keuangan',KelolaKeuanganPage],['anggaran','Anggaran',AnggaranPage],['fasilitas','Fasilitas Gereja',FasilitasGerejaPage],['wilayah','Wilayah & Huria',WilayahLevelPage]]
export default function HuriaLayout(){return <Shell role="HURIA" menus={menus}/>}
