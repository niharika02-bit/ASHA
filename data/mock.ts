import { ActivityEvent, MatchCandidate, MissingCase, Organization, Sighting, VolunteerTask } from "@/types";

export const cases: MissingCase[] = [
  { id:"MP-2026-04831", name:"Ananya Mehra", age:19, status:"active-search", risk:"high", lastSeenAt:"8 Aug 2026 · 6:42 PM", lastSeen:{lat:28.6315,lng:77.2167,label:"Connaught Place, New Delhi"}, clothing:"Cream kurta, navy jeans, white sneakers", height:"165 cm", medical:"Carries an inhaler", identifiers:["Small crescent birthmark near left wrist","Silver thread bracelet"], imageTone:"amber" },
  { id:"MP-2026-04812", name:"Kabir Sethi", age:16, status:"verified", risk:"medium", lastSeenAt:"8 Aug 2026 · 4:10 PM", lastSeen:{lat:28.6139,lng:77.2090,label:"India Gate, New Delhi"}, clothing:"Grey hoodie, black trousers", height:"171 cm", identifiers:["Blue backpack"], imageTone:"blue" },
  { id:"MP-2026-04798", name:"Meera Das", age:67, status:"active-search", risk:"high", lastSeenAt:"8 Aug 2026 · 2:22 PM", lastSeen:{lat:28.5562,lng:77.1000,label:"Vasant Vihar, New Delhi"}, clothing:"Green sari, beige shawl", height:"157 cm", medical:"May appear disoriented", identifiers:["Round glasses"], imageTone:"emerald" },
  { id:"MP-2026-04772", name:"Rohan Iyer", age:24, status:"under-review", risk:"low", lastSeenAt:"7 Aug 2026 · 11:30 PM", lastSeen:{lat:28.5244,lng:77.1855,label:"Saket, New Delhi"}, clothing:"Black T-shirt, khaki trousers", height:"178 cm", identifiers:["Canvas messenger bag"], imageTone:"slate" },
  { id:"MP-2026-04761", name:"Zoya Khan", age:14, status:"verified", risk:"high", lastSeenAt:"7 Aug 2026 · 7:05 PM", lastSeen:{lat:28.6519,lng:77.2315,label:"Kashmere Gate, New Delhi"}, clothing:"School uniform, maroon sweater", height:"152 cm", identifiers:["Red water bottle"], imageTone:"rose" }
];

export const sightings: Sighting[] = [
  {id:"S-1042", caseId:"MP-2026-04831", createdAt:"2 min ago", location:{lat:28.635,lng:77.221,label:"Barakhamba Road"}, state:"unverified", direction:"East toward Mandi House", notes:"Seen near metro exit", imageQuality:92, preciseRestricted:true},
  {id:"S-1041", caseId:"MP-2026-04831", createdAt:"11 min ago", location:{lat:28.628,lng:77.219,label:"Janpath"}, state:"plausible", imageQuality:81, preciseRestricted:true},
  {id:"S-1039", caseId:"MP-2026-04798", createdAt:"18 min ago", location:{lat:28.57,lng:77.12,label:"Munirka"}, state:"verified", imageQuality:88, preciseRestricted:true},
  ...Array.from({length:7}).map((_,i)=>({id:`S-${1038-i}`, createdAt:`${24+i*7} min ago`, location:{lat:28.61+i*.003,lng:77.20-i*.002,label:["Rajiv Chowk","Patel Chowk","Mandi House","Karol Bagh"][i%4]}, state:(i%3===0?"rejected":"unverified") as Sighting["state"], imageQuality:70+i*2, preciseRestricted:true}))
];

