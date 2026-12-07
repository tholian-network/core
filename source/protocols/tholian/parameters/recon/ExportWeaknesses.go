package recon

import "tholian-core/matchers"

type ExportWeaknesses struct {
	System string            `json:"system"`
	Query  matchers.Weakness `json:"query"`
}
