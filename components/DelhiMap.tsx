"use client";
import { motion } from "framer-motion";
import { ShieldCheck } from "lucide-react";

export function DelhiMap({landing=false,expanded=false}:{landing?:boolean;expanded?:boolean}){
  const markers=[
    {c:"red",l:"42%",t:"43%",label:"Last known · Connaught Place"},
    {c:"amber",l:"59%",t:"37%",label:"S-1042 · Under review"},
    {c:"green",l:"31%",t:"56%",label:"Verified sighting"},
    {c:"blue",l:"68%",t:"62%",label:"Candidate area"},
  ];
  return <div className="map-frame" style={expanded?{height:"calc(100vh - 128px)",borderRadius:17}:undefined}>
    <div className="map-bg"/><div className="map-grid"/><div className="road one"/><div className="road two"/><div className="road three"/><div className="road four"/>
    <div className="map-ring"/><div className="map-ring two"/>
    {markers.map((m,i)=><motion.div key={m.label} className={`marker ${m.c}`} style={{left:m.l,top:m.t}} initial={{scale:0,opacity:0}} animate={{scale:1,opacity:1}} transition={{delay:.35+i*.22,type:"spring",stiffness:190}} title={m.label}/>) }
    {[{l:"22%",t:"30%"},{l:"52%",t:"68%"},{l:"75%",t:"30%"},{l:"15%",t:"69%"},{l:"82%",t:"52%"}].map((p,i)=><motion.div key={i} className="mini-node" style={{left:p.l,top:p.t}} animate={{opacity:[.45,1,.45]}} transition={{duration:3,delay:i*.4,repeat:Infinity}} />)}
    {!landing && <><div className="map-label" style={{left:"45%",top:"31%"}}>Sector C · 63% covered</div><div className="map-label" style={{left:"61%",top:"44%"}}>S-1042 · 2m ago</div></>}
    {landing && <motion.div className="floating-match" initial={{y:20,opacity:0}} animate={{y:0,opacity:1}} transition={{delay:1.5,duration:.6}}><div className="top"><span>AI suggested</span><span>87%</span></div><strong>Possible match</strong><div style={{fontSize:9,color:"#8fa3b8",marginBottom:8}}>Awaiting authorized human review</div><div className="score-line"><span/></div></motion.div>}
    <div className="map-legend"><div className="legend-box"><span className="legend-item"><i className="legend-dot" style={{background:"#ef4444"}}/>Case</span><span className="legend-item"><i className="legend-dot" style={{background:"#f59e0b"}}/>Unverified</span><span className="legend-item"><i className="legend-dot" style={{background:"#10b981"}}/>Verified</span><span className="legend-item"><i className="legend-dot" style={{background:"#3b82f6"}}/>AI candidate</span></div><div className="privacy-tag"><ShieldCheck size={11}/> precise locations restricted</div></div>
  </div>
}
