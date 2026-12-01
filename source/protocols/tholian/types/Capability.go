package types

type Capability string

func (capability Capability) String() string {
	return string(capability)
}