export const matches: MatchCandidate[] = [
  {id:"M-2201",sightingId:"S-1042",caseId:"MP-2026-04831",similarity:87,imageQuality:92,timeRelevance:"High",distancePlausibility:"Strong",duplicateRisk:"Low",leadScore:84,state:"unverified",reasons:[{label:"Strong visual similarity",score:42},{label:"Recent sighting",score:14},{label:"Plausible travel radius",score:11},{label:"High-quality image",score:9},{label:"No duplicate detected",score:8}]},
  {id:"M-2197",sightingId:"S-1041",caseId:"MP-2026-04831",similarity:79,imageQuality:81,timeRelevance:"High",distancePlausibility:"Strong",duplicateRisk:"Low",leadScore:76,state:"plausible",reasons:[{label:"Visual similarity",score:35},{label:"Recent sighting",score:14},{label:"Plausible travel radius",score:12},{label:"Usable image",score:8},{label:"No duplicate detected",score:7}]},
  {id:"M-2188",sightingId:"S-1039",caseId:"MP-2026-04798",similarity:74,imageQuality:88,timeRelevance:"Medium",distancePlausibility:"Moderate",duplicateRisk:"Low",leadScore:69,state:"unverified",reasons:[{label:"Visual similarity",score:33},{label:"Image quality",score:10},{label:"Time relevance",score:9},{label:"Geographic plausibility",score:9},{label:"No duplicate",score:8}]},
  {id:"M-2182",sightingId:"S-1036",caseId:"MP-2026-04812",similarity:72,imageQuality:76,timeRelevance:"Medium",distancePlausibility:"Strong",duplicateRisk:"Medium",leadScore:65,state:"unverified",reasons:[{label:"Visual similarity",score:31},{label:"Geographic plausibility",score:12},{label:"Time relevance",score:8},{label:"Image quality",score:7},{label:"Duplicate penalty",score:7}]},
  {id:"M-2175",sightingId:"S-1034",caseId:"MP-2026-04761",similarity:68,imageQuality:80,timeRelevance:"Low",distancePlausibility:"Weak",duplicateRisk:"Low",leadScore:55,state:"rejected",reasons:[{label:"Visual similarity",score:30},{label:"Image quality",score:8},{label:"Time relevance",score:6},{label:"Geographic plausibility",score:4},{label:"No duplicate",score:7}]}
];

export const volunteers: VolunteerTask[] = [
  {id:"V-01",sector:"A1",team:"Team Yamuna",status:"completed",instruction:"Walk designated public route and report observations only."},
  {id:"V-02",sector:"A2",team:"Team Lotus",status:"active",instruction:"Cover public entrances around the metro corridor."},
  {id:"V-03",sector:"A3",team:"Unassigned",status:"unassigned",instruction:"Await coordinator assignment."},
  {id:"V-04",sector:"B1",team:"Responder-only",status:"restricted",instruction:"Restricted operational sector."},
  ...Array.from({length:6}).map((_,i)=>({id:`V-${i+5}`,sector:`C${i+1}`,team:`Team ${["Asha","Dilli","Hope","Nayi","Sahara","Udaan"][i]}`,status:(i<3?"completed":"active") as VolunteerTask["status"],instruction:"Walk designated public route. Do not approach or follow anyone."}))
];

export const organizations: Organization[] = [
  {id:"O-01",name:"Central District Police",type:"Police",region:"New Delhi",verified:true,cases:18,lastSync:"Just now"},
  {id:"O-02",name:"Sahaay Civic Response",type:"NGO",region:"Delhi NCR",verified:true,cases:7,lastSync:"3 min ago"},
  {id:"O-03",name:"Lok Nayak Hospital",type:"Hospital",region:"Central Delhi",verified:true,cases:2,lastSync:"12 min ago"},
  {id:"O-04",name:"Seva Night Shelter",type:"Shelter",region:"Paharganj",verified:true,cases:4,lastSync:"21 min ago"},
  {id:"O-05",name:"Child Care Network",type:"CCI",region:"Delhi NCR",verified:true,cases:5,lastSync:"34 min ago"}
];

export const activity: ActivityEvent[] = [
  {id:"E-1",type:"AI",title:"Possible match generated",detail:"Sighting S-1042 · Ananya Mehra · 87% visual similarity",time:"Just now",priority:"important"},
  {id:"E-2",type:"Sighting",title:"Citizen sighting",detail:"Barakhamba Road · exact location protected",time:"2 min ago",priority:"important"},
  {id:"E-3",type:"Verification",title:"Verifier action",detail:"Officer Rao marked S-1041 as plausible",time:"6 min ago",priority:"information"},
  {id:"E-4",type:"Volunteer",title:"Sector coverage complete",detail:"Team Yamuna · Sector A1",time:"9 min ago",priority:"information"},
  {id:"E-5",type:"Alert",title:"Search radius updated",detail:"Verified lead changed operational search area",time:"12 min ago",priority:"critical"},
  ...Array.from({length:15}).map((_,i)=>({id:`E-${i+6}`,type:["Case","Sighting","AI","Organization"][i%4],title:["Case note added","Sighting quality passed","Candidate ranking refreshed","Partner acknowledged alert"][i%4],detail:["Investigator timeline updated","Image quality sufficient for review","Uncertainty factors recalculated","Coordination channel active"][i%4],time:`${18+i*4} min ago`,priority:"information" as const}))
];
