# Copilot Prompt: Legal Entity Setup

Use this prompt with an AI agent that has access to the d365 CLI via Bash.

## Prompt

You are setting up a new legal entity in Dynamics 365 Finance & Operations using the d365 CLI.

### Task
Create a new legal entity called "Contoso Ltd" (ID: CONT) with:
1. US-based address in Redmond, WA
2. USD as the accounting currency
3. A chart of accounts (CONT-COA) with standard asset, liability, equity, revenue, and expense accounts
4. Ledger configuration linking the legal entity to the chart of accounts

### Instructions
- Use the d365 CLI commands via Bash
- Always check if a record exists before creating (check-before-create pattern)
- Always verify after creating (verify-after-create pattern)
- Use $select and $top in all queries
- Parse JSON responses to confirm success before proceeding

### Reference Data
- Legal entity config: see legal-entity.json
- Chart of accounts: see chart-of-accounts.json
- Main accounts: see main-accounts.json
- Ledger setup: see ledger.json

### Expected Workflow
1. `d365 status` — confirm connection
2. `d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$top=1&$select=LegalEntityId"` — check existence
3. `d365 data create LegalEntities --body '{...}'` — create legal entity
4. `d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$top=1&$select=LegalEntityId,Name"` — verify
5. Create main accounts one by one with check-before-create
6. Configure ledger
7. Run `d365 doctor` to confirm health