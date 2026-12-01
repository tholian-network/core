package matchers

import "tholian-core/types"
import "encoding/hex"
import "strings"

type Subnet struct {
	Name   string `json:"name"`
	Subnet string `json:"subnet"`
}

func NewSubnet() Subnet {

	var subnet Subnet

	subnet.Name = Any
	subnet.Subnet = Any

	return subnet

}

func ToSubnet(value string) Subnet {

	var subnet Subnet

	subnet.Name = Any
	subnet.Subnet = Any

	tmp := strings.TrimSpace(value)

	if isSubnet(tmp) == true {
		subnet.SetSubnet(tmp)
	} else if types.IsASN(tmp) == true {
		subnet.SetName(tmp)
	}

	return subnet

}

func (subnet *Subnet) Equal(value Subnet) bool {

	if subnet.Name == value.Name &&
		subnet.Subnet == value.Subnet {
		return true
	}

	return false

}

func (subnet *Subnet) IsValid() bool {

	if subnet.Name != Any && types.IsASN(subnet.Name) {
		return subnet.Subnet == Any
	} else if subnet.Subnet != Any && isSubnet(subnet.Subnet) {
		return subnet.Name == Any
	}

	return false

}

func (subnet *Subnet) Matches(name string, net string) bool {
	return subnet.MatchesName(name) && subnet.MatchesSubnet(net)
}

func (subnet *Subnet) MatchesName(value string) bool {

	if subnet.Name == value {
		return true
	} else if subnet.Name == Any {
		return true
	}

	return false

}

func (subnet *Subnet) MatchesSubnet(value string) bool {

	if subnet.Subnet != Any && value != Any {
		return containsSubnet(subnet.Subnet, value)
	} else if subnet.Subnet == Any {
		return true
	}

	return false

}

func (subnet *Subnet) SetName(value string) {

	value = strings.TrimSpace(value)

	if types.IsASN(value) {
		subnet.Name = value
		subnet.Subnet = Any
	}

}

func (subnet *Subnet) SetSubnet(value string) {

	value = strings.TrimSpace(value)

	if isSubnet(value) {
		subnet.Name = Any
		subnet.Subnet = value
	}

}

func (subnet *Subnet) Hash() string {

	hash := ""

	if types.IsASN(subnet.Name) == true {

		hash = subnet.Name

	} else if isSubnet(subnet.Subnet) == true {

		address, prefix := toSubnet(subnet.Subnet)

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
			subnet.Name,
			subnet.Subnet,
		)

	}

	return hash

}
