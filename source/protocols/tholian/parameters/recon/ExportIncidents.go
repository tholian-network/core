package recon

import "tholian-core/matchers"

type ExportIncidents struct {
	System string            `json:"system"`
	Query  matchers.Incident `json:"query"`
}
