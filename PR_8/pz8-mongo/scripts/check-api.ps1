param([string]$BaseUrl='http://127.0.0.1:8080')
$ErrorActionPreference='Stop'
function Send-Json($Method,$Path,$Object){
    $bytes=[System.Text.Encoding]::UTF8.GetBytes(($Object | ConvertTo-Json -Depth 5))
    $r=Invoke-WebRequest -UseBasicParsing -Method $Method -Uri "$BaseUrl$Path" -ContentType 'application/json; charset=utf-8' -Body $bytes
    Write-Host "$Method $Path -> $($r.StatusCode)"
    Write-Host $r.Content
    return ($r.Content | ConvertFrom-Json)
}
$title='First note '+[guid]::NewGuid().ToString('N')
$n=Send-Json 'POST' '/api/v1/notes' @{title=$title;content='Hello Mongo'}
$id=$n.id
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/api/v1/notes/$id").Content
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/api/v1/notes?limit=5&skip=0&q=First").Content
$null=Send-Json 'PATCH' "/api/v1/notes/$id" @{content='Updated content'}
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/api/v1/notes/stats").Content
$r=Invoke-WebRequest -UseBasicParsing -Method DELETE -Uri "$BaseUrl/api/v1/notes/$id"
Write-Host "DELETE -> $($r.StatusCode), body length=$($r.Content.Length)"
Write-Host "Deleted test note id=$id; use curl.exe to confirm subsequent GET returns 404."
