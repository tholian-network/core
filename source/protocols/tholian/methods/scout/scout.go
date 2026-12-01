package scout

import "tholian-core/protocols/tholian/types"

const (

	// Install Capability
	Install   types.Method = "tholian-scout.Install"
	Uninstall types.Method = "tholian-scout.Uninstall"

	// // Read Capability
	Collect               types.Method = "tholian-scout.Collect"
	CollectAntiques       types.Method = "tholian-scout.CollectAntiques"
	CollectDevices        types.Method = "tholian-scout.CollectDevices"
	CollectDrives         types.Method = "tholian-scout.CollectDrives"
	CollectIncidents      types.Method = "tholian-scout.CollectIncidents"
	CollectIncidentsSince types.Method = "tholian-scout.CollectIncidentsSince"
	CollectNetworks       types.Method = "tholian-scout.CollectNetworks"
	CollectPackages       types.Method = "tholian-scout.CollectPackages"
	CollectPrograms       types.Method = "tholian-scout.CollectPrograms"
	CollectServices       types.Method = "tholian-scout.CollectServices"
	CollectUpdates        types.Method = "tholian-scout.CollectUpdates"
	CollectUsers          types.Method = "tholian-scout.CollectUsers"
	SearchAntiques        types.Method = "tholian-scout.SearchAntiques"
	SearchDevices         types.Method = "tholian-scout.SearchDevices"
	SearchDrives          types.Method = "tholian-scout.SearchDrives"
	SearchIncidents       types.Method = "tholian-scout.SearchIncidents"
	SearchNetworks        types.Method = "tholian-scout.SearchNetworks"
	SearchPackages        types.Method = "tholian-scout.SearchPackages"
	SearchPrograms        types.Method = "tholian-scout.SearchPrograms"
	SearchServices        types.Method = "tholian-scout.SearchServices"
	SearchUpdates         types.Method = "tholian-scout.SearchUpdates"
	SearchUsers           types.Method = "tholian-scout.SearchUsers"

	// // Write Capability
	Update         types.Method = "tholian-scout.Update"
	UpdatePackage  types.Method = "tholian-scout.UpdatePackage"
	UpdatePackages types.Method = "tholian-scout.UpdatePackages"

)
