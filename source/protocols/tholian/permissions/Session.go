package permissions

import "tholian-core/protocols/tholian/id"
import protocol_types "tholian-core/protocols/tholian/types"
import "tholian-core/types"

type SessionGrant struct {
	System       string                      `json:"system"`
	Capabilities []protocol_types.Capability `json:"capabilities"`
	Incident     string                      `json:"incident"`
	Purpose      Purpose                     `json:"purpose"`
	Scope        Scope                       `json:"scope"`
	Expires      types.Datetime              `json:"expires"`
}

type Session struct {
	ID       string           `json:"id"`
	Username string           `json:"username"`
	Grants   map[string]Grant `json:"grants"`
	Token    string           `json:"token"`
}


// TODO: Backport other properties and methods from __OLD/GrantResponse.go

