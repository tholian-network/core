package recon

import "tholian-core/matchers"

type ExportTimeslots struct {
	System string            `json:"system"`
	Query  matchers.Timeslot `json:"query"`
}
