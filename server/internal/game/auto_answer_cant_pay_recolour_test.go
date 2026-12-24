package game

import "testing"

// auto_answer_cant_pay_recolour_test.go — #7794: #6804's proof reads only
// the replacements that may raise an amount. One declared ManaNeverMore
// (a recolour, Damping Sphere's {C}) leaves one Island's count exact, so a
// {2} tax is declined; an undeclared one may double the Island, so the tax
// is still asked. The planner's wider question is unchanged.
func TestCantPayProofSkipsAReplacementThatNeverAddsMana(t *testing.T) {
	for _, neverMore := range []bool{true, false} {
		g, payer := cantPayTable(t)
		pushBattlefieldForTest(g, payer.ID, "Island", "Basic Land — Island", "")
		g.testReplacements = append(g.testReplacements, ReplacementEffect{
			Watches:       []EventKind{EventManaAdded},
			ManaNeverMore: neverMore,
			AppliesTo:     func(*ReplacementEvent, *Game, *Card) bool { return true },
			Replace:       func(ev *ReplacementEvent, _ *Game, _ *Card) error { ev.ManaColors = []string{"C"}; return nil },
			Label:         "Test Sphere",
		})
		tax := queueCantPayTax(t, g, payer.ID, "{2}")
		id, _, ok := g.NextAutoAnswer()
		if declined := ok && id == tax.ID; declined != neverMore {
			t.Errorf("ManaNeverMore = %v: declined = %v, want %v", neverMore, declined, neverMore)
		}
		var planner bool
		g.ReadSnapshot(func() { planner = g.producesManaReplacementsExistLocked() })
		if !planner {
			t.Errorf("ManaNeverMore = %v: the planner's gate no longer sees the replacement", neverMore)
		}
	}
}
