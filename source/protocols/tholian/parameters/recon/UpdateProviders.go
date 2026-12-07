package recon

import "tholian-core/matchers"

type UpdateProviders struct {
	System string            `json:"system"`
	Query  matchers.Provider `json:"query"`
}
