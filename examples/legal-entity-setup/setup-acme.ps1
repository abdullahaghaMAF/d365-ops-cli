#!/usr/bin/env pwsh
# Legal Entity Setup Script for ACME Corp
# This script follows the workflow in copilot-prompt.md
#
# PowerShell quoting notes:
# - For --query: Use single-quoted strings ('...') to prevent $ expansion.
#   Inside single-quoted strings, use '' for literal single quotes.
# - For --body: PowerShell 5.x strips double quotes from native exe args.
#   Use backslash-escaped quotes inside double-quoted strings: \"key\":\"value\"
#   Combined with --% stop-parsing token for reliable JSON passing.

$ErrorActionPreference = "Continue"
$d365 = Join-Path $PSScriptRoot "..\..\d365.exe"

function Write-Step($step, $desc) {
    Write-Host "`n========================================" -ForegroundColor Cyan
    Write-Host "STEP $step : $desc" -ForegroundColor Cyan
    Write-Host "========================================" -ForegroundColor Cyan
}

function Parse-Result($rawOutput) {
    # Strip stderr warnings (lines not starting with {) and parse only JSON
    $lines = $rawOutput -split "`n"
    $jsonLines = @()
    $inJson = $false
    $braceDepth = 0
    foreach ($line in $lines) {
        $trimmed = $line.Trim()
        if (-not $inJson -and $trimmed -eq "{") { $inJson = $true }
        if ($inJson) {
            $jsonLines += $line
            $braceDepth += ($trimmed.ToCharArray() | Where-Object { $_ -eq '{' }).Count
            $braceDepth -= ($trimmed.ToCharArray() | Where-Object { $_ -eq '}' }).Count
            if ($braceDepth -le 0) { $inJson = $false }
        }
    }
    $jsonStr = $jsonLines -join "`n"
    if ([string]::IsNullOrWhiteSpace($jsonStr)) { return $null }
    try {
        return $jsonStr | ConvertFrom-Json
    } catch {
        Write-Host "Failed to parse JSON: $jsonStr" -ForegroundColor Red
        return $null
    }
}

function Invoke-D365 {
    param([string[]]$Arguments)
    $raw = & $d365 @Arguments 2>&1 | Out-String
    return $raw
}

