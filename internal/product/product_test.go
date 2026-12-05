package product

import (
	"encoding/json"
	"testing"
)

func TestCatalogMerged(t *testing.T) {
	if got := Count(); got != 248 {
		t.Fatalf("Count() = %d, want 248", got)
	}
}

func TestLookupKnownProducts(t *testing.T) {
	h4, ok := Lookup(16849)
	if !ok {
		t.Fatal("vendor 16849 (QCY H4) missing")
	}
	if h4.Title != "QCY H4" {
		t.Fatalf("title = %q", h4.Title)
	}
	if h4.Features.EQ == nil || h4.Features.EQ.Protocol != "bes0x20" {
		t.Fatalf("H4 EQ = %+v", h4.Features.EQ)
	}

	// One of the 49 entries missing from the older embedded catalog.
	c50, ok := Lookup(19797)
	if !ok {
		t.Fatal("vendor 19797 (Crossky C50) missing")
	}
	if c50.Title == "" || c50.ModelID == 0 {
		t.Fatalf("C50 = %+v", c50)
	}

	if _, ok := Lookup(0xFFFF); ok {
		t.Fatal("unknown vendor ID resolved")
	}
}

func TestLookupByString(t *testing.T) {
	if _, ok := LookupByString("16849"); !ok {
		t.Fatal("string lookup failed")
	}
	if _, ok := LookupByString("not-a-number"); ok {
		t.Fatal("garbage key resolved")
	}
}

func TestModelIDEncodingVariants(t *testing.T) {
	for _, raw := range []string{
		`{"vendorId":1,"title":"a","modelId":42}`,
		`{"vendorId":1,"title":"a","modelId":"42"}`,
		`{"vendorId":1,"title":"a","modelId":null}`,
		`{"vendorId":1,"title":"a"}`,
	} {
		var p Product
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("Unmarshal(%s): %v", raw, err)
		}
		if raw == `{"vendorId":1,"title":"a","modelId":42}` || raw == `{"vendorId":1,"title":"a","modelId":"42"}` {
			if p.ModelID != 42 {
				t.Fatalf("%s → modelId %d, want 42", raw, p.ModelID)
			}
		} else if p.ModelID != 0 {
			t.Fatalf("%s → modelId %d, want 0", raw, p.ModelID)
		}
	}
}
