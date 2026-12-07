package recon

import "tholian-core/matchers"

type UpdateVulnerabilities struct {
	System string                 `json:"system"`
	Query  matchers.Vulnerability `json:"query"`
}
