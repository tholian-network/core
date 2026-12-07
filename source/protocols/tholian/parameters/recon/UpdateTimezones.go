package recon

import "tholian-core/matchers"

type UpdateTimezones struct {
	System string            `json:"system"`
	Query  matchers.Timezone `json:"query"`
}
