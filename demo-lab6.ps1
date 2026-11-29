# Демонстрация эндпоинтов order-service для скриншота ЛР №6.
# Запуск: demo-lab6.cmd   (или powershell -ExecutionPolicy Bypass -File demo-lab6.ps1)
# Требуется запущенный сервис: go run main.go (в другом окне).

$ErrorActionPreference = 'Stop'
$base = 'http://localhost:8080'

# Русские буквы в ответах (название товара) приходят в UTF-8 — переключаем консоль.
chcp 65001 | Out-Null
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
$env:PYTHONIOENCODING = 'utf-8'

# 1. Проверяем, что сервис поднят
$health = & curl.exe -s --max-time 3 "$base/health"
if ($health -ne 'ok') {
    Write-Host "Сервис на $base не отвечает. Сначала запустите в другом окне:" -ForegroundColor Yellow
    Write-Host "  cd %USERPROFILE%\Desktop\Лабы\order-service" -ForegroundColor Yellow
    Write-Host "  go run main.go" -ForegroundColor Yellow
    exit 1
}

# 2. Тела запросов пишем в файлы: cmd не умеет передавать JSON в кавычках.
#    Кодировка UTF-8 без BOM, иначе Go ругается на первый байт.
$tmp = Join-Path $env:TEMP 'lab6-demo'
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$utf8 = New-Object System.Text.UTF8Encoding($false)

$createFile = Join-Path $tmp 'create.json'
$statusFile = Join-Path $tmp 'status.json'
[IO.File]::WriteAllText($createFile,
    '{"customer_id":"cust-1","restaurant_id":"rest-42","order_items":[{"product_code":"P001","name":"Пицца","unit_price":550.0,"quantity":1}]}',
    $utf8)
[IO.File]::WriteAllText($statusFile, '{"status":"Completed"}', $utf8)

function Show-Cmd([string]$text) { Write-Host ('  ' + $text) -ForegroundColor DarkGray }

# 3. POST /orders — создание заказа
Show-Cmd "curl -X POST $base/orders -H `"Content-Type: application/json`" --data-binary @create.json"
$postText = & curl.exe -s -X POST "$base/orders" -H 'Content-Type: application/json' --data-binary "@$createFile"
Write-Host $postText
Write-Host ''
$id = ($postText | ConvertFrom-Json).id
if (-not $id) {
    Write-Host 'Не удалось получить id заказа.' -ForegroundColor Red
    exit 1
}

# 4. GET /orders/{id} — новый заказ в статусе Pending
Show-Cmd "curl $base/orders/$id"
Write-Host (& curl.exe -s "$base/orders/$id")
Write-Host ''

# 5. PATCH /orders/{id}/status — смена статуса на Completed
Show-Cmd "curl -X PATCH -H `"Content-Type: application/json`" --data-binary @status.json $base/orders/$id/status"
Write-Host (& curl.exe -s -X PATCH "$base/orders/$id/status" -H 'Content-Type: application/json' --data-binary "@$statusFile")
Write-Host ''

# 6. GET /orders/{id} — статус изменился на Completed
Show-Cmd "curl $base/orders/$id"
Write-Host (& curl.exe -s "$base/orders/$id")
Write-Host ''
Write-Host 'Готово: снимите это окно (Win+Shift+S), серое выше - выполненные команды.' -ForegroundColor Green
