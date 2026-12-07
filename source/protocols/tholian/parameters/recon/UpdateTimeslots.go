package recon

import "tholian-core/matchers"

type UpdateTimeslots struct {
	System string            `json:"system"`
	Query  matchers.Timeslot `json:"query"`
}
