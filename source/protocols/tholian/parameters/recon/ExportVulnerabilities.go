package recon

import "tholian-core/matchers"

type ExportVulnerabilities struct {
	System string                 `json:"system"`
	Query  matchers.Vulnerability `json:"query"`
}
