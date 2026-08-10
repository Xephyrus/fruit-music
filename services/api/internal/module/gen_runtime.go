package module

import (
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
)

// GenSpec describes a thin generated NetEase proxy route.
type GenSpec struct {
	Name       string
	Route      string
	Crypto     string
	CheckToken any
	Complex    bool
	URI        string
	URIBuild   func(q query.Q) string
	DataBuild  func(q query.Q) map[string]any
}

func (s GenSpec) handler() Handler {
	return func(q query.Q, cli *netease.Client) (*netease.Result, error) {
		uri := s.URI
		if s.URIBuild != nil {
			uri = s.URIBuild(q)
		}
		data := map[string]any{}
		if s.DataBuild != nil {
			data = s.DataBuild(q)
		}
		return cli.RequestMap(uri, data, s.Crypto, q, s.CheckToken)
	}
}

func specsToDefs(specs []GenSpec) []Def {
	out := make([]Def, 0, len(specs))
	for _, s := range specs {
		out = append(out, Def{Name: s.Name, Route: s.Route, Handle: s.handler()})
	}
	return out
}
