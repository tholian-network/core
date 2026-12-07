package recon

import "tholian-core/matchers"

type ExportCredentials struct {
	System string              `json:"system"`
	Query  matchers.Credential `json:"query"`
}
