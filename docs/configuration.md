# Configuration

## Config Location

Configuration is stored at `~/.d365/config.json`.

## Profiles

Multiple profiles can be stored for different environments:
```bash
d365 connect https://dev.operations.dynamics.com --profile dev --tenant-id <tid> --client-id <cid> --client-secret <secret>
d365 connect https://prod.operations.dynamics.com --profile prod --tenant-id <tid> --client-id <cid> --client-secret <secret>
```

## Authentication Methods

| Method | Flag | Use Case |
|--------|------|----------|
| client-credentials | `--auth-method client-credentials` | Service-to-service, CI/CD |
| device-code | `--auth-method device-code` | Headless environments |
| browser | `--auth-method browser` | Interactive local development |
| az-cli | `--auth-method az-cli` | Reuse existing Azure CLI session |
| managed-identity | `--auth-method managed-identity` | Azure VMs, App Service |

## Environment Variables

| Variable | Description |
|----------|-------------|
| `D365_ENVIRONMENT` | Default environment URL |
| `D365_TENANT_ID` | Azure AD tenant ID |
| `D365_CLIENT_ID` | Azure AD app client ID |
| `D365_CLIENT_SECRET` | Azure AD app client secret |
| `D365_COMPANY` | Default company/legal entity |
| `D365_AUTH_METHOD` | Default auth method |

## Company Selection
```bash
d365 company USMF            # Set default company
d365 data find ... -c DAT    # Override per command
```