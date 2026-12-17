package romaji

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func guarded(text string) (segments []string, safe string, err error) {
	segments, err = Segments(text)
	if err == nil {
		safe, err = Safe(text)
	}
	return
}
func TestPinnedProductionRomaji(t *testing.T) {
	raw, err := os.ReadFile("testdata/golden/romaji.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		References map[string]string
		Cases      []struct {
			Text, Safe, Exception string
			Segments              []string
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for name, hash := range fixture.References {
		raw, err := os.ReadFile("evidence/pykakasi/" + name)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != hash {
			t.Fatal("stale Pykakasi source", name)
		}
	}
	failures := 0
	for _, f := range fixture.Cases {
		segments, safe, err := guarded(f.Text)
		if f.Exception != "" {
			if err == nil {
				t.Errorf("%q expected Python %s", f.Text, f.Exception)
				failures++
			}
		} else if err != nil || safe != f.Safe || !reflect.DeepEqual(segments, f.Segments) {
			t.Errorf("%q Go=%q/%q err=%v Python=%q/%q", f.Text, segments, safe, err, f.Segments, f.Safe)
			failures++
		}
		if failures >= 20 {
			t.Fatal("stopped after 20 mismatches")
		}
	}
}
func TestPinnedDictionaryExport(t *testing.T) {
	raw, err := os.ReadFile("evidence/pykakasi/data-meta.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Export string `json:"export_sha256"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(compressed)
	if hex.EncodeToString(sum[:]) != meta.Export {
		t.Fatal("dictionary export hash mismatch")
	}
}

func TestSupplementaryVariationPredicateKeepsSourceQuirk(t *testing.T) {
	if variation('\U000e0100') || variation('\U000e01ef') || !variation('\ufe00') {
		t.Fatal("source variation predicate differs")
	}
}
