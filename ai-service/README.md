# Asha AI Decision-Support Service

This FastAPI service is intentionally a **contract/demo service**, not a face-recognition implementation.

It exposes two responsibilities that the Go API can call:

- `POST /v1/quality` — deterministic image-quality / usable-face screening.
- `POST /v1/candidates` — deterministic candidate ranking with explainability factors.

Every candidate response explicitly means **possible candidate for human review**, never identification. The output contains uncertainty, factor contributions and a required human-verification state.

## Run

```bash
python -m venv .venv
. .venv/bin/activate        # Windows PowerShell: .venv\\Scripts\\Activate.ps1
pip install -r requirements.txt
uvicorn main:app --reload --port 8000
```

Open `http://localhost:8000/docs` for the generated API explorer.

## Why this is deterministic

For a hackathon, the architecture needs to demonstrate the service boundary without implying that an unvalidated biometric model is production-ready. The deterministic service makes backend integration, failure handling, explainability and the full human-review flow testable with fictional data.

A real implementation would require a separately governed model pipeline, consent/legal review, threshold calibration, bias/error evaluation, retention policy, abuse controls and strict access auditing.
