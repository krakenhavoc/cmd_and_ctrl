package game

import "testing"

// #7005: the gather asks once whether any activation cost increase
// exists before it prices a tap-only mana ability, and without one
// answers as ManaAbilityChargesManaForEffect does.
func TestManaTaxGateAnswersAsTheUngatedQuestion(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	shapes := []ManaAbilityShape{
		{TapCost: true, Produced: "{G}"},
		{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}"},
		{SacrificeCost: true, Produced: "{W|U|B|R|G}"},
	}
	src := Card{Name: "Source", TypeLine: "Artifact"}
	g.WithWriteLock(func() {
		var gate ImposedSacrificeGate
		for _, ab := range shapes {
			if got, want := g.manaAbilityChargesManaGatedLocked(p.ID, src, ab, &gate), g.ManaAbilityChargesManaForEffect(p.ID, src, ab); got != want {
				t.Errorf("%+v: gated %v, ungated %v", ab, got, want)
			}
		}
		if !gate.taxAsked || gate.taxExist {
			t.Errorf("gate asked %v, exist %v; want asked once and no tax on an empty board", gate.taxAsked, gate.taxExist)
		}
		if !(*ImposedSacrificeGate)(nil).manaTaxesExistLocked(g) {
			t.Errorf("a nil gate must answer true, so the caller asks per ability")
		}
	})
}
