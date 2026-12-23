"use client";
import { useEffect, useState } from "react";
import { Pause, Play, RotateCcw, SkipForward } from "lucide-react";
import { useAshaStore } from "@/lib/store";
import { ashaApi } from "@/services/api";
import { refreshBackendViews } from "@/hooks/useApiResource";

const steps=["Ready for the prepared Ananya scenario","Verified case active · alert radius visible","Citizen sighting received near Barakhamba Road","Image quality passed · usable face detected","Candidate retrieval complete · possible match ranked","Human review requested · explainability available","Officer marked lead plausible","Search map updated from reviewed lead","Volunteer Team Lotus assigned to Sector A2","Family receives privacy-safe progress update"];

export function DemoScenario(){
 const s=useAshaStore();const [sync,setSync]=useState<"idle"|"backend"|"fallback">("idle");const [serverMessage,setServerMessage]=useState("");
 const applyServer=async(action:()=>ReturnType<typeof ashaApi.demoState>)=>{const state=await action();s.syncDemo(state.step,state.running);setServerMessage(state.message);setSync("backend");refreshBackendViews();return state};
 const backendAdvance=async()=>{try{return await applyServer(ashaApi.advanceDemo)}catch{setSync("fallback");return null}};
 const start=async()=>{try{await ashaApi.resetDemo();const state=await applyServer(ashaApi.advanceDemo);if(!state)s.startDemo()}catch{setSync("fallback");s.startDemo()}};
 const reset=async()=>{try{await applyServer(ashaApi.resetDemo)}catch{setSync("fallback");s.resetDemo();setServerMessage("")}};
 const skip=async()=>{const state=await backendAdvance();if(!state)s.skipDemo()};
 useEffect(()=>{if(s.role!=="Police"&&s.role!=="NGO")return;let live=true;(async()=>{try{const state=await ashaApi.demoState();if(!live)return;s.syncDemo(state.step,state.running);setServerMessage(state.message);setSync("backend")}catch{if(live)setSync("fallback")}})();return()=>{live=false}},[s.role]);
 useEffect(()=>{ if(!s.demoRunning||s.demoPaused||s.demoEvent>=9)return; const id=setTimeout(async()=>{const state=await backendAdvance();if(!state)s.advanceDemo()},2500); return()=>clearTimeout(id)},[s.demoRunning,s.demoPaused,s.demoEvent]);
 if(s.role!=="Police"&&s.role!=="NGO")return null;
 return <aside className="demo-dock" aria-label="Hackathon demo scenario">
  <div className="demo-head"><strong>Demo Scenario</strong><span className={`status ${sync==="backend"?"green":sync==="fallback"?"slate":"amber"}`}>{s.demoRunning?"running":sync==="backend"?"backend ready":sync==="fallback"?"local fallback":"ready"}</span></div>
  <div className="demo-body"><p>{serverMessage||steps[s.demoEvent]}</p><div className="demo-progress"><span style={{width:`${(s.demoEvent/9)*100}%`}}/></div><div className="demo-actions">
   {!s.demoRunning?<button className="demo-btn start" onClick={()=>void start()}><Play size={11}/> Start</button>:s.demoPaused?<button className="demo-btn start" onClick={s.resumeDemo}><Play size={11}/> Resume</button>:<button className="demo-btn" onClick={s.pauseDemo}><Pause size={11}/> Pause</button>}
   <button className="demo-btn" onClick={()=>void skip()}><SkipForward size={11}/> Skip</button><button className="demo-btn" onClick={()=>void reset()}><RotateCcw size={11}/> Reset</button>
  </div></div>
 </aside>
}
