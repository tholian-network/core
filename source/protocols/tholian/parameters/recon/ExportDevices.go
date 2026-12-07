package recon

import "tholian-core/matchers"

type ExportDevices struct {
	System string          `json:"system"`
	Query  matchers.Device `json:"query"`
}
