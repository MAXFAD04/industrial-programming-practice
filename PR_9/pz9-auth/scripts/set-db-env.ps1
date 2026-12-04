param([string]$DbHost="localhost",[int]$DbPort=5432,[string]$DbUser="postgres",[string]$DbName="pz9")
$secure=Read-Host "PostgreSQL password" -AsSecureString
$plain=[System.Net.NetworkCredential]::new("",$secure).Password
$u=[uri]::EscapeDataString($DbUser);$p=[uri]::EscapeDataString($plain);$n=[uri]::EscapeDataString($DbName)
$env:DB_DSN="postgres://${u}:${p}@${DbHost}:${DbPort}/${n}?sslmode=disable"
$plain=$null
$env:BCRYPT_COST="12";$env:APP_ADDR="127.0.0.1:8080"
Write-Host 'DB_DSN set for current session; cost=12; address=127.0.0.1:8080. DSN not displayed.'
