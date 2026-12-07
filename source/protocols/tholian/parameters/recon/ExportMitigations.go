package recon

import "tholian-core/matchers"

type ExportMitigations struct {
	System string              `json:"system"`
	Query  matchers.Mitigation `json:"query"`
}
