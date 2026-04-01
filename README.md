# D365 Ops CLI

A structured, scriptable CLI for Dynamics 365 Finance & Operations. Designed for AI agents with full human usability.

## Features

- **12+ commands** covering Data (OData CRUD), API (actions), and diagnostics
- **Structured JSON output** on every command — predictable parsing for AI agents
- **TTY auto-detection** — JSON when piped, tables when interactive
- **Client-credentials auth** — connect with Azure AD app registration
- **AI guardrails** — entity name suggestions, `$select` warnings, delete confirmation
- **AI system prompt** — `d365 agent-prompt` generates a complete tool description for agents
- **Self-diagnosing** — `d365 doctor` checks config, auth, and connectivity

## Quick Start
```bash
# Build
go build -o d365.exe .

# Connect to your D365 environment
d365 connect https://your-env.operations.dynamics.com --tenant-id <tid> --client-id <cid> --client-secret <secret>

# Query data
d365 data find CustomersV3 --query "$top=5&$select=CustomerAccount,Name"

# Check status
d365 status
```

> **PowerShell users:** OData parameters like `$top`, `$select`, and `$filter` start with `$`, which PowerShell treats as variables. Always wrap `--query` values in **single quotes** to prevent expansion.

## Commands

| Command | Description |
|---------|-------------|
| `connect` | Authenticate and connect to a D365 environment |
| `disconnect` | Disconnect from the current environment |
| `status` | Show current connection status |
| `company` | Get or set the active legal entity |
| `data find` | Query records from a D365 entity |
| `data find-type` | Search for available entity names |
| `data metadata` | Fetch entity metadata |
| `data create` | Create a new record |
| `data update` | Update an existing record |
| `data delete` | Delete a record (with confirmation) |
| `api find` | Search for available D365 actions |
| `api invoke` | Invoke a D365 action or function |
| `doctor` | Check config, auth, and connectivity |
| `agent-prompt` | Generate system prompt for AI agents |
| `version` | Print CLI version |

## AI Agent Integration

Generate a system prompt and let AI agents drive D365 operations:
```bash
d365 agent-prompt
```

The prompt includes a catalog of 19 common D365 entities, guardrail descriptions, and workflow patterns so agents work correctly out of the box.

## Prerequisites

- Go 1.22+
- Azure AD app registration with D365 F&O permissions
- D365 Finance & Operations environment URL

## Project Structure
```
d365-ops-cli/
├── main.go
├── cmd/                  # Cobra command definitions
├── internal/
│   ├── auth/             # Azure AD authentication
│   ├── client/           # HTTP + OData client
│   ├── config/           # Configuration and session management
│   ├── guardrails/       # AI safety rules engine
│   ├── output/           # Renderer (JSON, table, CSV, raw)
│   ├── errors/           # Structured error types
│   ├── daemon/           # Form session daemon (planned)
│   └── batch/            # Batch executor (planned)
├── pkg/types/            # Shared types
├── docs/                 # Documentation
└── examples/             # Usage examples
```

## Roadmap

- [ ] Additional auth methods (device-code, browser, az-cli, managed-identity)
- [ ] Form daemon for stateful UI automation
- [ ] Batch mode (JSONL pipeline)
- [ ] Schema export for tool registration
- [ ] CI/CD with GitHub Actions

## License

MIT — see [LICENSE](LICENSE).