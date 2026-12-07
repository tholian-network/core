package types

import "strings"

type Capability string

func (capability Capability) IsValid() bool {
	return strings.TrimSpace(string(capability)) != ""
}

func (capability Capability) String() string {
	return string(capability)
}
