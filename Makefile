.PHONY: up down rebuild logs ps reset smoke doctor frontend backend ai test-backend test-frontend test-ai

up:
	docker compose up --build

down:
	docker compose down

rebuild:
	docker compose down && docker compose up --build

logs:
	docker compose logs -f --tail=100

ps:
	docker compose ps

reset:
	curl -fsS -X POST -H 'X-Asha-Role: Police' -H 'X-Asha-User: aarav-sharma' http://localhost:8080/api/v1/demo/reset

smoke:
	bash scripts/smoke-test.sh

doctor:
	bash scripts/doctor.sh

frontend:
	npm run dev

backend:
	cd backend-go && USE_MEMORY_STORE=true AI_SERVICE_URL=http://localhost:8000 go run ./cmd/server

ai:
	cd ai-service && uvicorn main:app --reload --port 8000

test-backend:
	cd backend-go && go test ./...

test-frontend:
	npm run typecheck && npm run build


test-ai:
	cd ai-service && python3 test_contract.py
