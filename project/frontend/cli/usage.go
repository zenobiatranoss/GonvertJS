package cli

import "fmt"

// Usage formats command usage.
func Usage(cmd Command) string {
	return fmt.Sprintf("%s - %s", cmd.Name, cmd.Description)
}
