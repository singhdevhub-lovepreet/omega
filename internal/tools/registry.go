package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/singhdevhub-lovepreet/omega/internal/core"
)

type Registry struct {
	tools map[string]Tool // {"file_read" : Tool}, 1k tools
	order []string        // registration order, keeps tool definitions stable for prompt caching
	env   Env
}

func NewRegistry(env Env, tools ...Tool) *Registry {
	r := &Registry{
		tools: make(map[string]Tool, len(tools)),
		order: make([]string, 0, len(tools)),
		env:   env,
	}
	for _, t := range tools {
		name := t.Defination().Name
		if _, exists := r.tools[name]; !exists {
			r.order = append(r.order, name)
		}
		r.tools[name] = t
	}
	return r
}

func (r *Registry) Definations() []core.ToolDefination {
	defs := make([]core.ToolDefination, 0, len(r.order))
	for _, name := range r.order {
		defs = append(defs, r.tools[name].Defination())
	}
	return defs
}

func (r *Registry) Execute(ctx context.Context, name string, input json.RawMessage) (string, bool) {
	// "file_read", {...}. extract tool from map, execute
	t, ok := r.tools[name]
	if !ok {
		return fmt.Sprintf("Unknown tool %q", name), true
	}
	out, err := t.Execute(ctx, input, r.env)
	if err != nil {
		return err.Error(), true
	}
	return out, false
}

var _ core.ToolExecutor = (*Registry)(nil) // toolregistry
