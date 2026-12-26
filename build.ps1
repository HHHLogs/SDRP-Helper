$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
function Invoke-CheckedGo {
    & go @args
    if ($LASTEXITCODE -ne 0) { throw "go failed with exit code $LASTEXITCODE" }
}
New-Item -ItemType Directory -Force dist | Out-Null
Invoke-CheckedGo mod download
Invoke-CheckedGo mod verify
Invoke-CheckedGo run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico icon.ico -o icon_windows_amd64.syso
$env:EXPORT_PAGE = "$PSScriptRoot\dist\Simulator.html"
Invoke-CheckedGo test -count=1 -v .
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
Invoke-CheckedGo vet ./...
Invoke-CheckedGo build -trimpath -buildvcs=false '-ldflags=-s -w -H=windowsgui' -o dist/SanDiegoHelper.exe .
& makensis /V2 installer.nsi
if ($LASTEXITCODE -ne 0) { throw "NSIS failed" }
