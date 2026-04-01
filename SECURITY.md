# Security Policy

## Reporting Vulnerabilities

Please report security vulnerabilities by opening a GitHub issue or contacting the maintainer directly.

## Credential Storage

- Credentials are stored in `~/.d365/config.json` with file permissions 0600
- Access tokens are cached locally and expire automatically
- Client secrets are stored in plaintext — use environment variables for production
- Never commit config files containing secrets

## Best Practices

- Use managed identity or az-cli auth when possible
- Rotate client secrets regularly
- Use separate app registrations for dev/prod
- Restrict API permissions to minimum required