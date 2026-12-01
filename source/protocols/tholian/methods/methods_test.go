package methods

import methods_firewall "tholian-core/protocols/tholian/methods/firewall"
import methods_guard "tholian-core/protocols/tholian/methods/guard"
import methods_scout "tholian-core/protocols/tholian/methods/scout"
import methods_watchtower "tholian-core/protocols/tholian/methods/watchtower"
import "tholian-core/protocols/tholian/types"
import "testing"

func TestMethodString(t *testing.T) {

	method := types.Method("tholian-firewall.Check")

	if method.String() != "tholian-firewall.Check" {
		t.Fatalf("unexpected string: %q", method.String())
	}

}

func TestMethodProjectAndAction(t *testing.T) {

	method := methods_firewall.ForbidNetworks

	if method.Project() != "tholian-firewall" {
		t.Fatalf("unexpected project: %q", method.Project())
	}

	if method.Action() != "ForbidNetworks" {
		t.Fatalf("unexpected action: %q", method.Action())
	}

	invalid := types.Method("firewall")

	if invalid.Project() != "" || invalid.Action() != "" {
		t.Fatal("unqualified method was split into project and action")
	}

}

func TestMethodIsValid(t *testing.T) {

	if methods_firewall.Check.IsValid() == false {
		t.Fatal("known method was rejected")
	}

	if types.Method("tholian-Nonsense").IsValid() == true {
		t.Fatal("unknown method was accepted")
	}

	if types.Method("").IsValid() == true {
		t.Fatal("empty method was accepted")
	}

}

func TestParseMethod(t *testing.T) {

	parsed, err := types.ParseMethod("tholian-firewall.ForbidNetworks")

	if err != nil {
		t.Fatal("known method was rejected")
	}

	if parsed != methods_firewall.ForbidNetworks {
		t.Fatalf("unexpected method: %q", parsed)
	}

	if parsed.Project() != "tholian-firewall" {
		t.Fatalf("unexpected project: %q", parsed.Project())
	}

	if parsed.Action() != "ForbidNetworks" {
		t.Fatalf("unexpected action: %q", parsed.Action())
	}

	if _, err := types.ParseMethod("tholian-Nonsense"); err == nil {
		t.Fatal("unknown method was accepted")
	}

}

func TestMethodWireValues(t *testing.T) {

	cases := map[types.Method]string{
		methods_firewall.Check:               "tholian-firewall.Check",
		methods_firewall.ForbidNetworks:      "tholian-firewall.ForbidNetworks",
		methods_guard.CollectVulnerabilities: "tholian-guard.CollectVulnerabilities",
		methods_guard.ExecuteProgram:         "tholian-guard.ExecuteProgram",
		methods_scout.CollectPackages:        "tholian-scout.CollectPackages",
		methods_scout.SearchPackages:         "tholian-scout.SearchPackages",
		methods_watchtower.ListReports:       "tholian-watchtower.ListReports",
		methods_watchtower.ListSystems:       "tholian-watchtower.ListSystems",
	}

	for method, expected := range cases {

		if method.String() != expected {
			t.Fatalf("method %q has wire value %q, expected %q", method.Project()+"."+method.Action(), method, expected)
		}

	}

}
