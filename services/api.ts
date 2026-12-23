import type {
  ActivityEvent, AnalyticsSummary, AuditEvent, ConsentRecord, DashboardSummary, DemoState, FamilyUpdate,
  AIQualityResult, HealthStatus, MatchCandidate, MediaAsset, MissingCase, Notification, Organization, Sighting,
  SubmitSightingResponse, TimelineEvent, UserRole, VolunteerTask
} from "@/types";
import { useAshaStore } from "@/lib/store";

const ROOT = process.env.NEXT_PUBLIC_API_ROOT || "http://localhost:8080";
const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL || `${ROOT}/api/v1`;
const REQUEST_TIMEOUT_MS = 8000;

export class AshaApiError extends Error {
  status: number;
  code?: string;
  constructor(message: string, status: number, code?: string) {
    super(message); this.name = "AshaApiError"; this.status = status; this.code = code;
  }
}

const demoUsers = { Police:"aarav-sharma", Family:"mehra-family", NGO:"sahaay-coordinator", Hospital:"lnjp-partner-desk", Citizen:"citizen-demo" } as const;
function roleHeaders(role:UserRole) { return { "X-Asha-Role": role, "X-Asha-User": demoUsers[role] }; }
function identityHeaders() {
  const role = typeof window !== "undefined" ? useAshaStore.getState().role : "Police";
  return roleHeaders(role);
}

async function request<T>(path: string, init?: RequestInit, root = API_BASE): Promise<T> {
  const isFormData = typeof FormData !== "undefined" && init?.body instanceof FormData;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  try {
    const res = await fetch(`${root}${path}`, {
      ...init,
      signal: init?.signal ?? controller.signal,
      headers: { ...(isFormData ? {} : { "Content-Type":"application/json" }), ...identityHeaders(), ...(init?.headers || {}) },
      cache: "no-store",
    });
    if (!res.ok) {
      let payload: {error?:string;code?:string} = {};
      try { payload = await res.json(); } catch {}
      throw new AshaApiError(payload.error || `Asha API ${res.status}`, res.status, payload.code);
    }
    if (res.status === 204) return undefined as T;
    return res.json() as Promise<T>;
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw new AshaApiError("Asha API request timed out", 0, "request_timeout");
    throw error;
  } finally {
    clearTimeout(timer);
  }
}

export const ashaApi = {
  health: () => request<HealthStatus>("/health", undefined, ROOT),
  ready: () => request<HealthStatus>("/ready", undefined, ROOT),
  uploadMedia: (file:File,purpose:"sighting"|"reference",role?:UserRole) => { const form = new FormData(); form.append("purpose",purpose); form.append("file",file); return request<MediaAsset>("/media",{method:"POST",body:form,headers:role?roleHeaders(role):undefined}); },
  mediaQuality: (assetId:string,role?:UserRole) => request<AIQualityResult>(`/media/${encodeURIComponent(assetId)}/quality`,{method:"POST",headers:role?roleHeaders(role):undefined}),

  dashboardSummary: () => request<DashboardSummary>("/dashboard/summary"),
  analyticsSummary: () => request<AnalyticsSummary>("/analytics/summary"),

  listCases: () => request<MissingCase[]>("/cases"),
  getCase: (id:string) => request<MissingCase>(`/cases/${encodeURIComponent(id)}`),
  createCase: (payload:Record<string,unknown>) => request<MissingCase>("/cases", {method:"POST", body:JSON.stringify(payload)}),
  setCaseStatus: (id:string,status:MissingCase["status"]) => request<MissingCase>(`/cases/${encodeURIComponent(id)}/status`,{method:"PATCH",body:JSON.stringify({status})}),
  caseTimeline: (id:string) => request<TimelineEvent[]>(`/cases/${encodeURIComponent(id)}/timeline`),
  getConsent: (id:string) => request<ConsentRecord>(`/cases/${encodeURIComponent(id)}/consent`),
  setConsent: (id:string,payload:ConsentRecord) => request<ConsentRecord>(`/cases/${encodeURIComponent(id)}/consent`,{method:"PUT",body:JSON.stringify(payload)}),

  listSightings: (caseId?:string) => request<Sighting[]>(`/sightings${caseId?`?caseId=${encodeURIComponent(caseId)}`:""}`),
  getSighting: (id:string) => request<Sighting>(`/sightings/${encodeURIComponent(id)}`),
  submitSighting: (payload:Partial<Sighting>,role?:UserRole) => request<SubmitSightingResponse>("/sightings",{method:"POST",body:JSON.stringify(payload),headers:role?roleHeaders(role):undefined}),
  verifySighting: (id:string) => request<Sighting>(`/sightings/${encodeURIComponent(id)}/verify`,{method:"POST"}),

  listMatches: () => request<MatchCandidate[]>("/matches"),
  getMatch: (id:string) => request<MatchCandidate>(`/matches/${encodeURIComponent(id)}`),
  reviewMatch: (id:string,state:"plausible"|"rejected",note="") => request<MatchCandidate>(`/matches/${encodeURIComponent(id)}/review`,{method:"POST",body:JSON.stringify({state,note})}),

  listOrganizations: () => request<Organization[]>("/organizations"),
  listVolunteerTasks: () => request<VolunteerTask[]>("/volunteer-tasks"),
  updateVolunteerTask: (id:string,payload:{status?:string;team?:string}) => request<VolunteerTask>(`/volunteer-tasks/${encodeURIComponent(id)}`,{method:"PATCH",body:JSON.stringify(payload)}),
  listActivities: (limit=20) => request<ActivityEvent[]>(`/activities?limit=${limit}`),
  listNotifications: (limit=30) => request<Notification[]>(`/notifications?limit=${limit}`),
  markNotificationsRead: () => request<void>("/notifications/read-all",{method:"PATCH"}),
  familyUpdates: (caseId:string) => request<FamilyUpdate[]>(`/family/cases/${encodeURIComponent(caseId)}/updates`),
  listAudit: (limit=100) => request<AuditEvent[]>(`/audit?limit=${limit}`),

  demoState: () => request<DemoState>("/demo/state"),
  advanceDemo: () => request<DemoState>("/demo/advance",{method:"POST"}),
  resetDemo: () => request<DemoState>("/demo/reset",{method:"POST"}),
};
