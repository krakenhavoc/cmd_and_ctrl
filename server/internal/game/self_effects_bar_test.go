package game

import (
	"testing"

	"github.com/google/uuid"
)

// A Good Thing (S82 S9-20): the bar on its controller's own effects reads
// the cause, and the targeting bar reads the spell's or ability's
// controller.
func TestBarsControllersEffects(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	c := &Card{InstanceID: uuid.New(), Name: "A Good Thing", TypeLine: "Enchantment", Owner: me, Controller: me}
	e := c.printedCharacteristic()
	e.BarsControllersEffects = true
	e.TargetingBars = []SourceTargetingBar{{Label: "bar", ControllersOwn: true, Spells: true, Abilities: true}}
	c.effective = &e
	g := newActiveGame(t)
	for name, tc := range map[string]struct {
		cause MoveCause
		want  bool
	}{
		"its controller's effect": {MoveCause{Kind: MoveCauseEffect, Controller: me}, true},
		"an opponent's effect":    {MoveCause{Kind: MoveCauseEffect, Controller: opp}, false},
		"its controller's cost":   {MoveCause{Kind: MoveCauseCost, Controller: me}, false},
		"a rule":                  {MoveCause{Kind: MoveCauseRule}, false},
		"no cause (nothing open)": {MoveCause{}, false},
	} {
		if got := g.barsControllersEffectLocked(tc.cause, c); got != tc.want {
			t.Errorf("%s: barred=%v, want %v", name, got, tc.want)
		}
	}
	if CanBeTargetedBy(c, ZoneBattlefield, TargetSource{Controller: me}) {
		t.Error("its controller's spell or ability may target it")
	}
	if !CanBeTargetedBy(c, ZoneBattlefield, TargetSource{Controller: opp}) {
		t.Error("an opponent's spell or ability may not target it")
	}
	plain := &Card{InstanceID: uuid.New(), Name: "Other", TypeLine: "Enchantment", Owner: me, Controller: me}
	pe := plain.printedCharacteristic()
	plain.effective = &pe
	if g.barsControllersEffectLocked(MoveCause{Kind: MoveCauseEffect, Controller: me}, plain) {
		t.Error("a permanent without the bar was barred")
	}
}
