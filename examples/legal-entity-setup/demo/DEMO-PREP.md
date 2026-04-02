# Demo Preparation

## Prerequisites

1. D365 F&O environment with admin access
2. Azure AD app registration with D365 permissions
3. d365 CLI built and available in PATH

## Before the Demo

### 1. Run Preflight Checks
```powershell
.\preflight.ps1
```

This will verify:
- CLI is installed and accessible
- Connection to D365 is active
- Target legal entity (CONT) does not already exist
- Required permissions are in place

### 2. Environment Setup

Ensure you are connected:
```bash
d365 connect https://your-env.operations.dynamics.com --tenant-id <tid> --client-id <cid> --client-secret <secret>
d365 status
d365 doctor
```

### 3. Clean Previous Runs

If you've run the demo before, clean up first:
```powershell
.\cleanup.ps1
```

## Demo Flow

1. Show `d365 --help` to introduce the CLI
2. Show `d365 status` to confirm connection
3. Run `d365 data find-type legal` to discover entity names
4. Run `d365 data metadata LegalEntities --keys` to show key fields
5. Walk through the batch file: `d365 batch -f ..\batch.jsonl`
6. Verify results: `d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$select=LegalEntityId,Name"`
7. Show `d365 agent-prompt` to demonstrate AI integration

## After the Demo

Run cleanup to remove demo data:
```powershell
.\cleanup.ps1
```