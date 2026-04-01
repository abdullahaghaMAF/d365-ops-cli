package batch

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
)

// Command represents a single batch command.
type Command struct {
	Action string                 `json:"action"`
	Entity string                 `json:"entity,omitempty"`
	Query  string                 `json:"query,omitempty"`
	Key    string                 `json:"key,omitempty"`
	Body   map[string]interface{} `json:"body,omitempty"`
}

// Result holds the outcome of a single batch command.
type Result struct {
	Index    int            `json:"index"`
	Command  Command        `json:"command"`
	Response types.Response `json:"response"`
}

// ExecuteFile reads a JSONL file and executes each command.
func ExecuteFile(path string) ([]Result, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open batch file: %w", err)
	}
	defer file.Close()

	c, err := client.NewFromConfig()
	if err != nil {
		return nil, fmt.Errorf("cannot create client: %w", err)
	}

	results := make([]Result, 0)
	scanner := bufio.NewScanner(file)
	index := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		var cmd Command
		if err := json.Unmarshal([]byte(line), &cmd); err != nil {
			results = append(results, Result{
				Index:   index,
				Command: cmd,
				Response: types.NewError("batch", "PARSE_ERROR",
					fmt.Sprintf("Line %d: %s", index+1, err.Error()),
					"Each line must be valid JSON"),
			})
			index++
			continue
		}

		resp := executeCommand(c, cmd)
		results = append(results, Result{
			Index:    index,
			Command:  cmd,
			Response: resp,
		})
		index++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading batch file: %w", err)
	}

	return results, nil
}

// ExecuteStdin reads commands from stdin.
func ExecuteStdin() ([]Result, error) {
	c, err := client.NewFromConfig()
	if err != nil {
		return nil, fmt.Errorf("cannot create client: %w", err)
	}

	results := make([]Result, 0)
	scanner := bufio.NewScanner(os.Stdin)
	index := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		var cmd Command
		if err := json.Unmarshal([]byte(line), &cmd); err != nil {
			results = append(results, Result{
				Index:   index,
				Command: cmd,
				Response: types.NewError("batch", "PARSE_ERROR",
					fmt.Sprintf("Line %d: %s", index+1, err.Error()),
					"Each line must be valid JSON"),
			})
			index++
			continue
		}

		resp := executeCommand(c, cmd)
		results = append(results, Result{
			Index:    index,
			Command:  cmd,
			Response: resp,
		})
		index++
	}

	return results, nil
}

func executeCommand(c *client.Client, cmd Command) types.Response {
	switch cmd.Action {
	case "find":
		if cmd.Entity == "" {
			return types.NewError("batch", "MISSING_ENTITY", "Entity is required for find", "")
		}
		result, err := c.GetEntity(cmd.Entity, cmd.Query)
		if err != nil {
			return types.NewError("batch", "QUERY_ERROR", err.Error(), "")
		}
		return types.NewSuccess("data find", cmd.Entity, result.Value, len(result.Value))

	case "create":
		if cmd.Entity == "" || cmd.Body == nil {
			return types.NewError("batch", "MISSING_ARGS", "Entity and body are required for create", "")
		}
		result, err := c.CreateEntity(cmd.Entity, cmd.Body)
		if err != nil {
			return types.NewError("batch", "CREATE_ERROR", err.Error(), "")
		}
		return types.NewSuccess("data create", cmd.Entity, result, 1)

	case "update":
		if cmd.Entity == "" || cmd.Key == "" || cmd.Body == nil {
			return types.NewError("batch", "MISSING_ARGS", "Entity, key, and body are required for update", "")
		}
		if err := c.UpdateEntity(cmd.Entity, cmd.Key, cmd.Body); err != nil {
			return types.NewError("batch", "UPDATE_ERROR", err.Error(), "")
		}
		return types.NewSuccess("data update", cmd.Entity, map[string]string{"status": "updated", "key": cmd.Key}, 1)

	case "delete":
		if cmd.Entity == "" || cmd.Key == "" {
			return types.NewError("batch", "MISSING_ARGS", "Entity and key are required for delete", "")
		}
		if err := c.DeleteEntity(cmd.Entity, cmd.Key); err != nil {
			return types.NewError("batch", "DELETE_ERROR", err.Error(), "")
		}
		return types.NewSuccess("data delete", cmd.Entity, map[string]string{"status": "deleted", "key": cmd.Key}, 1)

	default:
		return types.NewError("batch", "UNKNOWN_ACTION",
			fmt.Sprintf("Unknown action: %s", cmd.Action),
			"Supported actions: find, create, update, delete")
	}
}