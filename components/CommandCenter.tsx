"use client";
import { motion } from "framer-motion";
import { Activity, BellRing, Bot, CheckCircle2, Clock3, MapPin, Users } from "lucide-react";
import { AppShell } from "@/components/AppShell";
import { DelhiMap } from "@/components/DelhiMap";
import { activity as fallbackActivity } from "@/data/mock";
import { ashaApi } from "@/services/api";
import { useApiResource } from "@/hooks/useApiResource";
import type { DashboardSummary } from "@/types";

const fallbackSummary:DashboardSummary={activeCases:27,newSightings:13,matchesAwaitingReview:6,activeVolunteers:142,averageLeadTriageTime:"4m 18s",backendMode:"fallback",databaseConnected:false,aiServiceConnected:false};
export function CommandCenter(){
 const summary=useApiResource("dashboard-summary",ashaApi.dashboardSummary,fallbackSummary);
 const feed=useApiResource("activities",()=>ashaApi.listActivities(20),fallbackActivity);
 const kpis=[
  ["Active Cases",String(summary.data.activeCases),summary.connected?"live API count":"demo baseline"],
  ["New Sightings",String(summary.data.newSightings),"recent response signals"],
  ["AI Matches Awaiting Review",String(summary.data.matchesAwaitingReview),"human decision required"],
  ["Active Volunteers",String(summary.data.activeVolunteers),"authorized search campaign"],
  ["Average Lead Triage Time",summary.data.averageLeadTriageTime,"operational target"]
 ];
 return <AppShell><div style={{display:"flex",justifyContent:"space-between",alignItems:"end",gap:14,marginBottom:15}}><div><div className="eyebrow">Wednesday · 19 August 2026</div><h1 className="page-title">Good evening, Officer Sharma</h1><div className="subtle">Delhi Search Operations · verified response data</div></div><div className="chip-row"><span className={`status ${summary.connected?"green":"slate"}`}>{summary.connected?`${summary.data.backendMode} backend live`:"frontend fallback active"}</span><button className="btn btn-amber"><BellRing size={14}/> Activate alert</button></div></div>
 <div className="kpi-grid">{kpis.map(([label,value,foot],i)=><motion.div className="card kpi" key={label} initial={{y:10,opacity:0}} animate={{y:0,opacity:1}} transition={{delay:i*.06}}><div className="kpi-label">{label}</div><motion.div className="kpi-value" initial={{opacity:.3}} animate={{opacity:1}}>{value}</motion.div><div className="kpi-foot">{foot}</div></motion.div>)}</div>
 <div className="grid-main"><section className="card"><div className="panel-head"><div><div className="panel-title">Live search map</div><div className="subtle" style={{marginTop:3}}>Role-filtered operational picture · Central Delhi</div></div><div className="chip-row"><span className="chip active">Cases</span><span className="chip active">Sightings</span><span className="chip">Volunteers</span><span className="chip">Search zones</span><span className="chip">Organizations</span></div></div><DelhiMap/></section>
 <aside className="card"><div className="panel-head"><div><div className="panel-title">Live operations</div><div className="subtle" style={{marginTop:3}}>{feed.connected?"Backend activity stream · newest first":"Synthetic fallback activity · backend disconnected"}</div></div><Activity size={15}/></div><div className="feed">{feed.data.slice(0,10).map((e,i)=>{const Icon=e.type==="AI"?Bot:e.type==="Sighting"?MapPin:e.type==="Verification"?CheckCircle2:e.type==="Volunteer"?Users:Clock3; return <motion.div className="feed-item" key={e.id} initial={{x:9,opacity:0}} animate={{x:0,opacity:1}} transition={{delay:i*.05}}><div className={`feed-icon ${e.type.toLowerCase()}`}><Icon size={14}/></div><div className="feed-copy"><strong>{e.title}</strong><p>{e.detail}</p></div><span className="feed-time">{e.time}</span></motion.div>})}</div></aside></div></AppShell>}
