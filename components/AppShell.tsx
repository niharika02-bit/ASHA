"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Activity, Bell, Building2, ChartNoAxesCombined, ClipboardList, HeartHandshake, Home, LayoutDashboard, Map, Radar, ScrollText, SearchCheck, Settings, ShieldCheck, Stethoscope, Users } from "lucide-react";
import { Brand } from "@/components/Brand";
import { useAshaStore } from "@/lib/store";
import { CommandPalette } from "@/components/CommandPalette";
import { DemoScenario } from "@/components/DemoScenario";
import { BackendStatus } from "@/components/BackendStatus";
import type { UserRole } from "@/types";

const fullNav=[
 ["/command","Overview",LayoutDashboard],["/cases/MP-2026-04831","Cases",ClipboardList],["/map","Live Map",Map],["/sighting","Sightings",Radar],["/matches","AI Match Queue",SearchCheck],["/volunteers","Search Campaigns",HeartHandshake],["/network","Organizations",Building2],["/notifications","Notifications",Bell],["/family","Family View",Users],["/analytics","Analytics",ChartNoAxesCombined],["/privacy","Privacy Center",ShieldCheck],["/hospital","Hospital Matching",Stethoscope],["/future","Future Scope",Activity],["/audit","Audit Log",ScrollText],["/settings","Settings",Settings]
] as const;
const simpleNav={
 Citizen:[["/","Home",Home],["/map","Nearby",Map],["/sighting","Report",Radar],["/notifications","Updates",Bell],["/privacy","Privacy",ShieldCheck]],
 Family:[["/family","Search Updates",Home],["/cases/MP-2026-04831","Case",ClipboardList],["/notifications","Updates",Bell],["/privacy","Privacy",ShieldCheck]],
 NGO:[["/command","Operations",LayoutDashboard],["/map","Live Map",Map],["/volunteers","Search Campaigns",HeartHandshake],["/network","Organizations",Building2],["/privacy","Privacy",ShieldCheck]],
 Hospital:[["/hospital","Unidentified Matching",Stethoscope],["/network","Partner Network",Building2],["/notifications","Updates",Bell],["/privacy","Privacy",ShieldCheck]],
 Police:fullNav
} as const;
const roles:UserRole[]=["Citizen","Family","Police","NGO","Hospital"];
export function AppShell({children,title="Delhi Search Operations",eyebrow="Response network"}:{children:React.ReactNode;title?:string;eyebrow?:string}){
 const path=usePathname(); const store=useAshaStore(); const nav=simpleNav[store.role] as readonly (readonly [string,string,any])[];
 const active=(href:string)=>href==="/"?path==="/":path===href||path.startsWith(`${href}/`);
 return <div className="shell">
  <aside className="sidebar"><Brand light/><nav className="nav-group">{nav.map(([href,label,Icon])=><Link key={label} className={`nav-link ${active(href)?"active":""}`} href={href}><Icon/><span>{label}</span>{label==="AI Match Queue"&&<small style={{marginLeft:"auto",fontSize:8,background:"#f59e0b",color:"#111827",padding:"2px 5px",borderRadius:99}}>6</small>}</Link>)}</nav><div className="sidebar-foot"><div className="profile"><div className="avatar">AS</div><div><strong>{store.role==="Police"?"Aarav Sharma":store.role==="Family"?"Mehra Family":store.role==="NGO"?"Sahaay Coordinator":store.role==="Hospital"?"LNJP Partner Desk":"Citizen Mode"}</strong><span>{store.role==="Police"?"Delhi Police · Verifier":store.role==="Family"?"Family · case updates":store.role==="NGO"?"Verified NGO · coordinator":store.role==="Hospital"?"Verified Hospital · partner":"Public · protected view"}</span></div></div><select className="role-select" value={store.role} onChange={(e:any)=>store.setRole(e.target.value as UserRole)} aria-label="Switch demo role">{roles.map(r=><option key={r}>{r}</option>)}</select></div></aside>
  <main className="content"><header className="topbar"><div><div className="eyebrow">{eyebrow}</div><strong style={{fontSize:13}}>{title}</strong></div><div style={{display:"flex",alignItems:"center",gap:9}}><BackendStatus/><span className="live-pill"><i className="live-dot"/>Live</span><button className="btn btn-soft" onClick={()=>window.dispatchEvent(new KeyboardEvent("keydown",{key:"k",ctrlKey:true}))}>⌘ / Ctrl K</button><Link href="/notifications" className="btn btn-soft" aria-label="Notifications"><Bell size={15}/></Link></div></header><div className="page-wrap">{children}</div></main><CommandPalette/><DemoScenario/>
 </div>
}
