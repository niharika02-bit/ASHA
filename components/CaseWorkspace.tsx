"use client";
import { motion } from "framer-motion";
import { BellRing, CheckCircle2, ClipboardPen, RadioTower, Users } from "lucide-react";
import { AppShell } from "@/components/AppShell";
import { DelhiMap } from "@/components/DelhiMap";
import { cases } from "@/data/mock";
import { initials } from "@/lib/utils";
import { ashaApi } from "@/services/api";
import { refreshBackendViews, useApiResource } from "@/hooks/useApiResource";
import { useAshaStore } from "@/lib/store";
import type { TimelineEvent } from "@/types";

const fallbackTimeline:TimelineEvent[]=[
 {id:"T1",caseId:"MP-2026-04831",createdAt:"2026-08-08T18:42:00+05:30",title:"Last confirmed sighting",detail:"Connaught Place · confirmed by family",visibility:"family"},
 {id:"T2",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:04:00+05:30",title:"Case registered",detail:"Reference images and consent received",visibility:"family"},
 {id:"T3",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:12:00+05:30",title:"Police verification completed",detail:"Case approved for active search",visibility:"family"},
 {id:"T4",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:14:00+05:30",title:"Local alert activated",detail:"Targeted alert radius enabled",visibility:"family"},
 {id:"T5",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:38:00+05:30",title:"First citizen sighting submitted",detail:"Exact coordinates restricted",visibility:"responder"},
 {id:"T6",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:39:00+05:30",title:"AI candidate generated",detail:"Possible match · 87% visual similarity",visibility:"responder"},
 {id:"T7",caseId:"MP-2026-04831",createdAt:"2026-08-08T19:41:00+05:30",title:"Lead escalated for human review",detail:"Awaiting authorized decision",visibility:"responder"},
];
const formatTime=(v:string)=>{const d=new Date(v);return Number.isNaN(d.getTime())?v:d.toLocaleTimeString("en-IN",{hour:"numeric",minute:"2-digit"})};
const formatLastSeen=(v:string)=>{const d=new Date(v);return Number.isNaN(d.getTime())?v:d.toLocaleString("en-IN",{day:"numeric",month:"short",year:"numeric",hour:"numeric",minute:"2-digit"})};
export function CaseWorkspace(){
 const role=useAshaStore(s=>s.role);const caseResource=useApiResource("case-ananya",()=>ashaApi.getCase("MP-2026-04831"),cases[0]);const timelineResource=useApiResource("timeline-ananya",()=>ashaApi.caseTimeline("MP-2026-04831"),fallbackTimeline);
 const c=caseResource.data;const canOperate=role==="Police";
 const setStatus=async(status:"active-search"|"resolved")=>{try{await ashaApi.setCaseStatus(c.id,status);refreshBackendViews()}catch{}}
 return <AppShell title="Case workspace" eyebrow="Verified active case"><div className="card case-hero"><div className="portrait">{initials(c.name)}</div><div><div className="eyebrow">{c.id}</div><div className="case-title">{c.name}</div><div className="meta-row"><span className={`status ${c.status==="resolved"?"green":"red"}`}>{c.status.replace("-"," ")}</span><span className="status amber">{c.risk} risk</span><span>Age {c.age}</span><span>·</span><span>Last seen {c.lastSeen.label}</span><span>·</span><span>{formatLastSeen(c.lastSeenAt)}</span></div></div>{canOperate&&<div className="case-actions"><button className="btn btn-soft"><ClipboardPen size={13}/> Update case</button><button className="btn btn-amber" onClick={()=>void setStatus("active-search")}><RadioTower size={13}/> Activate alert</button><button className="btn btn-blue"><Users size={13}/> Assign team</button><button className="btn btn-soft" onClick={()=>void setStatus("resolved")}><CheckCircle2 size={13}/> Close case</button></div>}</div>
<div className="card" style={{marginTop:14}}><div className="tabs">{["Overview","Sightings","AI Matches","Timeline","Search Teams","Documents","Audit"].map((t,i)=><span className={`tab ${i===0?"active":""}`} key={t}>{t}</span>)}</div><div className="info-list"><div className="info-cell"><div className="info-label">Height</div><div className="info-value">{c.height}</div></div><div className="info-cell"><div className="info-label">Clothing</div><div className="info-value">{c.clothing}</div></div><div className="info-cell"><div className="info-label">Medical consideration</div><div className="info-value">{c.medical||"Restricted for this role"}</div></div><div className="info-cell"><div className="info-label">Identifier</div><div className="info-value">{c.identifiers[0]||"Restricted for this role"}</div></div><div className="info-cell"><div className="info-label">Data source</div><div className="info-value">{caseResource.connected?"Asha API · server-authorized response":"Typed demo fallback"}</div></div><div className="info-cell"><div className="info-label">Precise location</div><div className="info-value">{role==="Police"?"Authorized responder precision":"Approximate location only"}</div></div></div></div>
<div className="detail-grid"><section className="card"><div className="panel-head"><div><div className="panel-title">Operational geography</div><div className="subtle" style={{marginTop:3}}>Last-known location, sightings and approximate search radius</div></div><span className={`status ${role==="Police"?"blue":"slate"}`}>{role==="Police"?"responder view":"protected view"}</span></div><DelhiMap/></section><aside className="card"><div className="panel-head"><div><div className="panel-title">Case timeline</div><div className="subtle" style={{marginTop:3}}>{timelineResource.connected?"Role-filtered by the backend":"Fallback operational sequence"}</div></div><BellRing size={14}/></div><div className="timeline">{timelineResource.data.map((event,i)=><motion.div className="timeline-item" key={event.id} initial={{y:8,opacity:0}} animate={{y:0,opacity:1}} transition={{delay:i*.08}}><div className="timeline-time">{formatTime(event.createdAt)}</div><div className="timeline-track"><div className="timeline-dot"/></div><div className="timeline-copy"><strong>{event.title}</strong><p>{event.detail}</p></div></motion.div>)}</div></aside></div></AppShell>}
