# Updates the li_at session cookie in the PhantomBuster agent
$agentId = "7369249021927315"
$pbKey = "yp34BeprMWa0AgW9tCwWplsZii54MyPzQ4RFbtRSxiI"
$newCookie = "AQEFAQ8BAAAAABpH6lgAAAGaWKTlZwAAAZ2VwihvVgAAsnVybjpsaTplbnRlcnByaXNlQXV0aFRva2VuOmVKeGpaQUFDN2lNWlNXQ2FXL0VVaU9hZmV1NG5JNGdScitMNkVNeFFPZk95azRFUkFLK3lDUlU9XnVybjpsaTplbnRlcnByaXNlUHJvZmlsZToodXJuOmxpOmVudGVycHJpc2VBY2NvdW50OjE5NzQyMTE1NCwxODUyNzg5MjIpXnVybjpsaTptZW1iZXI6Mjk1MDQ4MjgZEn_5t4eqskMiHaaqtNhk9ensppoh26xkq-pvUC9fhjVMnMpjEKsDqTTcU6dupVFyyOr9bx4wzb1m1SWjz9lvX8m06316tM_BlxX5Rqec4lI-u3gsQve3dKYVIQDeAY8TwgDuxcnDKwAawILYb3QkC8VUXXFBmjLn-7j_wrRZNoL2Ej-6wPjpsv_GbeaQaSZZN60K"

Write-Host "Fetching current agent config..." -ForegroundColor Yellow
$agent = Invoke-RestMethod `
    -Uri "https://api.phantombuster.com/api/v2/agents/fetch?id=$agentId" `
    -Headers @{ "X-Phantombuster-Key" = $pbKey }

Write-Host "Current argument: $($agent.argument)" -ForegroundColor DarkGray

# Parse existing argument JSON and update the cookie
$arg = $null
try {
    $arg = $agent.argument | ConvertFrom-Json
} catch {
    $arg = [PSCustomObject]@{}
}

$arg | Add-Member -Force -NotePropertyName "sessionCookie" -NotePropertyValue $newCookie
$newArg = $arg | ConvertTo-Json -Compress

Write-Host "Saving updated cookie..." -ForegroundColor Yellow
$savePayload = @{
    id = $agentId
    argument = $newArg
} | ConvertTo-Json

Invoke-RestMethod `
    -Uri "https://api.phantombuster.com/api/v2/agents/save" `
    -Method POST `
    -Headers @{ "X-Phantombuster-Key" = $pbKey; "Content-Type" = "application/json" } `
    -Body $savePayload | Out-Null

Write-Host "Done! li_at cookie updated in PhantomBuster." -ForegroundColor Green
