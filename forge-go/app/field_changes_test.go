package app

import (
	"encoding/json"
	"strings"
	"testing"
)

func formPackage(t *testing.T, version, schema, configuration string, apps ...AppRequirement) *Package {
	t.Helper()
	var spec map[string]interface{}
	raw := `{"configuration_schema": ` + schema + `, "configuration": ` + configuration + `}`
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatal(err)
	}
	return &Package{Manifest: Manifest{Version: version, Requires: Requires{Apps: apps}}, Blueprint: BlueprintDoc{Spec: spec}}
}

func TestChangedFieldWarnings(t *testing.T) {
	const service = `{"type": "string", "x-rustic-service": {"app": "x.research"}}`
	required := AppRequirement{ID: "x.research", Required: true}
	const old = `{"required": ["name"], "properties": {"name": {}, "tone": {}}}`
	for _, tc := range []struct {
		name           string
		previous, next *Package
		want           []string
	}{
		{"nothing changed", formPackage(t, "1.0.0", old, `{}`), formPackage(t, "1.1.0", old, `{}`), nil},
		{"renamed and required", formPackage(t, "1.0.0", old, `{}`),
			formPackage(t, "1.1.0", `{"required": ["title"], "properties": {"title": {}, "tone": {}}}`, `{}`),
			[]string{"launch field name of 1.0.0 is gone", "launch field title is newly required"}},
		{"a new required field configuration fills", formPackage(t, "1.0.0", old, `{}`),
			formPackage(t, "1.1.0", `{"required": ["name", "size"], "properties": {"name": {}, "tone": {}, "size": {}}}`, `{"size": 3}`), nil},
		{"a field's own default doesn't fill it", formPackage(t, "1.0.0", old, `{}`),
			formPackage(t, "1.1.0", `{"required": ["name", "size"], "properties": {"name": {}, "tone": {}, "size": {"default": 3}}}`, `{}`),
			[]string{"launch field size is newly required"}},
		{"an optional field becomes required", formPackage(t, "1.0.0", old, `{}`),
			formPackage(t, "1.1.0", `{"required": ["name", "tone"], "properties": {"name": {}, "tone": {}}}`, `{}`),
			[]string{"launch field tone is newly required"}},
		{"one every chat already has", formPackage(t, "1.0.0", old, `{"tone": "warm"}`),
			formPackage(t, "1.1.0", `{"required": ["name", "tone"], "properties": {"name": {}, "tone": {}}}`, `{}`), nil},
		{"a new optional field", formPackage(t, "1.0.0", old, `{}`),
			formPackage(t, "1.1.0", `{"required": ["name"], "properties": {"name": {}, "tone": {}, "size": {}}}`, `{}`), nil},
		{"a renamed service field keeps its service", formPackage(t, "1.0.0", `{"properties": {"a": `+service+`}}`, `{}`, required),
			formPackage(t, "1.1.0", `{"properties": {"b": `+service+`}}`, `{}`, required), nil},
		{"a newly required service", formPackage(t, "1.0.0", `{}`, `{}`),
			formPackage(t, "1.1.0", `{"properties": {"b": `+service+`}}`, `{}`, required),
			[]string{"launch field b now needs a service of x.research"}},
		{"an optional service becomes required", formPackage(t, "1.0.0", `{"properties": {"a": `+service+`}}`, `{}`, AppRequirement{ID: "x.research"}),
			formPackage(t, "1.1.0", `{"properties": {"a": `+service+`}}`, `{}`, required),
			[]string{"launch field a now needs a service of x.research"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ChangedFieldWarnings(tc.previous, tc.next)
			if len(got) != len(tc.want) {
				t.Fatalf("warnings = %v, want %v", got, tc.want)
			}
			for i, want := range tc.want {
				if !strings.Contains(got[i], want) {
					t.Errorf("warning %q doesn't say %q", got[i], want)
				}
			}
		})
	}
}
