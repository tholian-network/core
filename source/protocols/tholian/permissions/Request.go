package permissions

import "tholian-core/protocols/tholian/capabilities"
import "tholian-core/protocols/tholian/methods"
import protocol_types "tholian-core/protocols/tholian/types"
import "tholian-core/types"

type Request struct {
	System       string                      `json:"system"`
	Capabilities []protocol_types.Capability `json:"capabilities"`
	Incident     string                      `json:"incident"`
	Purpose      Purpose                     `json:"purpose"`
	Scope        Scope                       `json:"scope"`
	Expires      types.Datetime              `json:"expires"`
}

func (request *Request) IsValid() bool {

	if request != nil {

		now := types.NewDatetime()

		if request.System != "" &&
			len(request.Capabilities) > 0 &&
			request.Purpose.IsValid() == true &&
			request.Scope.IsValid() == true &&
			request.Expires.IsAfter(now) == true {
			return true
		}

	}

	return false

}

func (request *Request) SetMethods(values []methods.Method) bool {

	mapped := make(map[protocol_types.Capability]bool)

	for _, method := range values {

		capability := GetCapability(method)

		if capability != nil {
			mapped[*capability] = true
		}

	}

	capabilities := make([]protocol_types.Capability, 0)

	for _, capability := range mapped {
		capabilities = append(capabilities, capability)
	}

	if len(capabilities) > 0 {

		request.Capabilities = capabilities

		return true

	}

	return false

}
