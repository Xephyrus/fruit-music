package module

import (
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
)

type Handler func(q query.Q, cli *netease.Client) (*netease.Result, error)

type Def struct {
	Name   string
	Route  string
	Handle Handler
}

// All returns generated defs plus any manual overrides (manual replaces same route).
func All() []Def {
	gen := GeneratedDefs()
	manual := ManualDefs()
	byRoute := map[string]Def{}
	for _, d := range gen {
		byRoute[d.Route] = d
	}
	for _, d := range manual {
		byRoute[d.Route] = d
	}
	out := make([]Def, 0, len(byRoute))
	for _, d := range byRoute {
		out = append(out, d)
	}
	return out
}
