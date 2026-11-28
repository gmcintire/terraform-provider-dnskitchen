package provider

import "testing"

func TestQualifiedName(t *testing.T) {
	cases := map[string]string{
		"":    "example.com.",
		"@":   "example.com.",
		"www": "www.example.com.",
		"a.b": "a.b.example.com.",
	}
	for name, want := range cases {
		if got := qualifiedName(name, "example.com"); got != want {
			t.Errorf("qualifiedName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRelativeName(t *testing.T) {
	cases := map[string]string{
		"@":                "",
		"":                 "",
		"example.com.":     "",
		"www.example.com.": "www",
		"WWW.Example.COM.": "WWW",
		"www":              "www",
		"other.net.":       "other.net.",
	}
	for apiName, want := range cases {
		if got := relativeName(apiName, "example.com"); got != want {
			t.Errorf("relativeName(%q) = %q, want %q", apiName, got, want)
		}
	}
}

func TestSameDataIgnoresTXTQuotes(t *testing.T) {
	if !sameData("TXT", "hello world", `"hello world"`) {
		t.Fatal("unquoted and quoted TXT data should match")
	}
}

func TestSameDataKeepsQuotesForOtherTypes(t *testing.T) {
	if sameData("CAA", `0 issue letsencrypt.org`, `0 issue "letsencrypt.org"`) {
		t.Fatal("CAA data with different quoting should not match")
	}
}

func TestSameDataIgnoresCaseForHostnames(t *testing.T) {
	if !sameData("CNAME", "Target.Example.com.", "target.example.com.") {
		t.Fatal("CNAME targets differing only in case should match")
	}
}
