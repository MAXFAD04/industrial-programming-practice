$bytes = New-Object byte[] 48
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
$rng.Dispose()
$env:JWT_SECRET = [Convert]::ToBase64String($bytes)
$env:ACCESS_TTL = '15m'
$env:REFRESH_TTL = '168h'
$env:APP_ADDR = '127.0.0.1:8080'
Remove-Item Env:JWT_TTL, Env:APP_PORT -ErrorAction SilentlyContinue
Write-Host 'Session variables set: JWT_SECRET (hidden), ACCESS_TTL=15m, REFRESH_TTL=168h, APP_ADDR=127.0.0.1:8080'
