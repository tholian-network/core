package recon

import "tholian-core/matchers"

type UpdateIncidents struct {
	System string            `json:"system"`
	Query  matchers.Incident `json:"query"`
}
