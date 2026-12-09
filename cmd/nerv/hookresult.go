package main

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
	"hop.top/kit/go/console/output"
)

// hookResult is the structured outcome of a hook mutation (`add`,
// `remove`). Rendered through the same output.Render pathway as
// status/doctor so --format json|yaml|table all hold.
type hookResult struct {
	Hook   string `table:"Hook"   json:"hook"             yaml:"hook"`
	Action string `table:"Action" json:"action"           yaml:"action"`
	Source string `table:"Source" json:"source,omitempty" yaml:"source,omitempty"`
	Purged bool   `table:"Purged" json:"purged,omitempty" yaml:"purged,omitempty"`
}

// renderResult writes v to stdout in the active --format, defaulting
// to table for humans. Mirrors the pathway status, doctor, lint, and
// install-status already use.
func renderResult(v any) error {
	format := viper.GetString("format")
	if format == "" {
		format = output.Table
	}
	return output.Render(os.Stdout, format, v)
}

// activeFormat returns the resolved --format, defaulting to table.
func activeFormat() string {
	if f := viper.GetString("format"); f != "" {
		return f
	}
	return output.Table
}

// emitResult reports a completed write. Under the table format it
// prints prose verbatim; under json/yaml it renders v as the single
// result document on stdout.
func emitResult(prose string, v any) error {
	if activeFormat() == output.Table {
		_, err := fmt.Fprint(os.Stdout, prose)
		return err
	}
	return output.Render(os.Stdout, activeFormat(), v)
}

// nameChangeResult is the outcome of a hooks/events enable|disable.
type nameChangeResult struct {
	Action  string   `json:"action"            yaml:"action"`
	Unit    string   `json:"unit"              yaml:"unit"`
	Changed []string `json:"changed"           yaml:"changed"`
	Unknown []string `json:"unknown,omitempty" yaml:"unknown,omitempty"`
}

// bindingChangeResult is the outcome of a bindings enable|disable.
type bindingChangeResult struct {
	Action  string   `json:"action"  yaml:"action"`
	Unit    string   `json:"unit"    yaml:"unit"`
	Changed []string `json:"changed" yaml:"changed"`
}

// daemonResult is the outcome of daemon start|stop|reload.
type daemonResult struct {
	Action string `json:"action"        yaml:"action"`
	State  string `json:"state"         yaml:"state"`
	PID    int    `json:"pid,omitempty" yaml:"pid,omitempty"`
}

// installAddResult is the outcome of `install add`.
type installAddResult struct {
	Installed []string `json:"installed" yaml:"installed"`
	Skipped   int      `json:"skipped"   yaml:"skipped"`
}

// createResult is the outcome of `create`.
type createResult struct {
	Hook   string   `json:"hook"   yaml:"hook"`
	Action string   `json:"action" yaml:"action"`
	Events []string `json:"events" yaml:"events"`
	Script string   `json:"script" yaml:"script"`
	YAML   string   `json:"yaml"   yaml:"yaml"`
}

// nonNil returns s, or an empty slice when s is nil, so json/yaml
// render [] instead of null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
