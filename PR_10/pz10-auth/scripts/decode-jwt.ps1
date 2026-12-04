param([Parameter(Mandatory=$true)][string]$Token)
function ConvertFrom-Base64Url([string]$Part) {
    $s = $Part.Replace('-', '+').Replace('_', '/')
    switch ($s.Length % 4) { 2 { $s += '==' } 3 { $s += '=' } 1 { throw 'Invalid base64url segment' } }
    [System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($s))
}
$parts = $Token.Split('.')
if ($parts.Count -ne 3) { throw 'JWT must have three dot-separated parts' }
Write-Host 'HEADER'; ConvertFrom-Base64Url $parts[0] | ConvertFrom-Json | ConvertTo-Json -Depth 5
Write-Host 'PAYLOAD'; ConvertFrom-Base64Url $parts[1] | ConvertFrom-Json | ConvertTo-Json -Depth 5
Write-Host 'Decoded without verification; JWT is signed, not encrypted.'
