import {Shell} from '../components/final/Shell.jsx'
import {DashboardPage} from '../pages/pusat/DashboardPage.jsx'
import {DataTabelPage} from '../pages/pusat/DataTabelPage.jsx'
import {StudioVisualisasiPage} from '../pages/pusat/StudioVisualisasiPage.jsx'
import {KelolaPelaporanPage} from '../pages/pusat/KelolaPelaporanPage.jsx'
import {TargetPage} from '../pages/pusat/TargetPage.jsx'
import {KelolaWilayahPage} from '../pages/pusat/KelolaWilayahPage.jsx'
import {WilayahLevelPage} from '../pages/pusat/WilayahLevelPage.jsx'
const menus=[['dashboard','Dashboard',DashboardPage],['tabel','Data Tabel',DataTabelPage],['studio-visualisasi','Visualisasi',StudioVisualisasiPage],['pelaporan','Kelola Pelaporan',KelolaPelaporanPage],['target','Target',TargetPage],['kelola-wilayah','Kelola Wilayah & Huria',KelolaWilayahPage],['wilayah','Wilayah & Huria',WilayahLevelPage]]
export default function PusatHKBPLayout(){return <Shell role="PUSAT_HKBP" menus={menus}/>}
