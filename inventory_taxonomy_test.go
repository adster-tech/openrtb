package openrtb

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInventoryTaxonomy(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"1", "1"}, {"6", "6"}, {"0", "0"}, {"999", "999"}, {`"6"`, "6"}, {`"invalid"`, "0"}, {"false", "0"}, {"null", ""},
	} {
		var r BidRequest
		if err := json.Unmarshal([]byte(`{"app":{"cattax":`+tc.in+`,"content":{"cattax":1}}}`), &r); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(r.App)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"content":{"cattax":1}`) {
			t.Errorf("%s => %s", tc.in, b)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(b, &fields); err != nil || string(fields["cattax"]) != tc.want {
			t.Errorf("%s => %s", tc.in, b)
		}
	}
}
