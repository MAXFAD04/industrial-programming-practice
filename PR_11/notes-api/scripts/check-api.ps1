param([string]$BaseUrl='http://127.0.0.1:8080')
$ErrorActionPreference='Stop'
function Send-Json($Method,$Path,$Object){
    $bytes=[System.Text.Encoding]::UTF8.GetBytes(($Object | ConvertTo-Json -Depth 5))
    $r=Invoke-WebRequest -UseBasicParsing -Method $Method -Uri "$BaseUrl$Path" -ContentType 'application/json; charset=utf-8' -Body $bytes
    Write-Host "$Method $Path -> $($r.StatusCode)";Write-Host $r.Content
    return ($r.Content | ConvertFrom-Json)
}
$n=Send-Json 'POST' '/api/v1/notes' @{title='Demo note';content='Demo content'}
$id=$n.id
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/api/v1/notes").Content
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/api/v1/notes/$id").Content
$null=Send-Json 'PATCH' "/api/v1/notes/$id" @{content='Updated demo'}
$r=Invoke-WebRequest -UseBasicParsing -Method DELETE -Uri "$BaseUrl/api/v1/notes/$id"
Write-Host "DELETE -> $($r.StatusCode), body length=$($r.Content.Length)"
Write-Host "GET after DELETE (expected 404):"
& curl.exe -i "$BaseUrl/api/v1/notes/$id"
