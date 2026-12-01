package guard

import "tholian-core/protocols/tholian/types"

const (

	// Install Capability
	Init      types.Method = "tholian-guard.Init"
	Install   types.Method = "tholian-guard.Install"
	Uninstall types.Method = "tholian-guard.Uninstall"

	// Internal States
	Online  types.Method = "tholian-guard.Online"
	Offline types.Method = "tholian-guard.Offline"

	// Read Capability
	CollectFiles           types.Method = "tholian-guard.CollectFiles"
	CollectSystem          types.Method = "tholian-guard.CollectSystem"
	CollectVulnerabilities types.Method = "tholian-guard.CollectVulnerabilities"
	SearchFiles            types.Method = "tholian-guard.SearchFiles"
	SearchVulnerabilities  types.Method = "tholian-guard.SearchVulnerabilities"

	// Write Capability
	ExecuteProgram  types.Method = "tholian-guard.ExecuteProgram"
	ProtectService  types.Method = "tholian-guard.ProtectService"
	ProtectServices types.Method = "tholian-guard.ProtectServices"
	RemoveFiles     types.Method = "tholian-guard.RemoveFiles"
	UpdateFiles     types.Method = "tholian-guard.UpdateFiles"
	UpdatePrograms  types.Method = "tholian-guard.UpdatePrograms"
	UpdateServices  types.Method = "tholian-guard.UpdateServices"

)
