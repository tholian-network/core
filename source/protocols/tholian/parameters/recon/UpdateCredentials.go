package recon

import "tholian-core/matchers"

type UpdateCredentials struct {
	System string              `json:"system"`
	Query  matchers.Credential `json:"query"`
}