function Invoke-D365Create {
    # Use temp file approach to avoid PowerShell quote mangling for --body
    param(
        [string]$Entity,
        [string]$JsonBody
    )
    $tempFile = [System.IO.Path]::GetTempFileName()
    $JsonBody | Set-Content -Path $tempFile -Encoding UTF8 -NoNewline
    $raw = & $d365 data create $Entity --body (Get-Content $tempFile -Raw) -o json 2>&1 | Out-String
    # If that fails due to quote stripping, try writing to file and using process start
    $result = Parse-Result $raw
    if ($null -eq $result -or $result.success -ne $true) {
        # Fallback: use Start-Process to bypass PowerShell argument mangling
        $argString = "data create $Entity --body `"$($JsonBody -replace '"', '\"')`" -o json"
        $psi = New-Object System.Diagnostics.ProcessStartInfo
        $psi.FileName = $d365
        $psi.Arguments = $argString
        $psi.UseShellExecute = $false
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $psi.CreateNoWindow = $true
        $proc = [System.Diagnostics.Process]::Start($psi)
        $stdout = $proc.StandardOutput.ReadToEnd()
        $stderr = $proc.StandardError.ReadToEnd()
        $proc.WaitForExit()
        $raw = $stdout + $stderr
    }
    Remove-Item -Path $tempFile -ErrorAction SilentlyContinue
    return $raw
}

# ============================================================
# STEP 1: Check connection
# ============================================================
Write-Step 1 "Check connection"
$statusRaw = Invoke-D365 -Arguments @("status", "-o", "json")
Write-Host $statusRaw
$status = Parse-Result $statusRaw
if ($status -and $status.success -eq $true) {
    Write-Host "Connection OK" -ForegroundColor Green
} else {
    Write-Host "Connection FAILED - please run 'd365 connect' first" -ForegroundColor Red
    exit 1
}

# ============================================================
# STEP 2: Check if legal entity ACME exists, create if not
# ============================================================
Write-Step 2 "Check if legal entity ACME exists"
$checkLERaw = Invoke-D365 -Arguments @("data", "find", "LegalEntities", "--query", '$filter=LegalEntityId eq ''ACME''&$top=1&$select=LegalEntityId,Name', "-o", "json")
Write-Host $checkLERaw
$checkLEResult = Parse-Result $checkLERaw

if ($checkLEResult -and $checkLEResult.success -eq $true -and $checkLEResult.count -gt 0) {
    Write-Host "Legal entity ACME already exists - skipping creation" -ForegroundColor Yellow
} else {
    Write-Host "Legal entity ACME not found - creating..." -ForegroundColor Green
    
    $createLERaw = Invoke-D365Create -Entity "LegalEntities" -JsonBody '{"LegalEntityId":"ACME","Name":"ACME Corp"}'
    Write-Host $createLERaw
    $createLEResult = Parse-Result $createLERaw
    
    if ($createLEResult -and $createLEResult.success -eq $true) {
        Write-Host "Legal entity ACME created successfully" -ForegroundColor Green
    } else {
        Write-Host "Failed to create legal entity ACME" -ForegroundColor Red
    }
    
    # Verify creation
    Write-Step "2b" "Verify legal entity creation"
    $verifyLERaw = Invoke-D365 -Arguments @("data", "find", "LegalEntities", "--query", '$filter=LegalEntityId eq ''ACME''&$top=1&$select=LegalEntityId,Name', "-o", "json")
    Write-Host $verifyLERaw
    $verifyLEResult = Parse-Result $verifyLERaw
    if ($verifyLEResult -and $verifyLEResult.success -eq $true -and $verifyLEResult.count -gt 0) {
        Write-Host "Verified: Legal entity ACME exists" -ForegroundColor Green
    } else {
        Write-Host "Verification FAILED: Legal entity ACME not found after creation" -ForegroundColor Red
    }
}

# ============================================================
# STEP 3: Switch to ACME company
# ============================================================
Write-Step 3 "Switch to ACME company"
$switchRaw = Invoke-D365 -Arguments @("company", "ACME")
Write-Host $switchRaw

# ============================================================
# STEP 4: Create chart of accounts ACME-COA
# ============================================================
Write-Step 4 "Create chart of accounts ACME-COA"
$checkCOARaw = Invoke-D365 -Arguments @("data", "find", "ChartOfAccounts", "--query", '$filter=ChartOfAccounts eq ''ACME-COA''&$top=1&$select=ChartOfAccounts', "-o", "json")
Write-Host $checkCOARaw
$checkCOAResult = Parse-Result $checkCOARaw

if ($checkCOAResult -and $checkCOAResult.success -eq $true -and $checkCOAResult.count -gt 0) {
    Write-Host "Chart of accounts ACME-COA already exists - skipping" -ForegroundColor Yellow
} else {
    Write-Host "Creating chart of accounts ACME-COA..." -ForegroundColor Green
    $createCOARaw = Invoke-D365Create -Entity "ChartOfAccounts" -JsonBody '{"ChartOfAccounts":"ACME-COA","Description":"ACME Corp Chart of Accounts"}'
    Write-Host $createCOARaw
    
    # Verify
    $verifyCOARaw = Invoke-D365 -Arguments @("data", "find", "ChartOfAccounts", "--query", '$filter=ChartOfAccounts eq ''ACME-COA''&$top=1&$select=ChartOfAccounts,Description', "-o", "json")
    Write-Host $verifyCOARaw
    $verifyCOAResult = Parse-Result $verifyCOARaw
    if ($verifyCOAResult -and $verifyCOAResult.success -eq $true -and $verifyCOAResult.count -gt 0) {
        Write-Host "Verified: Chart of accounts ACME-COA exists" -ForegroundColor Green
    } else {
        Write-Host "Verification FAILED: ACME-COA not found after creation" -ForegroundColor Red
    }
}

# ============================================================
# STEP 5: Configure the general ledger
# ============================================================
Write-Step 5 "Configure the general ledger"
$createLedgerRaw = Invoke-D365Create -Entity "Ledgers" -JsonBody '{"LegalEntityId":"ACME","ChartOfAccounts":"ACME-COA","AccountingCurrency":"USD","ReportingCurrency":"USD","FiscalCalendar":"Standard"}'
Write-Host $createLedgerRaw

# ============================================================
# STEP 6: Create main accounts (check-before-create for each)
# ============================================================
Write-Step 6 "Create main accounts"

$accounts = @(
    @{ Id = "110100"; Name = "Cash";                Type = "Asset" },
    @{ Id = "120100"; Name = "Accounts Receivable"; Type = "Asset" },
    @{ Id = "210100"; Name = "Accounts Payable";    Type = "Liability" },
    @{ Id = "310100"; Name = "Retained Earnings";   Type = "Equity" },
    @{ Id = "410100"; Name = "Revenue";             Type = "Revenue" },
    @{ Id = "510100"; Name = "Cost of Goods Sold";  Type = "Expense" },
    @{ Id = "610100"; Name = "Operating Expenses";  Type = "Expense" },
    @{ Id = "620100"; Name = "Payroll Expense";     Type = "Expense" }
)

$created = 0
$skipped = 0
$failed = 0

foreach ($acct in $accounts) {
    $id = $acct.Id
    $name = $acct.Name
    $type = $acct.Type
    
    Write-Host "`n--- Account $id ($name) ---" -ForegroundColor White
    
    # Check if exists
    $checkQuery = "`$filter=MainAccountId eq '$id' and ChartOfAccounts eq 'ACME-COA'&`$top=1&`$select=MainAccountId"
    $checkAcctRaw = Invoke-D365 -Arguments @("data", "find", "MainAccounts", "--query", $checkQuery, "-o", "json")
    $checkAcctResult = Parse-Result $checkAcctRaw
    
    if ($checkAcctResult -and $checkAcctResult.success -eq $true -and $checkAcctResult.count -gt 0) {
        Write-Host "  Account $id already exists - skipping" -ForegroundColor Yellow
        $skipped++
        continue
    }
    
    # Create
    $body = "{""MainAccountId"":""$id"",""Name"":""$name"",""MainAccountType"":""$type"",""ChartOfAccounts"":""ACME-COA""}"
    $createAcctRaw = Invoke-D365Create -Entity "MainAccounts" -JsonBody $body
    $createAcctResult = Parse-Result $createAcctRaw
    
    if ($createAcctResult -and $createAcctResult.success -eq $true) {
        Write-Host "  Created account $id ($name)" -ForegroundColor Green
        $created++
    } else {
        Write-Host "  FAILED to create account $id" -ForegroundColor Red
        Write-Host "  $createAcctRaw" -ForegroundColor Red
        $failed++
    }
}

Write-Host "`n--- Main Accounts Summary ---" -ForegroundColor Cyan
Write-Host "  Created: $created" -ForegroundColor Green
Write-Host "  Skipped: $skipped" -ForegroundColor Yellow
Write-Host "  Failed:  $failed" -ForegroundColor Red

# ============================================================
# STEP 7: Verify all main accounts
# ============================================================
Write-Step 7 "Verify all main accounts under ACME-COA"
$verifyAllRaw = Invoke-D365 -Arguments @("data", "find", "MainAccounts", "--query", '$filter=ChartOfAccounts eq ''ACME-COA''&$top=100&$select=MainAccountId,Name,MainAccountType', "-o", "json")
Write-Host $verifyAllRaw
$verifyAllResult = Parse-Result $verifyAllRaw
if ($verifyAllResult -and $verifyAllResult.success -eq $true -and $verifyAllResult.count -ge 8) {
    Write-Host "All 8 main accounts verified!" -ForegroundColor Green
} elseif ($verifyAllResult -and $verifyAllResult.success -eq $true) {
    Write-Host "Expected 8 accounts, found $($verifyAllResult.count)" -ForegroundColor Yellow
} else {
    Write-Host "Verification query failed" -ForegroundColor Red
}

# ============================================================
# STEP 8: Run doctor
# ============================================================
Write-Step 8 "Run d365 doctor"
$doctorRaw = Invoke-D365 -Arguments @("doctor", "-o", "json")
Write-Host $doctorRaw

Write-Host "`n========================================" -ForegroundColor Green
Write-Host "ACME Corp Legal Entity Setup Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green

# Write a log file with results
$logPath = Join-Path $PSScriptRoot "setup-acme-log.txt"
@"
ACME Corp Legal Entity Setup Log
Generated: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')
Main Accounts Created: $created
Main Accounts Skipped: $skipped
Main Accounts Failed: $failed
Status: Complete
"@ | Set-Content -Path $logPath -Force
Write-Host "Log written to: $logPath"
