param([string]$BaseUrl = 'http://127.0.0.1:8080')
$ErrorActionPreference = 'Stop'
function Invoke-Api([string]$Method, [string]$Path, [string]$Token, [string]$Json) {
    $curlArgs = @('-s', '-w', "`nHTTP %{http_code}", '-X', $Method, "$BaseUrl$Path")
    if ($Token) { $curlArgs += @('-H', "Authorization: Bearer $Token") }
    $tmp = $null
    if ($Json) {
        $tmp = Join-Path $env:TEMP ("pz10-" + [guid]::NewGuid().ToString('N') + '.json')
        [System.IO.File]::WriteAllText($tmp, $Json, [System.Text.UTF8Encoding]::new($false))
        $curlArgs += @('-H', 'Content-Type: application/json', '--data-binary', "@$tmp")
    }
    try { $text = (& curl.exe @curlArgs) -join "`n" } finally { if ($tmp -and (Test-Path $tmp)) { Remove-Item $tmp -Force } }
    $idx = $text.LastIndexOf("`nHTTP ")
    [pscustomobject]@{ Status = [int]$text.Substring($idx + 6); Body = $text.Substring(0, $idx) }
}
function Show($Title, $Response) { Write-Host "$Title -> $($Response.Status)"; Write-Host $Response.Body }
$adminLogin = Invoke-Api POST '/api/v1/login' '' '{"email":"admin@example.com","password":"secret123"}'
Show 'login admin' $adminLogin
$admin = $adminLogin.Body | ConvertFrom-Json
Show 'me admin' (Invoke-Api GET '/api/v1/me' $admin.access_token '')
Show 'stats admin' (Invoke-Api GET '/api/v1/admin/stats' $admin.access_token '')
$userLogin = Invoke-Api POST '/api/v1/login' '' '{"email":"user@example.com","password":"secret123"}'
$user = $userLogin.Body | ConvertFrom-Json
Show 'stats user (expected 403)' (Invoke-Api GET '/api/v1/admin/stats' $user.access_token '')
Show 'own profile user' (Invoke-Api GET '/api/v1/users/2' $user.access_token '')
Show 'foreign profile user (expected 403)' (Invoke-Api GET '/api/v1/users/1' $user.access_token '')
$body = @{ refresh_token = $user.refresh_token } | ConvertTo-Json -Compress
$refreshed = Invoke-Api POST '/api/v1/refresh' '' $body
Show 'refresh' $refreshed
Show 'old refresh reuse (expected 401)' (Invoke-Api POST '/api/v1/refresh' '' $body)
Write-Host 'Reuse revokes the whole token family; log in again before further manual tests.'
