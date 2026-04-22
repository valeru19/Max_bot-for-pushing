package tests

import (
	"os"
	"path/filepath"
	"testing"

	"maxbot/internal/config"
)

func writeSchema(t *testing.T, dir string) string {
	t.Helper()
	schemaPath := filepath.Join(dir, "commands.schema.json")
	schema := `{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["commands"],
  "properties": {
    "commands": {
      "type": "object",
      "propertyNames": { "pattern": "^/[a-z0-9_]+$" },
      "additionalProperties": {
        "type": "object",
        "required": ["policy"],
        "properties": {
          "policy": { "enum": ["any_user", "admin_only", "any", "admin", "public"] }
        }
      }
    }
  }
}`
	if err := os.WriteFile(schemaPath, []byte(schema), 0o644); err != nil {
		t.Fatalf("write schema: %v", err)
	}
	return schemaPath
}

func TestConfig_LoadCommandPoliciesFromYAML_OK(t *testing.T) {
	dir := t.TempDir()
	schemaPath := writeSchema(t, dir)
	path := filepath.Join(dir, "commands.yaml")
	content := `version: 1
commands:
  /broadcast:
    policy: admin_only
  /help:
    policy: any_user
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	policies, err := config.LoadCommandPoliciesFromYAML(path, schemaPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if policies["/broadcast"] != "admin_only" {
		t.Fatalf("expected /broadcast=admin_only, got %q", policies["/broadcast"])
	}
	if policies["/help"] != "any_user" {
		t.Fatalf("expected /help=any_user, got %q", policies["/help"])
	}
}

func TestConfig_LoadCommandPoliciesFromYAML_InvalidCommand(t *testing.T) {
	dir := t.TempDir()
	schemaPath := writeSchema(t, dir)
	path := filepath.Join(dir, "commands.yaml")
	content := `commands:
  broadcast:
    policy: admin_only
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	_, err := config.LoadCommandPoliciesFromYAML(path, schemaPath)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestConfig_LoadCommandPoliciesFromYAML_InvalidSchemaPolicy(t *testing.T) {
	dir := t.TempDir()
	schemaPath := writeSchema(t, dir)
	path := filepath.Join(dir, "commands.yaml")
	content := `commands:
  /help:
    policy: super_admin
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	_, err := config.LoadCommandPoliciesFromYAML(path, schemaPath)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}
