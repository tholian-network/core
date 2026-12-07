package recon

import "tholian-core/matchers"

type ExportProviders struct {
	System string            `json:"system"`
	Query  matchers.Provider `json:"query"`
}
