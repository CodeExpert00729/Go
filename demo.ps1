Write-Host "=== Russ Bassett Orders API Demo ===" -ForegroundColor Cyan
Write-Host "`n=== 1. Health Check ===" -ForegroundColor Green
Invoke-RestMethod -Uri "http://localhost:3000/health" -Method Get

Write-Host "`n=== 2. Create Order ===" -ForegroundColor Green
$body = '{"client_name":"Tesla","project_type":"Control Room","status":"Pending","delivery_date":"2026-06-10T00:00:00Z"}'
Invoke-RestMethod -Uri "http://localhost:3000/orders" -Method Post -Headers @{"Content-Type"="application/json";"X-API-Key"="secret123"} -Body $body

Write-Host "`n=== 3. Get All Orders ===" -ForegroundColor Green
Invoke-RestMethod -Uri "http://localhost:3000/orders" -Method Get -Headers @{"X-API-Key"="secret123"}

Write-Host "`n=== 4. Update Order ===" -ForegroundColor Green
$body = '{"client_name":"Tesla Motors","project_type":"Control Room v2","status":"In Progress","delivery_date":"2026-06-15T00:00:00Z"}'
Invoke-RestMethod -Uri "http://localhost:3000/orders/1" -Method Put -Headers @{"Content-Type"="application/json";"X-API-Key"="secret123"} -Body $body

Write-Host "`n=== 5. Error Test (Missing API Key) ===" -ForegroundColor Yellow
try { 
    Invoke-RestMethod -Uri "http://localhost:3000/orders" -Method Get -ErrorAction Stop 
} catch { 
    Write-Host "✓ Error caught: Missing API key" -ForegroundColor Red
}

Write-Host "`n=== 6. Delete Order ===" -ForegroundColor Green
Invoke-RestMethod -Uri "http://localhost:3000/orders/1" -Method Delete -Headers @{"X-API-Key"="secret123"}

Write-Host "`n=== 7. Run Unit Tests ===" -ForegroundColor Cyan
go test ./tests/... -v

Write-Host "`n=== Demo Complete ===" -ForegroundColor Cyan