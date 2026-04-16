# Northstarz LeadGen - Start Script
# Usage: cd C:\Users\anany\northstarz-leadgen && .\start.ps1

$PB_KEY      = "yp34BeprMWa0AgW9tCwWplsZii54MyPzQ4RFbtRSxiI"
$PB_AGENT_ID = "7369249021927315"
$LI_AT       = "AQEFAQ8BAAAAABpH6lgAAAGaWKTlZwAAAZ2VwihvVgAAsnVybjpsaTplbnRlcnByaXNlQXV0aFRva2VuOmVKeGpaQUFDN2lNWlNXQ2FXL0VVaU9hZmV1NG5JNGdScitMNkVNeFFPZk95azRFUkFLK3lDUlU9XnVybjpsaTplbnRlcnByaXNlUHJvZmlsZToodXJuOmxpOmVudGVycHJpc2VBY2NvdW50OjE5NzQyMTE1NCwxODUyNzg5MjIpXnVybjpsaTptZW1iZXI6Mjk1MDQ4MjgZEn_5t4eqskMiHaaqtNhk9ensppoh26xkq-pvUC9fhjVMnMpjEKsDqTTcU6dupVFyyOr9bx4wzb1m1SWjz9lvX8m06316tM_BlxX5Rqec4lI-u3gsQve3dKYVIQDeAY8TwgDuxcnDKwAawILYb3QkC8VUXXFBmjLn-7j_wrRZNoL2Ej-6wPjpsv_GbeaQaSZZN60K"

# 1. Kill anything on port 8080
Write-Host "Stopping any process on port 8080..." -ForegroundColor Yellow
$proc = Get-NetTCPConnection -LocalPort 8080 -ErrorAction SilentlyContinue | Select-Object -ExpandProperty OwningProcess
if ($proc) {
    Stop-Process -Id $proc -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 1
    Write-Host "Killed PID $proc" -ForegroundColor Green
} else {
    Write-Host "Port 8080 is free" -ForegroundColor Green
}

# 2. Update PhantomBuster: refresh li_at cookie + clear direct webhook
Write-Host "`nConfiguring PhantomBuster agent..." -ForegroundColor Yellow
$pbOk = $false
try {
    $agent = Invoke-RestMethod `
        -Uri "https://api.phantombuster.com/api/v2/agents/fetch?id=$PB_AGENT_ID" `
        -Headers @{ "X-Phantombuster-Key" = $PB_KEY }

    $arg = @{}
    if ($agent.argument) {
        try {
            $parsed = $agent.argument | ConvertFrom-Json
            $parsed.PSObject.Properties | ForEach-Object { $arg[$_.Name] = $_.Value }
        } catch {}
    }
    $arg["sessionCookie"] = $LI_AT
    $argJson = $arg | ConvertTo-Json -Compress

    $saveBody = "{`"id`":`"$PB_AGENT_ID`",`"argument`":" + $argJson + ",`"notifications`":{`"webhook`":`"`"}}"

    Invoke-RestMethod `
        -Uri "https://api.phantombuster.com/api/v2/agents/save" `
        -Method POST `
        -Headers @{ "X-Phantombuster-Key" = $PB_KEY; "Content-Type" = "application/json" } `
        -Body $saveBody | Out-Null

    Write-Host "PhantomBuster: li_at updated + webhook cleared" -ForegroundColor Green
    $pbOk = $true
} catch {
    Write-Host "PhantomBuster config failed (update cookie manually in PB dashboard)" -ForegroundColor Yellow
    Write-Host $_.Exception.Message -ForegroundColor DarkGray
}

# 3. Start Cloudflare tunnel
Write-Host "`nStarting Cloudflare tunnel..." -ForegroundColor Yellow
$cfLog = "$env:TEMP\cf_tunnel.txt"
Remove-Item $cfLog -ErrorAction SilentlyContinue
Start-Process -FilePath "cloudflared" -ArgumentList "tunnel --url http://127.0.0.1:8080" -RedirectStandardError $cfLog -NoNewWindow
Start-Sleep -Seconds 7

$cfUrl = Select-String -Path $cfLog -Pattern "https://[a-z0-9-]+\.trycloudflare\.com" |
         ForEach-Object { $_.Matches[0].Value } | Select-Object -First 1

if ($cfUrl) {
    Write-Host "Tunnel: $cfUrl" -ForegroundColor Cyan

    $envPath = "$PSScriptRoot\backend\.env"
    $envContent = Get-Content $envPath -Raw
    if ($envContent -match 'CLOUDFLARE_TUNNEL_URL=.*') {
        $envContent = $envContent -replace 'CLOUDFLARE_TUNNEL_URL=.*', "CLOUDFLARE_TUNNEL_URL=$cfUrl"
    } else {
        $envContent += "`nCLOUDFLARE_TUNNEL_URL=$cfUrl"
    }
    Set-Content $envPath $envContent
    Write-Host "Tunnel URL saved to .env" -ForegroundColor Green
    Write-Host ""
    Write-Host "=============================================" -ForegroundColor Magenta
    Write-Host " CLAY CALLBACK URL (paste into Clay table):" -ForegroundColor Magenta
    Write-Host " $cfUrl/webhooks/clay" -ForegroundColor White
    Write-Host "=============================================" -ForegroundColor Magenta
    Write-Host ""

    # Register Calendly webhook if token set
    $calendlyToken = ""
    $cmatch = Select-String -Path $envPath -Pattern 'CALENDLY_TOKEN=(.+)'
    if ($cmatch) { $calendlyToken = $cmatch.Matches[0].Groups[1].Value.Trim() }

    if ($calendlyToken -ne '') {
        Write-Host "Registering Calendly webhook..." -ForegroundColor Yellow
        $env:CALENDLY_TOKEN    = $calendlyToken
        $env:CALENDLY_USER_URI = "https://api.calendly.com/users/8faf5711-3d0e-492f-a0f6-02da8b3c8ba3"
        $env:TUNNEL_URL        = $cfUrl
        Push-Location "$PSScriptRoot\backend"
        $result = go run cmd/calendly_register/main.go 2>&1
        Pop-Location
        if ($result -match "registered") {
            Write-Host "Calendly webhook registered" -ForegroundColor Green
        } else {
            Write-Host $result -ForegroundColor DarkGray
        }
    } else {
        Write-Host "CALENDLY_TOKEN not set - skipping Calendly" -ForegroundColor DarkGray
    }
} else {
    Write-Host "Could not get tunnel URL - check $cfLog" -ForegroundColor Red
}

# 4. Start backend
Write-Host "`nStarting backend on :8080 ..." -ForegroundColor Yellow
Set-Location "$PSScriptRoot\backend"
go run cmd/api/main.go
