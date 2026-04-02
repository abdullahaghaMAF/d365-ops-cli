# Cleanup script for legal entity setup demo
Write-Host "=== D365 CLI Demo Cleanup ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "WARNING: This will delete the CONT legal entity and associated data." -ForegroundColor Yellow
$confirm = Read-Host "Continue? (y/N)"
if ($confirm -ne "y" -and $confirm -ne "Y") {
    Write-Host "Cancelled." -ForegroundColor Gray
    exit 0
}

Write-Host ""

# Delete main accounts
$accounts = @("110110", "110120", "130100", "140100", "150100", "170100", "200100", "210100", "220100", "310100", "320100", "401100", "401200", "601100", "602100", "603100", "604100", "605100")
foreach ($acct in $accounts) {
    Write-Host "Deleting MainAccount $acct..." -NoNewline
    $result = d365 data delete MainAccounts --key "'$acct'" --force -o json 2>$null | ConvertFrom-Json
    if ($result.success) {
        Write-Host " OK" -ForegroundColor Green
    } else {
        Write-Host " SKIP (not found or error)" -ForegroundColor Gray
    }
}

# Delete legal entity
Write-Host "Deleting LegalEntity CONT..." -NoNewline
$result = d365 data delete LegalEntities --key "'CONT'" --force -o json 2>$null | ConvertFrom-Json
if ($result.success) {
    Write-Host " OK" -ForegroundColor Green
} else {
    Write-Host " SKIP (not found or error)" -ForegroundColor Gray
}

Write-Host ""
Write-Host "=== Cleanup Complete ===" -ForegroundColor Cyan