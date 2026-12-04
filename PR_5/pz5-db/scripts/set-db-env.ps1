param(
    [string]$DbHost = "localhost",
    [int]$DbPort = 5432,
    [string]$DbUser = "postgres",
    [string]$DbName = "todo"
)
$secure = Read-Host "PostgreSQL password (not displayed)" -AsSecureString
$plain = [System.Net.NetworkCredential]::new("", $secure).Password
$u = [uri]::EscapeDataString($DbUser)
$p = [uri]::EscapeDataString($plain)
$n = [uri]::EscapeDataString($DbName)
$env:DATABASE_URL = "postgres://${u}:${p}@${DbHost}:${DbPort}/${n}?sslmode=disable"
$plain = $null
Write-Host "DATABASE_URL set for this PowerShell session (value not displayed)."
