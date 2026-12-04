$ErrorActionPreference="Stop"
$path=Join-Path (Split-Path $PSScriptRoot -Parent) '.env'
if(Test-Path $path){throw ".env already exists; do not overwrite credentials for an existing volume."}
$password=[guid]::NewGuid().ToString('N')+[guid]::NewGuid().ToString('N')
$text="MONGO_ROOT_USER=root`nMONGO_ROOT_PASSWORD=$password`nMONGO_URI=mongodb://root:${password}@127.0.0.1:27017/?authSource=admin`nMONGO_DB=pz8`nHTTP_ADDR=127.0.0.1:8080`n"
[System.IO.File]::WriteAllText($path,$text,[System.Text.UTF8Encoding]::new($false))
Write-Host '.env created with a random local password. Do not commit or screenshot its contents.'
