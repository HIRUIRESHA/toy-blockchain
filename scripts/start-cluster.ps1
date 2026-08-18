$ProjectRoot = Split-Path -Parent $PSScriptRoot

Write-Host "Starting Toy Blockchain 3-node cluster..."
Write-Host ""

$node9000 = @"
Set-Location '$ProjectRoot'
go run . -addr 127.0.0.1:9000 -peers http://127.0.0.1:9001 -chain chain9000.json -keys keys9000.json
"@

$node9001 = @"
Set-Location '$ProjectRoot'
go run . -addr 127.0.0.1:9001 -peers http://127.0.0.1:9000,http://127.0.0.1:9002 -chain chain9001.json -keys keys9001.json
"@

$node9002 = @"
Set-Location '$ProjectRoot'
go run . -addr 127.0.0.1:9002 -peers http://127.0.0.1:9001 -chain chain9002.json -keys keys9002.json
"@

Start-Process powershell -ArgumentList "-NoExit", "-Command", $node9000
Start-Sleep -Milliseconds 700

Start-Process powershell -ArgumentList "-NoExit", "-Command", $node9001
Start-Sleep -Milliseconds 700

Start-Process powershell -ArgumentList "-NoExit", "-Command", $node9002

Write-Host ""
Write-Host "Cluster launch commands sent."
Write-Host "Node 9000: http://127.0.0.1:9000"
Write-Host "Node 9001: http://127.0.0.1:9001"
Write-Host "Node 9002: http://127.0.0.1:9002"