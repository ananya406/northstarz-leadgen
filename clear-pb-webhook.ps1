# Run this once to clear the PhantomBuster webhook URL
# PowerShell: .\clear-pb-webhook.ps1

Write-Host "Clearing PhantomBuster webhook..." -ForegroundColor Yellow

$pbPayload = '{"id":"7369249021927315","notifications":{"webhook":null}}'

try {
    $response = Invoke-RestMethod `
        -Uri "https://api.phantombuster.com/api/v2/agent/save" `
        -Method POST `
        -Headers @{
            "X-Phantombuster-Key" = "yp34BeprMWa0AgW9tCwWplsZii54MyPzQ4RFbtRSxiI"
            "Content-Type" = "application/json"
        } `
        -Body $pbPayload
    Write-Host "Done. PB webhook cleared." -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json) -ForegroundColor DarkGray
} catch {
    Write-Host "API call failed: $_" -ForegroundColor Red
    Write-Host "If this keeps failing, clear it manually:" -ForegroundColor Yellow
    Write-Host "  1. Go to https://app.phantombuster.com" -ForegroundColor White
    Write-Host "  2. Open your LinkedIn Sales Navigator agent" -ForegroundColor White
    Write-Host "  3. Settings tab -> Notifications -> delete the Webhook URL -> Save" -ForegroundColor White
}
