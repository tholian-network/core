package recon

import "tholian-core/matchers"

type UpdateCountries struct {
	System string           `json:"system"`
	Query  matchers.Country `json:"query"`
}
