import {createContext,useCallback,useContext,useEffect,useRef,useState} from 'react'
import {finalRequest,openFinalSession,validIdentity,assertHealth} from '../api/finalApi.js'
const Session=createContext(null)
const storageKey='hkbp_final_session_v1'
function readToken(){try{const t=sessionStorage.getItem(storageKey);return /^[a-f0-9]{64}$/.test(t||'')?t:null}catch{return null}}
function persist(t){try{if(t)sessionStorage.setItem(storageKey,t);else sessionStorage.removeItem(storageKey)}catch{/* storage unavailable: memory-only session */}}
export function FinalSessionProvider({children}){
 const [user,setUser]=useState(null), [busy,setBusy]=useState(false), [error,setError]=useState('')
 const [checking,setChecking]=useState(()=>!!readToken()),[sessionError,setSessionError]=useState(''),[attempt,setAttempt]=useState(0),[pending,setPending]=useState(0)
 const token=useRef(readToken()), epoch=useRef(0), locked=useRef(false)
 const clear=useCallback(()=>{epoch.current++;token.current=null;persist(null);setUser(null);setChecking(false);setSessionError('')},[])
 useEffect(()=>{const t=token.current;if(!t)return;const v=epoch.current,ctrl=new AbortController();let alive=true;setChecking(true);setSessionError('');(async()=>{try{assertHealth(await finalRequest('/health',{signal:ctrl.signal}));const profile=await finalRequest('/auth/me',{token:t,signal:ctrl.signal});if(!validIdentity(profile?.user)){clear();return}if(alive&&v===epoch.current)setUser(profile.user)}catch(e){if(!alive||v!==epoch.current)return;if(e.status===401||e.status===403)clear();else setSessionError(e.message)}finally{if(alive&&v===epoch.current)setChecking(false)}})();return()=>{alive=false;ctrl.abort()}},[attempt,clear])
 const api=useCallback(async(path,opts={})=>{const t=token.current;setPending(n=>n+1);try{return await finalRequest(path,{...opts,token:t})}catch(e){if(e.status===401&&t&&t===token.current)clear();throw e}finally{setPending(n=>Math.max(0,n-1))}},[clear])
 const login=async(email,password)=>{if(locked.current)return;locked.current=true;setBusy(true);setError('');const v=++epoch.current
  try{const data=await openFinalSession(email,password);if(v===epoch.current){token.current=data.token;persist(data.token);setUser(data.user)}else{try{await finalRequest('/auth/logout',{method:'POST',token:data.token})}catch{/* best effort */}}}catch(e){if(v===epoch.current)setError(e.message)}finally{locked.current=false;setBusy(false)} }
 const logout=async()=>{const t=token.current;clear();setError('');if(t)try{await finalRequest('/auth/logout',{method:'POST',token:t})}catch{/* local cleared even if connection lost */}}
 const changePassword=async(oldPassword,newPassword)=>{const result=await api('/auth/password',{body:{oldPassword,newPassword}});if(!result.loginRequired)throw new Error('Respons perubahan sandi belum terkonfirmasi');clear();setError('Sandi diperbarui. Masuk kembali dengan sandi baru.')}
 return <Session.Provider value={{user,busy,error,api,login,logout,changePassword,checking,sessionError,retrySession:()=>setAttempt(n=>n+1),pending}}>{children}</Session.Provider>
}
export const useFinal=()=>{const ctx=useContext(Session);if(!ctx)throw new Error('Sesi final diperlukan');return ctx}
