# Command Reference

## Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--output` | `-o` | Output format: json, table, csv, raw (default: auto-detect) |
| `--company` | `-c` | D365 company/legal entity to use |
| `--verbose` | `-v` | Enable verbose output |

## Connection

### connect
Authenticate and connect to a D365 F&O environment.
```bash
d365 connect <environment-url> --tenant-id <tid> --client-id <cid> --client-secret <secret>
d365 connect <url> --auth-method device-code --tenant-id <tid> --client-id <cid>
d365 connect <url> --auth-method browser --tenant-id <tid> --client-id <cid>
d365 connect <url> --auth-method az-cli
d365 connect <url> --auth-method managed-identity
```

### disconnect
Disconnect from the current environment.
```bash
d365 disconnect
```

### status
Show current connection status.
```bash
d365 status
```

### company
Get or set the active legal entity.
```bash
d365 company          # Show current
d365 company USMF     # Set to USMF
```

## Data (OData CRUD)

### data find
Query records from a D365 entity.
```bash
d365 data find CustomersV3 --query '$top=5&$select=CustomerAccount,Name'
d365 data find VendorsV2 --query '$filter=VendorGroupId eq "20"&$select=VendorAccount'
```

### data find-type
Search for available entity names.
```bash
d365 data find-type customer
d365 data find-type journal
```

### data metadata
Fetch entity field information.
```bash
d365 data metadata CustomersV3
d365 data metadata CustomersV3 --keys
```

### data create
Create a new record.
```bash
d365 data create CustomersV3 --body '{"CustomerAccount":"CUST001","Name":"Test Customer"}'
```

### data update
Update an existing record.
```bash
d365 data update CustomersV3 --key "'CUST001'" --body '{"Name":"Updated Name"}'
```

### data delete
Delete a record (requires confirmation).
```bash
d365 data delete CustomersV3 --key "'CUST001'"
d365 data delete CustomersV3 --key "'CUST001'" --force
```

## API (Actions)

### api find
Search for available D365 actions and functions.
```bash
d365 api find post
d365 api find journal
```

### api invoke
Invoke a D365 action or function.
```bash
d365 api invoke PostJournal --entity GeneralJournalHeaders --body '{"journalNumber":"JRN001"}'
d365 api invoke SomeUnboundAction --body '{"param":"value"}'
```

## Form (Daemon)

### daemon start / stop / status
Manage the background form daemon.
```bash
d365 daemon start
d365 daemon stop
d365 daemon status
```

### form open / close / state
Manage form sessions.
```bash
d365 form open CustTable
d365 form state CustTable
d365 form state                # List all open forms
d365 form close CustTable
```

### form set / click / lookup / tab / filter
Interact with form controls.
```bash
d365 form set --form CustTable --field CustomerAccount --value "CUST001"
d365 form click --form CustTable --button Save
d365 form lookup --form CustTable --field CustomerGroup
d365 form tab --form CustTable --tab General
d365 form filter --form CustTable --expr "CustomerAccount eq 'CUST001'"
```

### form grid-select / grid-add / grid-remove / grid-data
Grid operations.
```bash
d365 form grid-data --form SalesTable
d365 form grid-select --form SalesTable --row 0
d365 form grid-add --form SalesTable --body '{"ItemId":"A0001","Quantity":10}'
d365 form grid-remove --form SalesTable --row 2
```

## Utilities

### batch
Execute multiple commands from a JSONL file.
```bash
d365 batch -f commands.jsonl
cat commands.jsonl | d365 batch
```

### doctor
Run diagnostics.
```bash
d365 doctor
```

### agent-prompt
Generate system prompt for AI agents.
```bash
d365 agent-prompt
```

### schema
Export CLI schema for tool registration.
```bash
d365 schema
d365 schema --full
```

### quickstart
Interactive guided setup.
```bash
d365 quickstart
```

### version
Print CLI version.
```bash
d365 version
```