"""Project Asha AI decision-support service.

Hackathon-safe contract service: it demonstrates image-quality screening and
candidate ranking semantics without performing real face recognition.
"""
from __future__ import annotations

from typing import Literal

from fastapi import FastAPI
from pydantic import BaseModel, Field

app = FastAPI(
    title="Project Asha AI Decision Support",
    version="0.3.0",
    description=(
        "Decision-support contract for image quality and candidate ranking. "
        "Outputs are possible matches for human review, never identity claims."
    ),
)


class Location(BaseModel):
    lat: float = Field(ge=-90, le=90)
    lng: float = Field(ge=-180, le=180)


class QualityRequest(BaseModel):
    asset_id: str = Field(min_length=1, max_length=200)
    simulated_quality: float | None = Field(default=None, ge=0, le=1)


class CandidateRequest(BaseModel):
    sighting_id: str = Field(min_length=1, max_length=200)
    case_scope: Literal["verified_active_cases"] = "verified_active_cases"
    image_quality: float = Field(default=0.86, ge=0, le=1)
    location: Location | None = None


def stable_fraction(value: str) -> float:
    """Tiny deterministic signal so demo outputs are repeatable across runs."""
    total = sum((i + 1) * ord(ch) for i, ch in enumerate(value))
    return (total % 1000) / 1000


@app.get("/health")
def health():
    return {
        "status": "ok",
        "service": "asha-ai",
        "mode": "deterministic-demo-contract",
        "biometric_identification": False,
        "version": "0.3.0",
    }


@app.get("/v1/info")
def info():
    return {
        "service": "asha-ai",
        "mode": "deterministic-hackathon-contract",
        "performs_biometric_identification": False,
        "outputs": ["image_quality", "candidate_ranking"],
        "human_verification_required": True,
        "production_model_loaded": False,
        "governance_note": (
            "Replace deterministic scoring only after legal review, consent policy, "
            "bias evaluation, threshold calibration, security review and documented human oversight."
        ),
    }


@app.post("/v1/quality")
def quality(req: QualityRequest):
    base = req.simulated_quality
    if base is None:
        base = 0.78 + stable_fraction(req.asset_id) * 0.18
    score = round(min(0.98, max(0.35, base)), 2)
    usable = score >= 0.55
    return {
        "asset_id": req.asset_id,
        "usable": usable,
        "face_detected": usable,
        "image_quality": score,
        "warnings": [] if usable else ["Image quality is too low for reliable candidate retrieval."],
        "note": (
            "Deterministic hackathon output. No real biometric model is running; "
            "replace this service only after legal, safety, bias and model-governance review."
        ),
    }


@app.post("/v1/candidates")
def candidates(req: CandidateRequest):
    seed = stable_fraction(req.sighting_id)
    similarity = round(min(0.91, 0.79 + seed * 0.1), 2)
    quality_points = round(req.image_quality * 10)
    similarity_points = round(similarity * 48)
    recency_points = 14
    geo_points = 11 if req.location else 8
    duplicate_points = 8
    lead_score = min(94, similarity_points + quality_points + recency_points + geo_points + duplicate_points)

    return {
        "sighting_id": req.sighting_id,
        "output_type": "candidate_ranking_not_identification",
        "human_verification_required": True,
        "candidates": [
            {
                "case_id": "MP-2026-04831",
                "visual_similarity": similarity,
                "lead_score": lead_score,
                "factors": [
                    {"name": "visual_similarity", "contribution": similarity_points},
                    {"name": "recency", "contribution": recency_points},
                    {"name": "geographic_plausibility", "contribution": geo_points},
                    {"name": "image_quality", "contribution": quality_points},
                    {"name": "duplicate_check", "contribution": duplicate_points},
                ],
                "verification_state": "awaiting_human_review",
            }
        ],
        "disclaimer": "Candidate ordering assists review; it does not establish identity.",
    }
