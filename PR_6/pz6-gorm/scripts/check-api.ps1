param([string]$BaseUrl="http://localhost:8080")
$ErrorActionPreference="Stop"
function Send-Json($Path,$Object) {
    $bytes=[System.Text.Encoding]::UTF8.GetBytes(($Object | ConvertTo-Json -Depth 6))
    $r=Invoke-WebRequest -UseBasicParsing -Method POST -Uri "$BaseUrl$Path" -ContentType 'application/json; charset=utf-8' -Body $bytes
    Write-Host "POST $Path -> $($r.StatusCode)"
    Write-Host $r.Content
    return ($r.Content | ConvertFrom-Json)
}
Write-Host (Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/health").Content
$email="alice-$([guid]::NewGuid().ToString('N'))@example.com"
$u=Send-Json '/users' @{name='Alice';email=$email}
$n1=Send-Json '/notes' @{title='Note one';content='First relation check';userId=$u.id;tags=@('go','gorm')}
$n2=Send-Json '/notes' @{title='Note two';content='Shared tag check';userId=$u.id;tags=@('go','api')}
$r=Invoke-WebRequest -UseBasicParsing -Uri "$BaseUrl/notes/$($n1.id)"
Write-Host "GET /notes/$($n1.id) -> $($r.StatusCode)"
Write-Host $r.Content
Write-Host "Created user=$($u.id), note1=$($n1.id), note2=$($n2.id). Data intentionally kept for psql inspection."
