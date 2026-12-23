"""Small dependency-light contract check for the hackathon AI service.
Run: python test_contract.py
"""
from fastapi.testclient import TestClient
from main import app

client = TestClient(app)

health = client.get("/health")
assert health.status_code == 200
assert health.json()["biometric_identification"] is False

info = client.get("/v1/info")
assert info.status_code == 200
assert info.json()["human_verification_required"] is True
assert info.json()["production_model_loaded"] is False

quality = client.post("/v1/quality", json={"asset_id": "asset-contract-test.png", "simulated_quality": 0.9})
assert quality.status_code == 200
q = quality.json()
assert q["usable"] is True
assert 0 <= q["image_quality"] <= 1

candidates = client.post(
    "/v1/candidates",
    json={
        "sighting_id": "S-CONTRACT-1",
        "case_scope": "verified_active_cases",
        "image_quality": 0.9,
        "location": {"lat": 28.63, "lng": 77.22},
    },
)
assert candidates.status_code == 200
payload = candidates.json()
assert payload["output_type"] == "candidate_ranking_not_identification"
assert payload["human_verification_required"] is True
assert payload["candidates"][0]["verification_state"] == "awaiting_human_review"

print("AI contract checks passed")
