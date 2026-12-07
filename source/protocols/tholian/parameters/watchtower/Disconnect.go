package watchtower

import "tholian-core/protocols/tholian/permissions"

type Disconnect struct {
	Session permissions.Session `json:"session"`
}
