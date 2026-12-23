"use client";
import { useEffect, useState } from "react";
import { BriefcaseMedical, Building2, MapPin, Search, Sparkles, UserPlus } from "lucide-react";
import { useRouter } from "next/navigation";
export function CommandPalette(){
 const [open,setOpen]=useState(false); const router=useRouter();
 useEffect(()=>{const f=(e:KeyboardEvent)=>{if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==="k"){e.preventDefault();setOpen(v=>!v)} if(e.key==="Escape")setOpen(false)};addEventListener("keydown",f);return()=>removeEventListener("keydown",f)},[]);
 if(!open)return null;
 const go=(path:string)=>{setOpen(false);router.push(path)};
 return <div className="command-overlay" onMouseDown={()=>setOpen(false)}><div className="command-box" onMouseDown={(e:any)=>e.stopPropagation()}><div className="command-input"><Search size={18}/><input autoFocus placeholder="Search cases, sightings, locations, organizations…" aria-label="Command search"/><span className="kbd">ESC</span></div><div className="command-section"><div className="command-label">Quick actions</div><button className="command-item" onClick={()=>go("/register")}><UserPlus size={16}/> Create case <span className="kbd">C</span></button><button className="command-item" onClick={()=>go("/sighting")}><MapPin size={16}/> Report sighting <span className="kbd">S</span></button><button className="command-item" onClick={()=>go("/matches")}><Sparkles size={16}/> Open AI match queue</button><button className="command-item" onClick={()=>go("/map")}><BriefcaseMedical size={16}/> Activate search map</button><button className="command-item" onClick={()=>go("/network")}><Building2 size={16}/> Organization network</button></div></div></div>
}
