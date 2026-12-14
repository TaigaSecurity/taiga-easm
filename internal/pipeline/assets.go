package pipeline

import "strings"

type Kind string

const (
	KindDomain    Kind = "domain"
	KindSubdomain Kind = "subdomain"
	KindIP        Kind = "ip"
	KindPort      Kind = "port"
	KindService   Kind = "service"
)

type Asset struct {
	Kind   Kind
	Key    string
	Value  string
	Parent string
	Data   map[string]any
}

func NewAsset(kind Kind, value, parent string) Asset {
	v := strings.ToLower(strings.TrimSpace(value))
	return Asset{
		Kind:   kind,
		Value:  v,
		Key:    string(kind) + ":" + v,
		Parent: parent,
		Data:   map[string]any{},
	}
}
