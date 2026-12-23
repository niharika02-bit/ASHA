#!/usr/bin/env sh
set -u

ok(){ printf '  [ok] %s\n' "$1"; }
warn(){ printf '  [!]  %s\n' "$1"; }
fail(){ printf '  [x]  %s\n' "$1"; }

printf '\nProject Asha environment doctor\n\n'

if command -v docker >/dev/null 2>&1; then
  ok "Docker is installed"
  if docker compose version >/dev/null 2>&1; then ok "Docker Compose is available"; else fail "Docker Compose plugin not found"; fi
else
  warn "Docker is not installed. Use the manual local-development path in START_HERE.md."
fi

if command -v curl >/dev/null 2>&1; then ok "curl is available"; else warn "curl not found; smoke-test script needs curl"; fi
if command -v node >/dev/null 2>&1; then ok "Node: $(node --version)"; else warn "Node not found (needed outside Docker)"; fi
if command -v go >/dev/null 2>&1; then ok "Go: $(go version | awk '{print $3}')"; else warn "Go not found (needed outside Docker)"; fi
if command -v python3 >/dev/null 2>&1; then ok "Python: $(python3 --version 2>&1 | awk '{print $2}')"; else warn "Python 3 not found (needed outside Docker)"; fi

printf '\nRunning service checks (these are optional until the stack is started):\n'
if curl -fsS --max-time 2 http://localhost:3000 >/dev/null 2>&1; then ok "Web UI responds on http://localhost:3000"; else warn "Web UI not responding on :3000"; fi
if curl -fsS --max-time 2 http://localhost:8080/health >/dev/null 2>&1; then ok "Go API responds on http://localhost:8080"; else warn "Go API not responding on :8080"; fi
if curl -fsS --max-time 2 http://localhost:8080/ready >/dev/null 2>&1; then ok "Go API readiness passes"; else warn "Go API readiness not passing yet"; fi
if curl -fsS --max-time 2 http://localhost:8000/health >/dev/null 2>&1; then ok "AI contract service responds on http://localhost:8000"; else warn "AI service not responding on :8000"; fi

printf '\nNext commands:\n'
printf '  docker compose up --build\n'
printf '  make smoke\n'
printf '  open http://localhost:3000/settings\n\n'
