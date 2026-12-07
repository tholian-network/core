package watchtower

import "tholian-core/protocols/tholian/permissions"

type ConnectSystem struct {
	System  string              `json:"system"`
	Request permissions.Request `json:"request"`
	Session permissions.Session `json:"session"`
}
