package recon

import "tholian-core/matchers"

type UpdateWeaknesses struct {
	System string            `json:"system"`
	Query  matchers.Weakness `json:"query"`
}
