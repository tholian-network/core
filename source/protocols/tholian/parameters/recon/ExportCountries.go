package recon

import "tholian-core/matchers"

type ExportCountries struct {
	System string           `json:"system"`
	Query  matchers.Country `json:"query"`
}
