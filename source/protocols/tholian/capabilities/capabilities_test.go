package capabilities

import "strings"
import "testing"
import "tholian-core/protocols/tholian/types"
import capabilities_firewall "tholian-core/protocols/tholian/capabilities/firewall"
import capabilities_guard "tholian-core/protocols/tholian/capabilities/guard"
import capabilities_scout "tholian-core/protocols/tholian/capabilities/scout"
import capabilities_watchtower "tholian-core/protocols/tholian/capabilities/watchtower"

func TestCapabilityString(t *testing.T) {

	if capabilities_firewall.Read.String() != "tholian-firewall.Read" {
		t.Fatalf("unexpected capability string: %q", capabilities_firewall.Read.String())
	}

	if capabilities_guard.Write.String() != "tholian-guard.Write" {
		t.Fatalf("unexpected capability string: %q", capabilities_guard.Write.String())
	}

	if capabilities_scout.Install.String() != "tholian-scout.Install" {
		t.Fatalf("unexpected capability string: %q", capabilities_scout.Install.String())
	}

}

func TestCapabilitiesAreProjectQualified(t *testing.T) {

	expected := map[types.Capability]string{
		capabilities_firewall.Install: "tholian-firewall",
		capabilities_firewall.Read:    "tholian-firewall",
		capabilities_firewall.Write:   "tholian-firewall",
		capabilities_guard.Install:    "tholian-guard",
		capabilities_guard.Read:       "tholian-guard",
		capabilities_guard.Write:      "tholian-guard",
		capabilities_scout.Install:    "tholian-scout",
		capabilities_scout.Read:       "tholian-scout",
		capabilities_scout.Write:      "tholian-scout",
		capabilities_watchtower.Read:  "tholian-watchtower",
		capabilities_watchtower.Write: "tholian-watchtower",
	}

	seen := make(map[types.Capability]bool)

	for capability, project := range expected {

		value := capability.String()

		if strings.HasPrefix(value, "tholian-") == false {
			t.Fatalf("capability %q is not project-qualified", capability)
		}

		actual, action, ok := strings.Cut(value, ".")

		if ok == false || action == "" {
			t.Fatalf("capability %q cannot be split into project and action", capability)
		}

		if actual != project {
			t.Fatalf("capability %q belongs to project %q, expected %q", capability, actual, project)
		}

		if seen[capability] == true {
			t.Fatalf("capability %q is defined more than once", capability)
		}

		seen[capability] = true

	}

}

func TestCapabilitiesAreUnique(t *testing.T) {

	all := []types.Capability{
		capabilities_firewall.Install,
		capabilities_firewall.Read,
		capabilities_firewall.Write,
		capabilities_guard.Install,
		capabilities_guard.Read,
		capabilities_guard.Write,
		capabilities_scout.Install,
		capabilities_scout.Read,
		capabilities_scout.Write,
		capabilities_watchtower.Read,
		capabilities_watchtower.Write,
	}

	seen := make(map[string]bool)

	for _, capability := range all {

		value := capability.String()

		if seen[value] == true {
			t.Fatalf("capability value %q is defined more than once", value)
		}

		seen[value] = true

	}

}
