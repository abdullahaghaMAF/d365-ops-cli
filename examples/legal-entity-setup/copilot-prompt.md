# D365 Legal Entity Setup

You have access to the `d365` CLI tool for managing Dynamics 365 Finance & Operations.
Use `.\d365.exe` (or `d365` if it's on your PATH) to run commands.

## Important Rules

- **Use ONLY the `d365` CLI tool** — do NOT use MCP tools, MCP servers, or any other D365 integration. All operations must go through `d365` commands.
- **Always use single quotes** for `--query` values (OData `$` parameters conflict with shell variable expansion). To embed OData string literals, use `'"'"'value'"'"'` (bash) — do NOT use `''` (that's PowerShell syntax).
- **Creates are NOT idempotent** — always query first to check if a record already exists before creating it
- **Verify after every create** — re-query the record to confirm it was created successfully
- **Use the exact entity set names** listed below — do not guess or search for them
- **Use `--keys` when checking metadata** — `d365 data metadata <Entity> --keys` returns only key fields, avoiding large responses

## Entity Reference

Use these exact entity set names — no need to call `find-type`:

| Entity Set | Description | Key Fields |
|-----------|-------------|------------|
| LegalEntities | Legal entities / companies | LegalEntityId |
| ChartOfAccounts | Chart of accounts definitions | ChartOfAccounts |
| Ledgers | Ledger configuration per company | LegalEntityId |
| MainAccounts | Chart of accounts main accounts | dataAreaId, MainAccountId, ChartOfAccounts |

## Task

Create a new legal entity called **ACME Corp** with the company ID **ACME**, then set up its general ledger with a basic chart of accounts.

## Steps

### 1. Check connection

d365 status

### 2. Create the legal entity

First check it doesn't exist:

d365 data find LegalEntities --query "$filter=LegalEntityId eq 'ACME'&$top=1&$select=LegalEntityId,Name"

If the result `value` array is empty, create it (use minimal fields only — extra fields like CompanyType or AddressCountryRegion cause errors):

d365 data create LegalEntities --body '{"LegalEntityId":"ACME","Name":"ACME Corp"}'

Verify it was created:

d365 data find LegalEntities --query "$filter=LegalEntityId eq 'ACME'&$top=1&$select=LegalEntityId,Name"

### 3. Switch to the new company

d365 company ACME

### 4. Create a chart of accounts

First check it doesn't exist:

d365 data find ChartOfAccounts --query "$filter=ChartOfAccounts eq 'ACME-COA'&$top=1&$select=ChartOfAccounts"

If empty, create:

d365 data create ChartOfAccounts --body '{"ChartOfAccounts":"ACME-COA","Description":"ACME Corp Chart of Accounts"}'

Verify:

d365 data find ChartOfAccounts --query "$filter=ChartOfAccounts eq 'ACME-COA'&$top=1&$select=ChartOfAccounts,Description"

### 5. Configure the general ledger

The Ledgers entity requires `LegalEntityId` explicitly. The `Name` field is read-only and cannot be set on insert.

d365 data create Ledgers --body '{"LegalEntityId":"ACME","ChartOfAccounts":"ACME-COA","AccountingCurrency":"USD","ReportingCurrency":"USD","FiscalCalendar":"Standard"}'

### 6. Create main accounts

Create each account one at a time. Always check-before-create. All accounts use `ChartOfAccounts: ACME-COA`.

| Account ID | Name                | Type       |
|-----------|---------------------|------------|
| 110100    | Cash                 | Asset      |
| 120100    | Accounts Receivable  | Asset      |
| 210100    | Accounts Payable     | Liability  |
| 310100    | Retained Earnings    | Equity     |
| 410100    | Revenue              | Revenue    |
| 510100    | Cost of Goods Sold   | Expense    |
| 610100    | Operating Expenses   | Expense    |
| 620100    | Payroll Expense      | Expense    |

For each account, first check existence:

d365 data find MainAccounts --query "$filter=MainAccountId eq '110100' and ChartOfAccounts eq 'ACME-COA'&$top=1&$select=MainAccountId"

If empty, create:

d365 data create MainAccounts --body '{"MainAccountId":"110100","Name":"Cash","MainAccountType":"Asset","ChartOfAccounts":"ACME-COA"}'

Repeat for all 8 accounts.

### 7. Verify the setup

Query all accounts under the chart of accounts:

d365 data find MainAccounts --query "$filter=ChartOfAccounts eq 'ACME-COA'&$select=MainAccountId,Name,MainAccountType"

Expected: 8 main accounts returned.

## Error Recovery

- If a create returns an error, read the error message carefully — it often tells you exactly what's wrong
- If you get a 409 Conflict, the record already exists — move to the next step
- If you get a timeout, retry the command
- Use `d365 data metadata <EntitySet> --keys` to inspect key fields (use `--keys` to keep the response small)
- If a field name is wrong, use `d365 data find <Entity> --query "$top=1"` to see all available field names from a real record

## Output Format

All commands return structured JSON:

{
  "success": true/false,
  "command": "command name",
  "entity": "entity name",
  "count": number,
  "data": result,
  "error": { "code": "...", "message": "...", "suggestion": "..." },
  "timestamp": "ISO8601"
}

Parse the `success` field to determine if a command worked. Parse `count` and `data` to check results.