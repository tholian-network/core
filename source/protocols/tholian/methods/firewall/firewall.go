package firewall

import "tholian-core/protocols/tholian/types"

const (

	// Install Capability
	Load      types.Method = "tholian-firewall.Load"
	Init      types.Method = "tholian-firewall.Init"
	Install   types.Method = "tholian-firewall.Install"
	SelfTest  types.Method = "tholian-firewall.SelfTest"
	Uninstall types.Method = "tholian-firewall.Uninstall"

	//// Read Capability
	Check  types.Method = "tholian-firewall.Check"
	Search types.Method = "tholian-firewall.Search"
	Status types.Method = "tholian-firewall.Status"

	//// Write Capability
	Forbid            types.Method = "tholian-firewall.Forbid"
	ForbidConnection  types.Method = "tholian-firewall.ForbidConnection"
	ForbidConnections types.Method = "tholian-firewall.ForbidConnections"
	ForbidNetwork     types.Method = "tholian-firewall.ForbidNetwork"
	ForbidNetworks    types.Method = "tholian-firewall.ForbidNetworks"
	Permit            types.Method = "tholian-firewall.Permit"
	PermitConnection  types.Method = "tholian-firewall.PermitConnection"
	PermitConnections types.Method = "tholian-firewall.PermitConnections"
	PermitNetwork     types.Method = "tholian-firewall.PermitNetwork"
	PermitNetworks    types.Method = "tholian-firewall.PermitNetworks"

)
