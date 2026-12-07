package watchtower

import "tholian-core/protocols/tholian/types"

const (

	Connect          types.Method = "tholian-watchtower.Connect"
	Disconnect       types.Method = "tholian-watchtower.Disconnect"
	ListSystems      types.Method = "tholian-watchtower.ListSystems"

	ConnectSystem    types.Method = "tholian-watchtower.ConnectSystem"
	DisconnectSystem types.Method = "tholian-watchtower.DisconnectSystem"

)
