package recon

import "tholian-core/matchers"

type UpdateMitigations struct {
	System string              `json:"system"`
	Query  matchers.Mitigation `json:"query"`
}
