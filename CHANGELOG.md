# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-04-01

### Added
- Initial release
- 25+ commands covering Data, API, Form, and utility operations
- 5 authentication methods: client-credentials, device-code, browser, az-cli, managed-identity
- Structured JSON output on all commands
- TTY auto-detection (JSON when piped, tables when interactive)
- AI guardrails: entity suggestions, $select/$top warnings, delete confirmation
- `agent-prompt` command for AI agent integration
- `schema` command for tool registration export
- `doctor` command for self-diagnostics
- `quickstart` command for interactive setup
- `batch` command for JSONL pipeline execution
- Form daemon with TCP IPC for stateful form sessions
- Form commands: open, close, state, set, click, lookup, tab, filter, grid operations
- Cross-platform support: Windows, macOS, Linux (amd64 + arm64)
- Legal entity setup example with batch file and Copilot prompt
- CI/CD with GitHub Actions
- Full documentation: commands, AI agents, configuration