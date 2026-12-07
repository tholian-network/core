package watchtower

import "tholian-core/protocols/tholian/permissions"

type Connect struct {
	Result  bool                `json:"result"`
	Session permissions.Session `json:"session"`
}
