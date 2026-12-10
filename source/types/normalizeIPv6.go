package types

import "net/netip"
import "strings"

func normalizeIPv6(value string) (string, bool) {

	value = strings.TrimSpace(value)

	if strings.HasPrefix(value, "[") || strings.HasSuffix(value, "]") {

		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			value = value[1 : len(value)-1]
		} else {
			return "", false
		}

	}

	if value == "" || strings.Contains(value, ".") || strings.Contains(value, "%") {
		return "", false
	}

	address, err := netip.ParseAddr(value)

	if err != nil || address.Is6() == false {
		return "", false
	}

	return value, true

}
