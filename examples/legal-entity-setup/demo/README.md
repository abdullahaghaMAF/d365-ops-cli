# Legal Entity Setup Demo

This folder contains demo scripts showing the legal entity setup workflow.

## Running the Demo

### Prerequisites
- d365 CLI built and in PATH
- Connected to a D365 F&O environment: `d365 connect <url> --tenant-id <tid> --client-id <cid> --client-secret <secret>`

### Using Batch Mode

Run the full setup in one command:
```bash
d365 batch -f ../batch.jsonl
```

### Step by Step

1. Check connection:
```bash
d365 status
```

2. Verify legal entity doesn't exist:
```bash
d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$top=1&$select=LegalEntityId"
```

3. Create legal entity:
```bash
d365 data create LegalEntities --body '{"LegalEntityId":"CONT","Name":"Contoso Ltd","AddressCountryRegionId":"US","CurrencyCode":"USD"}'
```

4. Verify creation:
```bash
d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$top=1&$select=LegalEntityId,Name"
```

5. Create main accounts:
```bash
d365 data create MainAccounts --body '{"MainAccountId":"110110","Name":"Cash - USD","MainAccountType":"Asset","ChartOfAccounts":"CONT-COA"}'
```

6. Run diagnostics:
```bash
d365 doctor
```