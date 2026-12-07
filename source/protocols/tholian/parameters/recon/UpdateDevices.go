package recon

import "tholian-core/matchers"

type UpdateDevices struct {
	System string          `json:"system"`
	Query  matchers.Device `json:"query"`
}
