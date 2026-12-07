package watchtower

import "tholian-core/protocols/tholian/permissions"

type ListSystems struct {
	Limit   int                 `json:"limit,omitempty"`
	Offset  int                 `json:"offset,omitempty"`
	Session permissions.Session `json:"session"`
}
