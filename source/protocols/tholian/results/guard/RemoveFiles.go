package guard

import "tholian-core/structs"

type RemoveFiles struct {
	Files []structs.File `json:"files"`
}
