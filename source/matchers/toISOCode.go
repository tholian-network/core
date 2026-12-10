package matchers

import "strings"

func toISOCode(name string) string {

	if strings.HasSuffix(name, "/*") == true {

		// XXX: Invalid Syntax

	} else if strings.Contains(name, "/") == true{

		for code, patterns := range iso_codes {

			for _, pattern := range patterns {

				if pattern == name {
					return code
				}

			}

		}

	} else {

		for code, patterns := range iso_codes {

			for _, pattern := range patterns {

				if strings.HasSuffix(pattern, "/" + name) == true {
					return code
				}

			}

		}

	}

	return ""

}
