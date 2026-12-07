package watchtower

import "tholian-core/protocols/tholian/permissions"

type DisconnectSystem struct {
	System  string              `json:"system"`
	Session permissions.Session `json:"session"`
}
