import {FinalSessionProvider,useFinal} from './context/FinalSession.jsx'
import {LoginPage,PasswordPage} from './pages/LoginPage.jsx'
import HuriaLayout from './layouts/HuriaLayout.jsx'
import PusatHKBPLayout from './layouts/PusatHKBPLayout.jsx'
import {FinalBoundary} from './components/final/Shared.jsx'
import './final.css'
function Workspace(){const {user}=useFinal();if(!user)return <LoginPage/>;if(user.mustChangePassword)return <PasswordPage/>;return user.role==='HURIA'?<HuriaLayout key={user.email}/>:<PusatHKBPLayout key={user.email}/>}
export default function App(){return <FinalSessionProvider><FinalBoundary><Workspace/></FinalBoundary></FinalSessionProvider>}
