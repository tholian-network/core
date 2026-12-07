package recon

import "tholian-core/matchers"

type ExportTimezones struct {
	System string            `json:"system"`
	Query  matchers.Timezone `json:"query"`
}
