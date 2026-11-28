package provider

import "strings"

// qualifiedName turns a name relative to the zone ("" or "@" for the apex) into a
// fully qualified name with a trailing dot.
func qualifiedName(name, zone string) string {
	if name == "" || name == "@" {
		return zone + "."
	}
	return name + "." + zone + "."
}

// relativeName turns a name from the API into the form Terraform stores: "" for the
// apex, and the label part for names inside the zone. The API returns either "@",
// a relative label, or a fully qualified name.
func relativeName(apiName, zone string) string {
	lower := strings.ToLower(apiName)
	apex := strings.ToLower(zone) + "."
	switch {
	case apiName == "" || apiName == "@" || lower == apex:
		return ""
	case strings.HasSuffix(lower, "."+apex):
		return apiName[:len(apiName)-len(apex)-1]
	default:
		return apiName
	}
}

// hostnameTypes are record types whose data holds hostnames, which DNS compares
// without regard to case.
var hostnameTypes = map[string]bool{
	"CNAME": true, "NS": true, "PTR": true, "MX": true, "SRV": true, "DNAME": true,
}

// sameData reports whether two record data strings mean the same thing. The API
// stores TXT data quoted, and collapses runs of spaces.
func sameData(recordType, a, b string) bool {
	a, b = strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " ")
	recordType = strings.ToUpper(recordType)
	if recordType == "TXT" {
		a, b = unquote(a), unquote(b)
	}
	if hostnameTypes[recordType] {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
