package recon

import "tholian-core/matchers"

type ExportDistributions struct {
	System string                `json:"system"`
	Query  matchers.Distribution `json:"query"`
}
