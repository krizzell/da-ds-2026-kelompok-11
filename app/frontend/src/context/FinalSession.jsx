import {createContext,useCallback,useContext,useRef,useState} from 'react'
import {finalRequest,openFinalSession} from '../api/finalApi.js'
const Session=createContext(null)
// Opaque bearer only in memory; refresh/reopen requires login. Never use legacy storage.
export function FinalSessionProvider({children}){
 const [user,setUser]=useState(null), [busy,setBusy]=useState(false), [error,setError]=useState('')
 const token=useRef(null), epoch=useRef(0), locked=useRef(false)
 const clear=useCallback(()=>{epoch.current++;token.current=null;setUser(null)},[])
 const api=useCallback(async(path,opts={})=>{const t=token.current;try{return await finalRequest(path,{...opts,token:t})}catch(e){if(e.status===401&&t&&t===token.current)clear();throw e}},[clear])
 const login=async(email,password)=>{if(locked.current)return;locked.current=true;setBusy(true);setError('');const v=++epoch.current
  try{const data=await openFinalSession(email,password);if(v===epoch.current){token.current=data.token;setUser(data.user)}else{try{await finalRequest('/auth/logout',{method:'POST',token:data.token})}catch{/* best effort */}}}catch(e){if(v===epoch.current)setError(e.message)}finally{locked.current=false;setBusy(false)} }

 const logout=async()=>{const t=token.current;clear();setError('');if(t)try{await finalRequest('/auth/logout',{method:'POST',token:t})}catch{/* local cleared even if connection lost */}}
 const changePassword=async(oldPassword,newPassword)=>{const result=await api('/auth/password',{body:{oldPassword,newPassword}});if(!result.loginRequired)throw new Error('Respons perubahan sandi belum terkonfirmasi');clear();setError('Sandi diperbarui. Masuk kembali dengan sandi baru.')}
 return <Session.Provider value={{user,busy,error,api,login,logout,changePassword}}>{children}</Session.Provider>
}
export const useFinal=()=>{const ctx=useContext(Session);if(!ctx)throw new Error('Sesi final diperlukan');return ctx}
