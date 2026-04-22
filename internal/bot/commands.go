package bot

import (
	"fmt"
	"sort"
	"strings"
)

type commandPolicy string

const (
	policyAnyUser commandPolicy = "any_user"
	policyAdmin   commandPolicy = "admin_only"
)

func parsePolicy(raw string) (commandPolicy, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "any", "any_user", "public":
		return policyAnyUser, nil
	case "admin", "admin_only":
		return policyAdmin, nil
	default:
		return "", fmt.Errorf("unknown policy %q", raw)
	}
}

func supportedCommands(router map[string]commandSpec) []string {
	commands := make([]string, 0, len(router))
	for command := range router {
		commands = append(commands, command)
	}
	sort.Strings(commands)
	return commands
}
