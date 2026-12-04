package recon

import "tholian-core/protocols/tholian/types"

const (

	// Install Capability
	Install   types.Method = "tholian-recon.Install"
	Uninstall types.Method = "tholian-recon.Uninstall"

	// Read Capability
	Export                types.Method = "tholian-recon.Export"
	ExportCountries       types.Method = "tholian-recon.ExportCountries"
	ExportCredentials     types.Method = "tholian-recon.ExportCredentials"
	ExportDevices         types.Method = "tholian-recon.ExportDevices"
	ExportDistributions   types.Method = "tholian-recon.ExportDistributions"
	ExportIncidents       types.Method = "tholian-recon.ExportIncidents"
	ExportInternet        types.Method = "tholian-recon.ExportInternet"
	ExportMitigations     types.Method = "tholian-recon.ExportMitigations"
	ExportNetworks        types.Method = "tholian-recon.ExportNetworks"
	ExportProviders       types.Method = "tholian-recon.ExportProviders"
	ExportTimeslots       types.Method = "tholian-recon.ExportTimeslots"
	ExportTimezones       types.Method = "tholian-recon.ExportTimezones"
	ExportVulnerabilities types.Method = "tholian-recon.ExportVulnerabilities"
	ExportWeaknesses      types.Method = "tholian-recon.ExportWeaknesses"

	// Write Capability
	Update                types.Method = "tholian-recon.Update"
	UpdateCountries       types.Method = "tholian-recon.UpdateCountries"
	UpdateCredentials     types.Method = "tholian-recon.UpdateCredentials"
	UpdateDevices         types.Method = "tholian-recon.UpdateDevices"
	UpdateDistributions   types.Method = "tholian-recon.UpdateDistributions"
	UpdateIncidents       types.Method = "tholian-recon.UpdateIncidents"
	UpdateInternet        types.Method = "tholian-recon.UpdateInternet"
	UpdateMitigations     types.Method = "tholian-recon.UpdateMitigations"
	UpdateNetworks        types.Method = "tholian-recon.UpdateNetworks"
	UpdateProviders       types.Method = "tholian-recon.UpdateProviders"
	UpdateTimeslots       types.Method = "tholian-recon.UpdateTimeslots"
	UpdateTimezones       types.Method = "tholian-recon.UpdateTimezones"
	UpdateVulnerabilities types.Method = "tholian-recon.UpdateVulnerabilities"
	UpdateWeaknesses      types.Method = "tholian-recon.UpdateWeaknesses"

)
