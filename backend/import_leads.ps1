# Import all Phantombuster leads directly into backend
$S3_URL = "https://phantombuster.s3.amazonaws.com/Cs4nkYT0uvU/E65nX3Qg0nc9vbesze8j6g/result.json"
$BACKEND_URL = "http://localhost:8080/webhooks/phantombuster-direct"

Write-Host "Fetching leads from S3..." -ForegroundColor Cyan
$profiles = Invoke-RestMethod -Uri $S3_URL -Method GET
Write-Host "Got $($profiles.Count) profiles. Sending to backend..." -ForegroundColor Cyan

$payload = @{
    status      = "finished"
    agentId     = "7369249021927315"
    containerId = "manual-import"
    resultObject = ($profiles | ConvertTo-Json -Depth 10 -Compress)
} | ConvertTo-Json -Depth 5

$result = Invoke-RestMethod -Uri $BACKEND_URL -Method POST -Body $payload -ContentType "application/json"
Write-Host "Backend response:" -ForegroundColor Green
$result | ConvertTo-Json -Depth 5
