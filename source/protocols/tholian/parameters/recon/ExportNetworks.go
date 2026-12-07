package recon

import "tholian-core/matchers"

type ExportNetworks struct {
	System string           `json:"system"`
	Query  matchers.Network `json:"query"`
}
