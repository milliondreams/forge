package app

import "fmt"

// ChangedFieldWarnings warns, for an app's new version, of launch form changes
// that reach chats of the previous version when they update: a field that is
// gone, whose value they lose, and a required one they may have no value for,
// which the person must then enter. A chat keeps its values by field name, so
// a renamed field is both. It follows the API's update plan, where only the
// blueprint's configuration, not a field's own default, fills a required one.
func ChangedFieldWarnings(previous, next *Package) []string {
	before, after := launchForm(previous), launchForm(next)
	version := previous.Manifest.Version
	var warnings []string
	for _, field := range sortedFieldNames(before.properties) {
		if _, kept := after.properties[field]; kept {
			continue
		}
		// A chat keeps its service when the new version has one field for
		// that app, whatever its name.
		if app := serviceApp(before.properties[field]); app != "" && len(after.serviceFields(app)) == 1 {
			continue
		}
		warnings = append(warnings, fmt.Sprintf("launch field %s of %s is gone in this version; a chat that updates loses its value, also if the field was only renamed", field, version))
	}
	for _, field := range sortedFieldNames(after.properties) {
		if app := serviceApp(after.properties[field]); app != "" {
			now, _ := next.Manifest.Requires.App(app)
			then, _ := previous.Manifest.Requires.App(app)
			if now.Required && !then.Required {
				warnings = append(warnings, fmt.Sprintf("launch field %s now needs a service of %s; a chat on %s without one can't update to this version", field, app, version))
			}
			continue
		}
		if !after.required[field] || before.required[field] {
			continue
		}
		if _, filled := after.defaults[field]; filled {
			continue
		}
		if _, had := before.properties[field]; had {
			if _, filled := before.defaults[field]; filled {
				continue
			}
		}
		warnings = append(warnings, fmt.Sprintf("launch field %s is newly required and configuration gives it no value; a chat on %s without one can't update until the person enters it", field, version))
	}
	return warnings
}

type launchFormFields struct {
	properties, defaults map[string]interface{}
	required             map[string]bool
}

func launchForm(pkg *Package) launchFormFields {
	schema, _ := pkg.Blueprint.Spec["configuration_schema"].(map[string]interface{})
	form := launchFormFields{required: map[string]bool{}}
	form.properties, _ = schema["properties"].(map[string]interface{})
	form.defaults, _ = pkg.Blueprint.Spec["configuration"].(map[string]interface{})
	for _, raw := range asList(schema["required"]) {
		if field, ok := raw.(string); ok {
			form.required[field] = true
		}
	}
	return form
}

// serviceFields names the fields that bind a service of the app.
func (f launchFormFields) serviceFields(appID string) []string {
	var fields []string
	for _, field := range sortedFieldNames(f.properties) {
		if serviceApp(f.properties[field]) == appID {
			fields = append(fields, field)
		}
	}
	return fields
}

// serviceApp is the app whose services a launch field offers, or "".
func serviceApp(raw interface{}) string {
	property, _ := raw.(map[string]interface{})
	annotation, _ := property["x-rustic-service"].(map[string]interface{})
	appID, _ := annotation["app"].(string)
	return appID
}
