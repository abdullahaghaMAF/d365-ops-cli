# Preflight checks for legal entity setup demo
Write-Host "=== D365 CLI Demo Preflight ===" -ForegroundColor Cyan
Write-Host ""

# Check 1: CLI available
Write-Host "Checking CLI..." -NoNewline
try {
    $version = d365 version -o json | ConvertFrom-Json
    if ($version.success) {
        Write-Host " OK (v$($version.data.version))" -ForegroundColor Green
    } else {
        Write-Host " FAIL" -ForegroundColor Red
        Write-Host "  d365 CLI returned an error" -ForegroundColor Yellow
        exit 1
    }
} catch {
    Write-Host " FAIL" -ForegroundColor Red
    Write-Host "  d365 CLI not found in PATH" -ForegroundColor Yellow
    exit 1
}

# Check 2: Connection status
Write-Host "Checking connection..." -NoNewline
$status = d365 status -o json | ConvertFrom-Json
if ($status.success) {
    $env = $status.data.environment
    $state = $status.data.status
    if ($state -eq "connected") {
        Write-Host " OK ($env)" -ForegroundColor Green
    } else {
        Write-Host " WARN (status: $state)" -ForegroundColor Yellow
        Write-Host "  Token may be expired. Run: d365 connect <url> ..." -ForegroundColor Yellow
    }
} else {
    Write-Host " FAIL" -ForegroundColor Red
    Write-Host "  Not connected. Run: d365 connect <url> --tenant-id <tid> --client-id <cid> --client-secret <secret>" -ForegroundColor Yellow
    exit 1
}

# Check 3: Doctor
Write-Host "Running diagnostics..." -NoNewline
$doctor = d365 doctor -o json | ConvertFrom-Json
if ($doctor.success) {
    $fails = ($doctor.data | Where-Object { $_.status -eq "FAIL" }).Count
    if ($fails -eq 0) {
        Write-Host " OK" -ForegroundColor Green
    } else {
        Write-Host " WARN ($fails issues)" -ForegroundColor Yellow
        $doctor.data | Where-Object { $_.status -eq "FAIL" } | ForEach-Object {
            Write-Host "  $($_.check): $($_.detail)" -ForegroundColor Yellow
        }
    }
} else {
    Write-Host " WARN" -ForegroundColor Yellow
}

# Check 4: Target entity doesn't exist
Write-Host "Checking CONT entity..." -NoNewline
$existing = d365 data find LegalEntities --query "`$filter=LegalEntityId eq 'CONT'&`$top=1&`$select=LegalEntityId" -o json | ConvertFrom-Json
if ($existing.success -and $existing.count -gt 0) {
    Write-Host " EXISTS" -ForegroundColor Yellow
    Write-Host "  Legal entity CONT already exists. Run cleanup.ps1 first." -ForegroundColor Yellow
} else {
    Write-Host " OK (does not exist)" -ForegroundColor Green
}

Write-Host ""
Write-Host "=== Preflight Complete ===" -ForegroundColor Cyan