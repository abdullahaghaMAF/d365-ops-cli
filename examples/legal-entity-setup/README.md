# Legal Entity Setup Example

This example shows how an AI agent can create a legal entity with chart of accounts using the D365 CLI.

## Batch File

See `setup.jsonl` for the batch commands.

## Steps

1. Connect to your D365 environment
2. Run the batch: `d365 batch -f setup.jsonl`
3. Verify: `d365 data find LegalEntities --query "$filter=LegalEntityId eq 'CONT'&$select=LegalEntityId,Name"`

## AI Agent Workflow

An AI agent would execute these steps conversationally:

1. Check if the legal entity exists
2. Create the legal entity
3. Set up chart of accounts
4. Create main accounts
5. Verify the setup