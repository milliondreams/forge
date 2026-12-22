package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/rustic-ai/forge/forge-go/protocol"
)

//go:embed introspect/check_spec.py
var checkSpecScript []byte

// specChecker runs rustic-ai's check of a blueprint in the environments pack
// installs. Each environment checks the agents it runs, against the classes
// they will have at launch. The first one that has the check also checks the
// guild itself, which needs no agent class.
type specChecker struct {
	spec         map[string]interface{}
	guildChecked bool
	problems     []string
	// unchecked names the agents whose environment has a rustic-ai without
	// the check.
	unchecked []string
}

// run checks the named agents in the environment whose interpreter is python.
func (c *specChecker) run(ctx context.Context, opts LockOptions, dir, python string, agents []string) error {
	if agents == nil {
		agents = []string{}
	}
	request, err := json.Marshal(map[string]interface{}{
		"spec": c.spec, "agents": agents, "guild": !c.guildChecked, "known_fields": specFields(),
	})
	if err != nil {
		return err
	}
	script := filepath.Join(dir, "forge_check_spec.py")
	input, output := filepath.Join(dir, "forge_spec.json"), filepath.Join(dir, "forge_spec_problems.json")
	if err := os.WriteFile(script, checkSpecScript, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(input, request, 0o600); err != nil {
		return err
	}
	if _, err := opts.Run(ctx, dir, opts.Env, python, "-I", script, input, output); err != nil {
		return fmt.Errorf("check the blueprint: %w", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return fmt.Errorf("check the blueprint: the script wrote no result: %w", err)
	}
	var result struct {
		Problems    []string `json:"problems"`
		Unavailable bool     `json:"unavailable"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("check the blueprint: unexpected output: %w", err)
	}
	if result.Unavailable {
		c.unchecked = append(c.unchecked, agents...)
		return nil
	}
	c.guildChecked = true
	c.problems = append(c.problems, result.Problems...)
	return nil
}

// warnings says what the check couldn't look at.
func (c *specChecker) warnings() []string {
	if !c.guildChecked {
		return []string{"the blueprint wasn't checked for mistakes: the rusticai-core it resolves to has no check"}
	}
	if len(c.unchecked) > 0 {
		return []string{fmt.Sprintf("%s: settings and methods weren't checked for mistakes: the rusticai-core they run has no check", strings.Join(uniqueSorted(c.unchecked), ", "))}
	}
	return nil
}

// specFields lists the settings Forge reads from a guild spec, by the name of
// rustic-ai's model. Some, such as forge_extra_deps, are Forge's own, which
// rustic-ai would otherwise report as unknown.
func specFields() map[string][]string {
	fields := map[string][]string{}
	for _, value := range []interface{}{
		protocol.GuildSpec{}, protocol.AgentSpec{}, protocol.DependencySpec{}, protocol.ResourceSpec{}, protocol.QOSSpec{},
	} {
		model := reflect.TypeOf(value)
		for i := 0; i < model.NumField(); i++ {
			name, _, _ := strings.Cut(model.Field(i).Tag.Get("json"), ",")
			if name != "" && name != "-" {
				fields[model.Name()] = append(fields[model.Name()], name)
			}
		}
	}
	return fields
}
