package recon

import "tholian-core/matchers"

type UpdateDistributions struct {
	System string                `json:"system"`
	Query  matchers.Distribution `json:"query"`
}
