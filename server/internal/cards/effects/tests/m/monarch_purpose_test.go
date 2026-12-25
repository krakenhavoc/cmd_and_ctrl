package testsm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// monarch_purpose_test.go — #8104: the shared "When this enters, you
// become the monarch" row declares that it crowns its controller, so the
// bot prices the cast with the crown (aiseat/heuristic/crown_cast.go).
func TestEntersMonarchRowsDeclareTheCrown(t *testing.T) {
	for name, id := range map[string]string{
		"Court of Locthwain": "6106ba65-f07b-41ec-8b59-e052bbde5529",
		"Regal Behemoth":     "797c2b1c-c373-4735-b397-f561559c7c61",
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		found := false
		for _, tr := range spec.Triggered {
			if tr.Purpose.BecomesMonarch {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no triggered row declares BecomesMonarch", name)
		}
	}
}
