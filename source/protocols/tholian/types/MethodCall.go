package types

import "encoding/json"

type MethodCall struct {
	Systems    []string        `json:"systems"`
	Method     Method          `json:"method"`
	Parameters json.RawMessage `json:"parameters"`
	Grant      string          `json:"grant"`
	Purpose    string          `json:"purpose"`
}
