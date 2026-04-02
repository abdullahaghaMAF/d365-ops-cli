# Legal Entity Setup Example

A complete walkthrough for creating a legal entity with chart of accounts and general ledger in D365 F&O using the d365 CLI — either manually, via batch, or driven by an AI agent.

## Files

| File | Description |
|------|-------------|
| `legal-entity.json` | Legal entity configuration data |
| `chart-of-accounts.json` | Chart of accounts structure |
| `main-accounts.json` | Main account definitions (18 accounts) |
| `ledger.json` | Ledger configuration linking entity to CoA |
| `batch.jsonl` | JSONL batch file for automated setup |
| `copilot-prompt.md` | System prompt for AI agent-driven setup |
| `demo/` | Step-by-step demo scripts |

## Quick Start

### Option 1: Batch Mode
```bash
d365 connect https://your-env.operations.dynamics.com --tenant-id <tid> --client-id <cid> --client-secret <secret>
d365 batch -f batch.jsonl
```

### Option 2: AI Agent
Feed `copilot-prompt.md` to your AI agent along with the `d365 agent-prompt` output. The agent will execute the setup conversationally.

### Option 3: Manual
Follow the steps in `demo/README.md`.

## What Gets Created

1. **Legal Entity**: CONT (Contoso Ltd) — US-based, USD currency
2. **Chart of Accounts**: CONT-COA with MainAccount, Department, CostCenter segments
3. **Main Accounts**: 18 accounts across Asset, Liability, Equity, Revenue, Expense
4. **Ledger**: Links CONT to CONT-COA with USD accounting / EUR reporting currency