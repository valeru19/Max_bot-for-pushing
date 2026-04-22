package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Token            string
	MockMode         bool
	RequestDelay     time.Duration
	MetricsAddr      string
	CommandPolicies  map[string]string
	WelcomeMessage   string
	BroadcastMessage string
}

func MustLoad() Config {
	mockMode := envBool("MOCK_MODE", true)
	token := os.Getenv("BOT_TOKEN")
	commandsConfigPath := envString("COMMANDS_CONFIG_PATH", "configs/commands.yaml")
	commandsSchemaPath := envString("COMMANDS_SCHEMA_PATH", "configs/commands.schema.json")

	if !mockMode && token == "" {
		log.Fatal("BOT_TOKEN is required when MOCK_MODE=false")
	}

	commandPolicies, err := loadCommandPolicies(
		commandsConfigPath,
		commandsSchemaPath,
		"COMMAND_POLICIES",
		"/broadcast=admin_only,/help=any_user,/status=any_user",
	)
	if err != nil {
		log.Fatalf("failed to load command policies: %v", err)
	}

	return Config{
		Token:            token,
		MockMode:         mockMode,
		RequestDelay:     envDuration("REQUEST_DELAY_MS", 50*time.Millisecond),
		MetricsAddr:      envString("METRICS_ADDR", ""),
		CommandPolicies:  commandPolicies,
		WelcomeMessage:   envString("WELCOME_MESSAGE", "Бот подключен. Готов отправлять уведомления участникам."),
		BroadcastMessage: envString("BROADCAST_MESSAGE", "Служебное уведомление от деканата."),
	}
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	ms, err := strconv.Atoi(value)
	if err != nil || ms < 1 {
		return fallback
	}

	return time.Duration(ms) * time.Millisecond
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func loadCommandPolicies(path string, schemaPath string, envKey string, fallback string) (map[string]string, error) {
	if path != "" {
		policies, err := LoadCommandPoliciesFromYAML(path, schemaPath)
		if err == nil {
			return policies, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}

	raw := envString(envKey, fallback)
	return parseCommandPoliciesCSV(raw)
}

func parseCommandPoliciesCSV(raw string) (map[string]string, error) {
	parts := strings.Split(raw, ",")
	result := make(map[string]string, len(parts))
	var invalidEntries []string

	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}

		chunks := strings.SplitN(entry, "=", 2)
		if len(chunks) != 2 {
			invalidEntries = append(invalidEntries, fmt.Sprintf("%s (expected command=policy)", entry))
			continue
		}

		cmd := strings.TrimSpace(chunks[0])
		policy := strings.ToLower(strings.TrimSpace(chunks[1]))
		if cmd == "" || policy == "" {
			invalidEntries = append(invalidEntries, fmt.Sprintf("%s (empty command or policy)", entry))
			continue
		}

		if !strings.HasPrefix(cmd, "/") {
			cmd = "/" + cmd
		}

		normalized, ok := normalizePolicy(policy)
		if !ok {
			invalidEntries = append(invalidEntries, fmt.Sprintf("%s (unsupported policy %q)", entry, policy))
			continue
		}
		result[cmd] = normalized
	}

	if len(invalidEntries) > 0 {
		return nil, fmt.Errorf("invalid COMMAND_POLICIES entries: %s", strings.Join(invalidEntries, "; "))
	}

	return result, nil
}

type commandsYAML struct {
	Commands map[string]commandYAML `yaml:"commands"`
}

type commandYAML struct {
	Policy string `yaml:"policy"`
}

func LoadCommandPoliciesFromYAML(path string, schemaPath string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err = validateCommandsYAMLBySchema(data, schemaPath); err != nil {
		return nil, err
	}

	var parsed commandsYAML
	if err = yaml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parse yaml %s: %w", path, err)
	}
	if len(parsed.Commands) == 0 {
		return nil, fmt.Errorf("yaml %s has empty commands section", path)
	}

	result := make(map[string]string, len(parsed.Commands))
	for command, cfg := range parsed.Commands {
		cmd := strings.TrimSpace(command)
		if cmd == "" || !strings.HasPrefix(cmd, "/") {
			return nil, fmt.Errorf("invalid command key %q in %s", command, path)
		}
		policy := strings.TrimSpace(cfg.Policy)
		normalized, ok := normalizePolicy(policy)
		if !ok {
			return nil, fmt.Errorf("invalid policy %q for command %s in %s", cfg.Policy, cmd, path)
		}
		result[cmd] = normalized
	}

	return result, nil
}

func validateCommandsYAMLBySchema(yamlData []byte, schemaPath string) error {
	if strings.TrimSpace(schemaPath) == "" {
		return errors.New("commands schema path is empty")
	}

	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("read schema %s: %w", schemaPath, err)
	}

	schema, err := jsonschema.CompileString(filepath.Base(schemaPath), string(schemaBytes))
	if err != nil {
		return fmt.Errorf("compile schema %s: %w", schemaPath, err)
	}

	var doc interface{}
	if err = yaml.Unmarshal(yamlData, &doc); err != nil {
		return fmt.Errorf("parse yaml for schema validation: %w", err)
	}

	if err = schema.Validate(doc); err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}

	return nil
}

func normalizePolicy(policy string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "any", "any_user", "public":
		return "any_user", true
	case "admin", "admin_only":
		return "admin_only", true
	default:
		return "", false
	}
}
