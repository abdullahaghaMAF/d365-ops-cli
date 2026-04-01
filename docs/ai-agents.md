# AI Agent Integration Guide

## Overview

D365 CLI is designed as the primary interface for AI agents to interact with Dynamics 365 Finance & Operations. Agents execute CLI commands via Bash and parse structured JSON responses.

## Setup

### Step 1: Generate the system prompt
```bash
d365 agent-prompt
```

This outputs a complete system prompt containing all commands, a catalog of 19 common entities, guardrails, and workflow patterns.

### Step 2: Register the CLI as a tool

Use `d365 schema --full` to export the CLI schema for tool registration in your agent framework.

### Step 3: Connect to D365
```bash
d365 connect https://your-env.operations.dynamics.com --tenant-id <tid> --client-id <cid> --client-secret <secret>
```

### Step 4: Let the agent work

The agent only needs the Bash tool. It executes d365 commands and parses the JSON output.

## Token Efficiency

The CLI approach uses ~100 tokens per turn for tool definitions (just Bash), compared to ~2,900 tokens per turn for MCP tool schemas.

| Workflow length | MCP tokens | CLI tokens | Savings |
|----------------|------------|------------|---------|
| 10 turns | ~29,000 | ~3,500 | 88% |
| 15 turns | ~44,000 | ~4,000 | 91% |
| 20 turns | ~58,000 | ~4,500 | 92% |

## Workflow Patterns

### Check-before-create
```bash
# 1. Check if record exists
d365 data find CustomersV3 --query "$filter=CustomerAccount eq 'CUST001'&$top=1&$select=CustomerAccount"

# 2. If count=0, create
d365 data create CustomersV3 --body '{"CustomerAccount":"CUST001","Name":"New Customer"}'
```

### Verify-after-create
```bash
# 1. Create
d365 data create CustomersV3 --body '{"CustomerAccount":"CUST001","Name":"New Customer"}'

# 2. Verify
d365 data find CustomersV3 --query "$filter=CustomerAccount eq 'CUST001'&$top=1&$select=CustomerAccount"
```

### Entity discovery
```bash
# Find entity name
d365 data find-type customer

# Get key fields
d365 data metadata CustomersV3 --keys

# Query with proper fields
d365 data find CustomersV3 --query '$top=5&$select=CustomerAccount,Name'
```

## Copilot Example

1. Feed the output of `d365 agent-prompt` as the system prompt
2. Give the agent access to Bash
3. Ask: "Create a new legal entity called CONTOSO with USD as the accounting currency"
4. The agent will:
   - Check if CONTOSO exists via `d365 data find`
   - Create via `d365 data create LegalEntities --body '{...}'`
   - Verify via `d365 data find`

## Guardrails

The CLI includes built-in guardrails for AI agents:

- **$select warning**: Alerts when queries don't use $select
- **$top warning**: Alerts when queries don't limit results
- **Entity suggestions**: Suggests correct entity names for common terms
- **Delete confirmation**: Requires confirmation before deletes
- **Bulk delete block**: Prevents wildcard deletes