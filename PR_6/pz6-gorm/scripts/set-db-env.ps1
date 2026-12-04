param([string]$DbHost="localhost", [int]$DbPort=5432, [string]$DbUser="postgres", [string]$DbName="pz6_gorm")
$secure=Read-Host "PostgreSQL password" -AsSecureString
$plain=[System.Net.NetworkCredential]::new("",$secure).Password
$u=[uri]::EscapeDataString($DbUser)
$p=[uri]::EscapeDataString($plain)
$n=[uri]::EscapeDataString($DbName)
$env:DB_DSN="postgres://${u}:${p}@${DbHost}:${DbPort}/${n}?sslmode=disable"
$plain=$null
Write-Host "DB_DSN set for this PowerShell session; value not displayed."
