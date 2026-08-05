package openrtb_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	. "github.com/adster-tech/openrtb/v3"
)

func TestImpression(t *testing.T) {
	var subject *Impression
	if err := fixture("impression", &subject); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	exp := &Impression{
		ID: "1",
		Banner: &Banner{
			Width:  300,
			Height: 250,
		},
		BidFloor: 0.03,
		PMP: &PMP{
			Private: 1,
			Deals: []Deal{
				{
					ID:          "DX-1985-010A",
					BidFloor:    2.5,
					AuctionType: 2,
				},
			},
		},
	}
	if got := subject; !reflect.DeepEqual(exp, got) {
		t.Errorf("expected %+v, got %+v", exp, got)
	}
}

func TestImpression_Metric(t *testing.T) {
	var subject *Impression
	if err := fixture("impression_metric", &subject); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	exp := []Metric{
		{Type: "viewability", Value: 0.85, Vendor: "MOAT"},
		{Type: "session_depth", Value: 3, Vendor: "EXCHANGE", Ext: json.RawMessage(`{"window":"7d"}`)},
	}
	if got := subject.Metric; !reflect.DeepEqual(exp, got) {
		t.Errorf("expected %+v, got %+v", exp, got)
	}
}

// Metrics must survive a marshal/unmarshal cycle: the auction relays the
// request to downstream bidders by re-encoding it, so a lossy round trip
// would silently strip viewability before it ever reaches a partner.
func TestImpression_MetricRoundTrip(t *testing.T) {
	var subject *Impression
	if err := fixture("impression_metric", &subject); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	blob, err := json.Marshal(subject)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	var decoded *Impression
	if err := json.Unmarshal(blob, &decoded); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if exp, got := subject.Metric, decoded.Metric; !reflect.DeepEqual(exp, got) {
		t.Errorf("expected %+v, got %+v", exp, got)
	}
}

// An impression without metrics must not emit a "metric" key at all.
func TestImpression_MetricOmitted(t *testing.T) {
	blob, err := json.Marshal(&Impression{ID: "1"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := string(blob); strings.Contains(got, "metric") {
		t.Errorf("expected no metric key, got %v", got)
	}
}

func TestImpression_Validate(t *testing.T) {
	subject := &Impression{}
	if exp, got := ErrInvalidImpNoID, subject.Validate(); !errors.Is(exp, got) {
		t.Fatalf("expected %v, got %v", exp, got)
	}
	subject = &Impression{ID: "IMPID", Banner: &Banner{}, Video: &Video{}}
	if exp, got := ErrInvalidImpMultiAssets, subject.Validate(); !errors.Is(exp, got) {
		t.Fatalf("expected %v, got %v", exp, got)
	}
}
