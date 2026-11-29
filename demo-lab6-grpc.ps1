# Демонстрация gRPC-транспорта order-service для скриншота ЛР №6 (Рисунок 3).
# Запуск: demo-lab6-grpc.cmd
# Требуется запущенный сервис (go run main.go) и grpcurl в C:\Users\<вы>\go\bin.

$ErrorActionPreference = 'Stop'
chcp 65001 | Out-Null
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)

$addr = 'localhost:9090'
$health = & curl.exe -s --max-time 3 'http://localhost:8080/health'
if ($health -ne 'ok') {
    Write-Host 'Сервис не запущен. Сначала в другом окне: go run main.go' -ForegroundColor Yellow
    exit 1
}

$grpcurl = Join-Path $env:USERPROFILE 'go\bin\grpcurl.exe'
if (-not (Test-Path $grpcurl)) {
    $found = Get-Command grpcurl -ErrorAction SilentlyContinue
    if (-not $found) { Write-Host 'Не найден grpcurl.exe в %USERPROFILE%\go\bin' -ForegroundColor Red; exit 1 }
    $grpcurl = $found.Source
}

$tmp = Join-Path $env:TEMP 'lab6-grpc'
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$utf8 = New-Object System.Text.UTF8Encoding($false)

function Show-Cmd([string]$text) { Write-Host ('  ' + $text) -ForegroundColor DarkGray }

# Тело запроса передаём через временный .cmd с "type file | grpcurl -d @":
# PowerShell 5.1 при обычном пайпе дописывает в stdin BOM и grpcurl ругается на JSON.
function Invoke-Grpc([string]$method, [string]$json, [string]$shown) {
    $inFile = Join-Path $tmp 'req.json'
    $batFile = Join-Path $tmp 'run.cmd'
    [IO.File]::WriteAllText($inFile, $json, $utf8)
    $batch = '@echo off' + "`r`n" + 'type "' + $inFile + '" | "' + $grpcurl + '" -plaintext -d @ ' + $addr + ' ' + $method
    [IO.File]::WriteAllText($batFile, $batch, $utf8)
    Show-Cmd $shown
    $out = & cmd.exe /c $batFile
    $out | ForEach-Object { Write-Host $_ }
    Write-Host ''
    return ($out -join "`n")
}

# 1. Список сервисов — работает благодаря reflection.Register в main.go
Show-Cmd "grpcurl -plaintext $addr list"
& $grpcurl -plaintext $addr list
Write-Host ''

# 2. Create
$createJson = '{"order":{"customer_id":"cust-1","restaurant_id":"rest-42"}}'
$createOut = Invoke-Grpc 'orderv1.OrderService/Create' $createJson `
    "grpcurl -plaintext -d @ $addr orderv1.OrderService/Create"
$id = (($createOut) | ConvertFrom-Json).id
if (-not $id) { Write-Host 'Не удалось получить id заказа.' -ForegroundColor Red; exit 1 }

# 3. GetByID
$getJson = '{"id":"' + $id + '"}'
Invoke-Grpc 'orderv1.OrderService/GetByID' $getJson `
    "grpcurl -plaintext -d @ $addr orderv1.OrderService/GetByID" | Out-Null

# 4. ChangeStatus
$chgJson = '{"id":"' + $id + '","status":"Completed"}'
Invoke-Grpc 'orderv1.OrderService/ChangeStatus' $chgJson `
    "grpcurl -plaintext -d @ $addr orderv1.OrderService/ChangeStatus" | Out-Null

Write-Host 'Готово: снимите это окно рядом с окном сервера (Win+Shift+S).' -ForegroundColor Green
