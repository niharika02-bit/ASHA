"use client";
import { create } from "zustand";
import { UserRole } from "@/types";

type DemoState = {
  role: UserRole;
  demoEvent: number;
  demoRunning: boolean;
  demoPaused: boolean;
  backendConnected: boolean;
  setRole: (role: UserRole)=>void;
  setBackendConnected:(value:boolean)=>void;
  syncDemo:(event:number,running:boolean)=>void;
  startDemo: ()=>void;
  pauseDemo: ()=>void;
  resumeDemo: ()=>void;
  resetDemo: ()=>void;
  skipDemo: ()=>void;
  advanceDemo: ()=>void;
};

function signalBackendRefresh(){ if(typeof window!=="undefined") window.dispatchEvent(new Event("asha:backend-refresh")); }

export const useAshaStore = create<DemoState>((set)=>( {
  role:"Police", demoEvent:0, demoRunning:false, demoPaused:false, backendConnected:false,
  setRole:(role)=>{set({role});setTimeout(signalBackendRefresh,0)},
  setBackendConnected:(backendConnected)=>set({backendConnected}),
  syncDemo:(demoEvent,demoRunning)=>set({demoEvent,demoRunning,demoPaused:false}),
  startDemo:()=>set({demoRunning:true,demoPaused:false,demoEvent:1}),
  pauseDemo:()=>set({demoPaused:true}), resumeDemo:()=>set({demoPaused:false}),
  resetDemo:()=>set({demoRunning:false,demoPaused:false,demoEvent:0}),
  skipDemo:()=>set(s=>({demoEvent:Math.min(9,s.demoEvent+1),demoRunning:s.demoEvent<8})),
  advanceDemo:()=>set(s=>({demoEvent:Math.min(9,s.demoEvent+1),demoRunning:s.demoEvent<8}))
}));
