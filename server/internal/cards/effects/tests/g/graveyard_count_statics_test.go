package testsg

import (
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// graveyardCountUndeclared is the number of catalog statics whose label
// reads delirium or threshold and that do not declare their
// GraveyardCount (#9163). It may only fall: build such a static with a
// constructor that declares it (effects.DeliriumSelfPump,
// DeliriumSelfKeyword, FraThresholdSelfPT, FraThresholdSelfKeywords),
// or set it on the static, then lower this.
const graveyardCountUndeclared = 29

// TestGraveyardCountStatics holds every declared GraveyardCount to the
// ability word its label names, and pins the statics still undeclared.
func TestGraveyardCountStatics(t *testing.T) {
	var undeclared []string
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for _, st := range d.Static {
			label := strings.ToLower(st.Label)
			delirium := strings.Contains(label, "four or more card types among cards in your graveyard")
			threshold := strings.Contains(label, "seven or more cards in your graveyard")
			gc := st.GraveyardCount
			if gc.IsZero() {
				if delirium || threshold {
					undeclared = append(undeclared, spec.Name+": "+st.Label)
				}
				continue
			}
			declared++
			if gc.CardTypes != 0 && (gc.CardTypes != 4 || !delirium) || gc.Cards != 0 && (gc.Cards != 7 || !threshold) {
				t.Errorf("%s: GraveyardCount %+v disagrees with its label %q", spec.Name, gc, st.Label)
			}
		}
	}
	sort.Strings(undeclared)
	if declared == 0 {
		t.Fatal("no static declares a GraveyardCount")
	}
	if len(undeclared) > graveyardCountUndeclared {
		t.Errorf("%d delirium or threshold statics declare no GraveyardCount, more than the %d pinned:\n%s",
			len(undeclared), graveyardCountUndeclared, strings.Join(undeclared, "\n"))
	}
	if len(undeclared) < graveyardCountUndeclared {
		t.Errorf("%d undeclared, fewer than the %d pinned: lower graveyardCountUndeclared", len(undeclared), graveyardCountUndeclared)
	}
	t.Logf("%d declared, %d undeclared", declared, len(undeclared))
}
