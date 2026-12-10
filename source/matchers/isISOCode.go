package matchers

import _ "embed"
import "encoding/json"
import "strings"

var iso_codes map[string][]string

//go:embed iso_codes.json
var embedded_iso_codes []byte

func init() {
	json.Unmarshal(embedded_iso_codes, &iso_codes)
}

func isISOCode(name string) bool {

	result := false

	for code, _ := range iso_codes {

		if strings.ToUpper(code) == strings.ToUpper(name) {
			result = true
			break
		}

	}

	return result

}
