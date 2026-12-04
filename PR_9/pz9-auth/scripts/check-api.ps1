param([string]$BaseUrl='http://127.0.0.1:8080')
$ErrorActionPreference='Stop'
$email='user-'+[guid]::NewGuid().ToString('N')+'@example.com'
# Public demonstration password only; never use real credentials in scripts.
$password='Secret123!'
function Send-Auth($Path,$Email,$Password){
    $bytes=[System.Text.Encoding]::UTF8.GetBytes((@{email=$Email;password=$Password}|ConvertTo-Json))
    try{
        $r=Invoke-WebRequest -UseBasicParsing -Method POST -Uri "$BaseUrl$Path" -ContentType 'application/json' -Body $bytes
        Write-Host "$Path -> $($r.StatusCode)";Write-Host $r.Content
    }catch{
        if($_.Exception.Response){Write-Host "$Path -> $([int]$_.Exception.Response.StatusCode)";Write-Host $_.ErrorDetails.Message}
        else{throw}
    }
}
Write-Host "Demo email=$email"
Send-Auth '/auth/register' $email $password
Send-Auth '/auth/register' $email 'AnotherPass'
Send-Auth '/auth/login' $email $password
Send-Auth '/auth/login' $email 'wrong'
Send-Auth '/auth/login' ('missing-'+$email) 'wrong'
