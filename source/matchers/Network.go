package matchers

import "tholian-core/types"
import "encoding/hex"
import "strings"

type Network struct {
	Name     string `json:"name"`
	Registry string `json:"registry"`
	Subnet   string `json:"subnet"`
}

func NewNetwork() Network {

	var network Network

	network.Name = Any
	network.Registry = Any
	network.Subnet = Any

	return network

}

func ToNetwork(value string) Network {

	var network Network

	network.Name = Any
	network.Registry = Any
	network.Subnet = Any

	tmp := strings.TrimSpace(value)

	if isSubnet(tmp) == true {
		network.SetSubnet(tmp)
	} else if types.IsASN(tmp) == true {
		network.SetName(tmp)
	}

	return network

}

func (network *Network) Equal(value Network) bool {

	if network.Name == value.Name &&
		network.Registry == value.Registry &&
		network.Subnet == value.Subnet {
		return true
	}

	return false

}

func (network *Network) IsValid() bool {

	if network.Name != Any && types.IsASN(network.Name) == true {
		return network.Subnet == Any
	} else if network.Subnet != Any && isSubnet(network.Subnet) == true {
		return network.Name == Any
	} else if network.Registry != Any {
		return true
	}

	return false

}

func (network *Network) Matches(name string, registry string, subnet string) bool {
	return network.MatchesName(name) && network.MatchesRegistry(registry) && network.MatchesSubnet(subnet)
}

func (network *Network) MatchesName(value string) bool {

	if network.Name == value {
		return true
	} else if network.Name == Any {
		return true
	}

	return false

}

func (network *Network) MatchesRegistry(value string) bool {

	if network.Registry == value {
		return true
	} else if network.Registry == Any {
		return true
	}

	return false

}

func (network *Network) MatchesSubnet(value string) bool {

	if network.Subnet != Any && value != Any {
		return containsSubnet(network.Subnet, value)
	} else if network.Subnet == Any {
		return true
	}

	return false

}

func (network *Network) SetName(value string) {

	value = strings.TrimSpace(value)

	if types.IsASN(value) {
		network.Name = value
		network.Subnet = Any
	}

}

func (network *Network) SetRegistry(value string) {
	network.Registry = strings.TrimSpace(value)
}

func (network *Network) SetSubnet(value string) {

	value = strings.TrimSpace(value)

	if isSubnet(value) {
		network.Name = Any
		network.Subnet = value
	}

}

func (network *Network) Hash() string {

	hash := ""

	if types.IsASN(network.Name) == true {

		hash = network.Name

	} else if isSubnet(network.Subnet) == true {

		address, prefix := toSubnet(network.Subnet)

		if types.IsIPv6(address) {

			ipv6 := types.ParseIPv6(address)

			if ipv6 != nil {
				bytes := ipv6.Bytes(prefix)
				hash = hex.EncodeToString(bytes)
			}

		} else if types.IsIPv4(address) {

			ipv4 := types.ParseIPv4(address)

			if ipv4 != nil {
				bytes := ipv4.Bytes(prefix)
				hash = hex.EncodeToString(bytes)
			}

		}

	} else {

		hash = toHash(
			network.Name,
			network.Registry,
			network.Subnet,
		)

	}

	return hash

}
