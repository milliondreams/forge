package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type specRequest struct {
	Agents      []string               `json:"agents"`
	Guild       bool                   `json:"guild"`
	KnownFields map[string][]string    `json:"known_fields"`
	Spec        map[string]interface{} `json:"spec"`
}

// checkRun answers pack's commands. The check gives answers in turn, the last
// one again when they run out, and its requests are kept.
func checkRun(t *testing.T, requests *[]specRequest, answers ...string) func(context.Context, string, []string, string, ...string) ([]byte, error) {
	t.Helper()
	var calls []string
	uvRun := fakeLockRun(t, &calls)
	return func(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, error) {
		switch {
		case args[0] == "venv":
			return nil, os.MkdirAll(args[len(args)-1], 0o755)
		case args[0] == "pip":
			return nil, nil
		case strings.HasSuffix(name, "python") && filepath.Base(args[1]) == "forge_check_spec.py":
			data, err := os.ReadFile(args[2])
			if err != nil {
				return nil, err
			}
			var request specRequest
			if err := json.Unmarshal(data, &request); err != nil {
				return nil, err
			}
			*requests = append(*requests, request)
			answer := answers[min(len(*requests), len(answers))-1]
			return []byte("imported!\n"), os.WriteFile(args[3], []byte(answer), 0o644)
		case strings.HasSuffix(name, "python"):
			out := map[string]interface{}{}
			for _, class := range args[3:] {
				out[class] = map[string]interface{}{"entry": map[string]interface{}{}, "needs": map[string]interface{}{}}
			}
			data, err := json.Marshal(out)
			if err != nil {
				return nil, err
			}
			return nil, os.WriteFile(args[2], data, 0o644)
		}
		return uvRun(ctx, dir, env, name, args...)
	}
}

func lockChecked(t *testing.T, pkg *Package, requests *[]specRequest, answers ...string) *LockResult {
	t.Helper()
	result, err := Lock(context.Background(), pkg, nil, LockOptions{
		UV: "uv", Python: "3.13", Platform: []string{"rusticai-forge==1.0.0", "rusticai-core"}, Env: []string{},
		Run: checkRun(t, requests, answers...), Introspect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func warned(result *LockResult, text string) bool {
	return strings.Contains(strings.Join(result.Warnings, "\n"), text)
}

func TestPackChecksEachEnvironmentsAgentsAndTheGuildOnce(t *testing.T) {
	pkg := lockTestPackage(t)
	// An extra package gives Helper an environment of its own.
	pkg.Blueprint.Spec["agents"].([]interface{})[1].(map[string]interface{})["forge_extra_deps"] = []interface{}{"httpx"}
	var requests []specRequest
	result := lockChecked(t, pkg, &requests, `{"problems": ["b", "a"]}`, `{"problems": ["a", "c"]}`)

	if len(requests) != 2 || !requests[0].Guild || requests[1].Guild {
		t.Fatalf("the guild must be checked once, first: %+v", requests)
	}
	// Tool runs in a container, so no environment has its class.
	if got := strings.Join(uniqueSorted(append(requests[0].Agents, requests[1].Agents...)), ","); got != "Chat,Helper" || len(requests[0].Agents) != 1 {
		t.Fatalf("agents = %v and %v", requests[0].Agents, requests[1].Agents)
	}
	if got := strings.Join(result.Problems, ","); got != "a,b,c" {
		t.Fatalf("problems = %s", got)
	}
	if warned(result, "wasn't checked") || warned(result, "weren't checked") {
		t.Fatalf("warnings = %v", result.Warnings)
	}
}

func TestPackTellsTheCheckForgesOwnSettings(t *testing.T) {
	var requests []specRequest
	lockChecked(t, lockTestPackage(t), &requests, `{"problems": []}`)
	for model, field := range map[string]string{"AgentSpec": "forge_extra_deps", "ResourceSpec": "secrets"} {
		if !contains(requests[0].KnownFields[model], field) {
			t.Errorf("%s misses %s: %v", model, field, requests[0].KnownFields[model])
		}
	}
}

func TestPackWarnsWhenCoreHasNoCheck(t *testing.T) {
	var requests []specRequest
	result := lockChecked(t, lockTestPackage(t), &requests, `{"unavailable": true}`)
	if len(result.Problems) != 0 || !warned(result, "the blueprint wasn't checked") {
		t.Fatalf("problems = %v, warnings = %v", result.Problems, result.Warnings)
	}
}

func TestPackChecksAGuildWithNoPythonEnvironment(t *testing.T) {
	pkg := lockTestPackage(t)
	agents := pkg.Blueprint.Spec["agents"].([]interface{})
	pkg.Blueprint.Spec["agents"] = agents[2:]
	var requests []specRequest
	result := lockChecked(t, pkg, &requests, `{"problems": ["routes.steps[0].agent: no agent"]}`)
	if len(requests) != 1 || !requests[0].Guild || len(requests[0].Agents) != 0 || len(result.Problems) != 1 {
		t.Fatalf("requests = %+v, problems = %v", requests, result.Problems)
	}
}
