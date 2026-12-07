package watchtower

import "tholian-core/structs"

type ListSystems struct {
	Systems []structs.System `json:"systems"`
}
