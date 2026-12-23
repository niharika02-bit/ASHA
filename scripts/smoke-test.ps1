$ErrorActionPreference = "Stop"
$Root = if ($env:ASHA_API_ROOT) { $env:ASHA_API_ROOT } else { "http://localhost:8080" }
$Api = "$Root/api/v1"
$Police = @{ "X-Asha-Role" = "Police"; "X-Asha-User" = "aarav-sharma" }
$Citizen = @{ "X-Asha-Role" = "Citizen"; "X-Asha-User" = "citizen-demo" }
$Family = @{ "X-Asha-Role" = "Family"; "X-Asha-User" = "mehra-family" }
function Pass($m) { Write-Host "  [ok] $m" -ForegroundColor Green }
function Expect-Status([scriptblock]$Call, [int]$Status, [string]$Label) {
  try { & $Call | Out-Null; if ($Status -ge 400) { throw "Expected HTTP $Status" }; Pass $Label }
  catch { if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq $Status) { Pass $Label } else { throw } }
}
Write-Host "`nProject Asha full-stack API smoke test" -ForegroundColor Cyan
Write-Host "API: $Root`n"
$health = Invoke-WebRequest "$Root/health"; if (-not $health.Headers["X-Request-ID"]) { throw "Missing X-Request-ID" }; Pass "API liveness + request tracing"
Invoke-RestMethod "$Root/ready" | Out-Null; Pass "API readiness / repository"
Invoke-RestMethod "$Api/meta" | Out-Null; Pass "Runtime metadata"
Invoke-RestMethod "$Api/demo/reset" -Method Post -Headers $Police | Out-Null; Pass "Demo baseline reset"
Invoke-RestMethod "$Api/cases" -Headers $Citizen | Out-Null; Pass "Citizen public case access"
Expect-Status { Invoke-RestMethod "$Api/matches" -Headers $Citizen } 403 "Citizen blocked from match queue"
Expect-Status { Invoke-RestMethod "$Api/cases/MP-2026-04798" -Headers $Citizen } 403 "Private case visibility enforced"
Invoke-RestMethod "$Api/family/cases/MP-2026-04831/updates" -Headers $Family | Out-Null; Pass "Owning family receives safe updates"
Expect-Status { Invoke-RestMethod "$Api/cases/MP-2026-04772/status" -Method Patch -Headers $Police -ContentType "application/json" -Body '{"status":"active-search"}' } 409 "Invalid case transition rejected"
Invoke-RestMethod "$Api/matches/M-2201/review" -Method Post -Headers $Police -ContentType "application/json" -Body '{"state":"plausible","note":"PowerShell smoke test"}' | Out-Null; Pass "Human review persists"
Invoke-RestMethod "$Api/sightings/S-1042/verify" -Method Post -Headers $Police | Out-Null; Pass "Plausible sighting verified separately"
$audit = Invoke-RestMethod "$Api/audit?limit=30" -Headers $Police; if (-not ($audit.action -contains "sighting.verify")) { throw "Verification audit event missing" }; Pass "Audit trail records verification"
Invoke-RestMethod "$Api/demo/reset" -Method Post -Headers $Police | Out-Null; Pass "Demo restored"
Write-Host "`nAll Project Asha smoke checks passed." -ForegroundColor Green
