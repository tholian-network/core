package methods

import "tholian-core/protocols/tholian/types"
import methods_core "tholian-core/protocols/tholian/methods/core"
import methods_firewall "tholian-core/protocols/tholian/methods/firewall"
import methods_guard "tholian-core/protocols/tholian/methods/guard"
import methods_scout "tholian-core/protocols/tholian/methods/scout"
import methods_watchtower "tholian-core/protocols/tholian/methods/watchtower"

var all_methods = []types.Method{

	methods_core.Challenge,
	methods_core.Hello,
	methods_core.Welcome,
	methods_core.Ping,
	methods_core.Pong,

	methods_firewall.Load,
	methods_firewall.Init,
	methods_firewall.Install,
	methods_firewall.SelfTest,
	methods_firewall.Uninstall,
	methods_firewall.Check,
	methods_firewall.Search,
	methods_firewall.Status,
	methods_firewall.Forbid,
	methods_firewall.ForbidConnection,
	methods_firewall.ForbidConnections,
	methods_firewall.ForbidNetwork,
	methods_firewall.ForbidNetworks,
	methods_firewall.Permit,
	methods_firewall.PermitConnection,
	methods_firewall.PermitConnections,
	methods_firewall.PermitNetwork,
	methods_firewall.PermitNetworks,

	methods_guard.Init,
	methods_guard.Install,
	methods_guard.Uninstall,
	methods_guard.Online,
	methods_guard.Offline,
	methods_guard.CollectFiles,
	methods_guard.CollectSystem,
	methods_guard.CollectVulnerabilities,
	methods_guard.SearchFiles,
	methods_guard.SearchVulnerabilities,
	methods_guard.ExecuteProgram,
	methods_guard.ProtectService,
	methods_guard.ProtectServices,
	methods_guard.RemoveFiles,
	methods_guard.UpdateFiles,
	methods_guard.UpdatePrograms,
	methods_guard.UpdateServices,

	methods_scout.Install,
	methods_scout.Uninstall,
	methods_scout.Collect,
	methods_scout.CollectAntiques,
	methods_scout.CollectDevices,
	methods_scout.CollectDrives,
	methods_scout.CollectIncidents,
	methods_scout.CollectIncidentsSince,
	methods_scout.CollectNetworks,
	methods_scout.CollectPackages,
	methods_scout.CollectPrograms,
	methods_scout.CollectServices,
	methods_scout.CollectUpdates,
	methods_scout.CollectUsers,
	methods_scout.SearchAntiques,
	methods_scout.SearchDevices,
	methods_scout.SearchDrives,
	methods_scout.SearchIncidents,
	methods_scout.SearchNetworks,
	methods_scout.SearchPackages,
	methods_scout.SearchPrograms,
	methods_scout.SearchServices,
	methods_scout.SearchUpdates,
	methods_scout.SearchUsers,
	methods_scout.Update,
	methods_scout.UpdatePackage,
	methods_scout.UpdatePackages,

	methods_watchtower.ListFindings,
	methods_watchtower.ListGrants,
	methods_watchtower.ListReports,
	methods_watchtower.ListSystems,
	methods_watchtower.CollectReport,
	methods_watchtower.AccessAccept,
	methods_watchtower.AccessChange,
	methods_watchtower.AccessDeny,
	methods_watchtower.AccessSystem,
	methods_watchtower.SubscribeSystem,
	methods_watchtower.UnsubscribeSystem,

}

func AllMethods() []types.Method {

	result := make([]types.Method, 0)

	result = append(result, all_methods...)

	return result

}
