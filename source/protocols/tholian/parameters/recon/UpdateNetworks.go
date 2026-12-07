package recon

import "tholian-core/matchers"

type UpdateNetworks struct {
	System string           `json:"system"`
	Query  matchers.Network `json:"query"`
}
