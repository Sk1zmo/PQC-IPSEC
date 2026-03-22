$ErrorActionPreference = 'Stop'
Write-Host 'Running migrations...'
go run ./cmd/migrate
Write-Host 'Seeding simulation data...'
go run ./cmd/seed
