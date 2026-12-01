package watchtower

import "tholian-core/protocols/tholian/types"

const (

	AccessAccept types.Method = "tholian-watchtower.AccessAccept"
	AccessChange types.Method = "tholian-watchtower.AccessChange"
	AccessDeny   types.Method = "tholian-watchtower.AccessDeny"
	AccessSystem types.Method = "tholian-watchtower.AccessSystem"

	CollectReport types.Method = "tholian-watchtower.CollectReport"

	ListFindings types.Method = "tholian-watchtower.ListFindings"
	ListGrants   types.Method = "tholian-watchtower.ListGrants"
	ListReports  types.Method = "tholian-watchtower.ListReports"
	ListSystems  types.Method = "tholian-watchtower.ListSystems"

	SubscribeSystem   types.Method = "tholian-watchtower.SubscribeSystem"
	UnsubscribeSystem types.Method = "tholian-watchtower.UnsubscribeSystem"

)
