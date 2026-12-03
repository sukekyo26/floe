package schema_test

import (
	"os"
	"strings"
	"testing"
)

// The formats the library checks, as *schema.json* of docs/agents/templates.md says: every format of draft
// 2020-12 but idn-email and idn-hostname, and period and semver besides; any other name checks nothing. The
// doc names each exception: a library that comes to check another set fails here, and the doc is to be mended.
func TestFormatsChecked(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("../../docs/agents/templates.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(src)
	for _, tt := range []struct {
		format, bad string
		draft2020   bool // a format of draft 2020-12
		checked     bool
	}{
		{"date", "2026-02-30", true, true},
		{"time", "10:00", true, true},
		{"date-time", "2026-02-28 10:00", true, true},
		{"duration", "P1", true, true},
		{"email", "not-a-mail", true, true},
		{"email", "山田@例.jp", true, true},
		{"idn-email", "not-a-mail", true, false},
		{"idn-email", "山田@例.jp", true, false},
		{"hostname", "-bad-", true, true},
		{"idn-hostname", "-bad-", true, false},
		{"ipv4", "999.1.1.1", true, true},
		{"ipv6", "x", true, true},
		{"uri", "example.com/x", true, true},
		{"uri-reference", "http://[x", true, true},
		{"iri", "example.com/x", true, true},
		{"iri-reference", "http://[x", true, true},
		{"uuid", "x", true, true},
		{"uri-template", "{", true, true},
		{"json-pointer", "x", true, true},
		{"relative-json-pointer", "x", true, true},
		{"regex", "[", true, true},
		{"period", "x", false, true},
		{"semver", "x.y", false, true},
		{"data", "x", false, false},
	} {
		got := validate(t, `"properties": {"v": {"type": "string", "format": "`+tt.format+`"}}`, "v: '"+tt.bad+"'\n")
		if refused := strings.Contains(got, "is not valid "+tt.format); refused != tt.checked {
			t.Errorf("format %s, %q: got %q, want it refused %v", tt.format, tt.bad, got, tt.checked)
		}
		if tt.draft2020 != tt.checked && tt.format != "data" && !strings.Contains(doc, "`"+tt.format+"`") {
			t.Errorf("docs/agents/templates.md does not name %s, an exception to the formats of draft 2020-12 floe checks", tt.format)
		}
	}
	for _, valid := range []struct{ format, value string }{{"date", "2026-02-28"}, {"date-time", "2026-02-28T10:00:00Z"}} {
		if !strings.Contains(doc, "`"+valid.value+"`") {
			t.Errorf("docs/agents/templates.md does not give %s as the value of %s it passes", valid.value, valid.format)
		}
		if got := validate(t, `"properties": {"v": {"type": "string", "format": "`+valid.format+`"}}`, "v: '"+valid.value+"'\n"); got != "" {
			t.Errorf("format %s, %q: got %q, want it passed", valid.format, valid.value, got)
		}
	}
}
