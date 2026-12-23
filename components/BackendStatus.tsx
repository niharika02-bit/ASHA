"use client";
import { useEffect, useState } from "react";
import { Database, WifiOff } from "lucide-react";
import { ashaApi } from "@/services/api";
import { useAshaStore } from "@/lib/store";

export function BackendStatus(){
  const [label,setLabel]=useState("checking backend");
  const setConnected=useAshaStore(s=>s.setBackendConnected);
  useEffect(()=>{
    let live=true;
    const check=async()=>{try{const h=await ashaApi.ready();if(!live)return;setConnected(true);setLabel(h.mode==="postgres"?"API · PostgreSQL":"API · memory")}catch{if(!live)return;setConnected(false);setLabel("demo fallback")}};
    void check(); const id=setInterval(check,20000);return()=>{live=false;clearInterval(id)};
  },[setConnected]);
  const connected=useAshaStore(s=>s.backendConnected);
  return <span className={`backend-pill ${connected?"connected":"fallback"}`} title={connected?"Frontend is reading the Project Asha API":"Backend unavailable; frontend is using typed synthetic fallback data"}>{connected?<Database size={12}/>:<WifiOff size={12}/>} {label}</span>
}
