"use client";
import { useCallback, useEffect, useRef, useState } from "react";
import { AshaApiError } from "@/services/api";

export function useApiResource<T>(key:string, loader:()=>Promise<T>, fallback:T, deniedValue?:T) {
  const [data,setData]=useState<T>(fallback);
  const [connected,setConnected]=useState(false);
  const [forbidden,setForbidden]=useState(false);
  const [loading,setLoading]=useState(true);
  const loaderRef=useRef(loader); loaderRef.current=loader;
  const fallbackRef=useRef(fallback); fallbackRef.current=fallback;
  const deniedRef=useRef(deniedValue); deniedRef.current=deniedValue;

  const refresh=useCallback(async()=>{
    setForbidden(false);
    try { const value=await loaderRef.current(); setData(value); setConnected(true); }
    catch (err) {
      if(err instanceof AshaApiError && (err.status===401 || err.status===403)) {
        setData(deniedRef.current ?? fallbackRef.current); setConnected(true); setForbidden(true);
      } else { setData(fallbackRef.current); setConnected(false); }
    }
    finally { setLoading(false); }
  },[]);

  useEffect(()=>{ void refresh(); const onRefresh=()=>void refresh(); window.addEventListener("asha:backend-refresh",onRefresh); return()=>window.removeEventListener("asha:backend-refresh",onRefresh); },[key,refresh]);
  return {data,connected,forbidden,loading,refresh,setData};
}

export function refreshBackendViews(){ if(typeof window!=="undefined") window.dispatchEvent(new Event("asha:backend-refresh")); }
