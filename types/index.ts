export type RiskLevel = "critical" | "high" | "medium" | "low";
export type CaseStatus = "verified" | "active-search" | "under-review" | "resolved";
export type VerificationState = "unverified" | "plausible" | "verified" | "rejected" | "duplicate";
export type UserRole = "Citizen" | "Family" | "Police" | "NGO" | "Hospital";

export interface GeoPoint { lat: number; lng: number; label: string; }
export interface MissingCase {
  id: string; name: string; age: number; status: CaseStatus; risk: RiskLevel;
  lastSeenAt: string; lastSeen: GeoPoint; clothing: string; height: string;
  medical?: string; identifiers: string[]; referenceAssetIds?: string[]; imageTone: string;
}
export interface Sighting {
  id: string; caseId?: string; createdAt: string; location: GeoPoint; state: VerificationState;
  direction?: string; notes?: string; imageQuality: number; preciseRestricted: boolean; assetId?: string; duplicateOf?: string;
}
export interface MatchCandidate {
  id: string; sightingId: string; caseId: string; similarity: number; imageQuality: number;
  timeRelevance: "High" | "Medium" | "Low"; distancePlausibility: "Strong" | "Moderate" | "Weak";
  duplicateRisk: "Low" | "Medium" | "High"; leadScore: number; state: VerificationState;
  reasons: { label: string; score: number }[]; humanReviewerId?: string; reviewedAt?: string;
}
export interface Organization { id: string; name: string; type: string; region: string; verified: boolean; cases: number; lastSync: string; }
export interface VolunteerTask { id: string; sector: string; team: string; status: "completed" | "active" | "unassigned" | "restricted"; instruction: string; }
export interface ActivityEvent { id: string; type: string; title: string; detail: string; time: string; priority: "critical" | "important" | "information"; }
export interface ConsentRecord { caseId?: string; publicProfile: boolean; facialMatching: boolean; localAlerts: boolean; partnerSharing: boolean; updatedAt?: string; }
export interface Notification { id: string; priority: "critical" | "important" | "information"; title: string; detail: string; kind: string; read: boolean; createdAt: string; }
export interface FamilyUpdate { id: string; caseId: string; title: string; detail: string; createdAt: string; }
export interface TimelineEvent { id: string; caseId: string; title: string; detail: string; createdAt: string; visibility: "family" | "responder"; }
export interface AuditEvent { id: string; actorId: string; actorRole: UserRole | "System"; action: string; entity: string; entityId: string; detail: string; createdAt: string; }
export interface DashboardSummary {
  activeCases: number; newSightings: number; matchesAwaitingReview: number; activeVolunteers: number;
  averageLeadTriageTime: string; backendMode: "memory" | "postgres" | string; databaseConnected: boolean; aiServiceConnected: boolean;
}
export interface AnalyticsSummary {
  activeCases: number; sightingsSubmitted: number; sightingsVerified: number; duplicatesSuppressed: number;
  medianReviewMinutes: number; casesResolved: number; alertReach: number; volunteerCoverageKm2: number;
  leadFunnel: Record<string, number>; leadSources: Record<string, number>;
}
export interface DemoState { step: number; running: boolean; updatedAt: string; message: string; }
export interface HealthStatus { status: string; service: string; mode: string; database: string; aiService: string; version: string; }
export interface SubmitSightingResponse { sighting: Sighting; message?: string; candidateGenerated?: boolean; candidate?: MatchCandidate; }

export interface MediaAsset { assetId: string; purpose: "sighting" | "reference"; contentType: string; sizeBytes: number; originalName: string; createdAt: string; }
export interface AIQualityResult { asset_id: string; usable: boolean; face_detected: boolean; image_quality: number; warnings: string[]; note: string; }
