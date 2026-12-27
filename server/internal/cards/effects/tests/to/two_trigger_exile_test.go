package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// two_trigger_exile_test.go covers the cards printed with two separate
// triggers ("When this enters, exile … When this leaves the battlefield,
// return the exiled card"), not one "until": the return uses the stack, and
// a card that leaves before its entry trigger resolves exiles its target for
// good, as the Oblivion Ring and Journey to Nowhere rulings say.
func TestTwoTriggerExilesReturnTheirCardOrExileItForGood(t *testing.T) {
	for _, tc := range []struct{ name, oracleID, prey string }{
		{"Oblivion Ring", "bd9b9772-f5f9-4c6b-913e-7193bea5d0a7", "Creature — Bear"},
		{"Journey to Nowhere", "2bfec482-be0d-4768-84e7-1c2c74ea1373", "Creature — Bear"},
		{"Icy Prison", "d4e2cc1a-4212-4284-9ebe-d3c40931de50", "Creature — Bear"},
		{"Leonin Relic-Warder", "8e720216-a980-4a34-8aef-62ac3ef15a6e", "Artifact Creature — Bear"},
	} {
		for _, leavesFirst := range []bool{false, true} {
			name := tc.name + " leaves later"
			if leavesFirst {
				name = tc.name + " leaves before its trigger resolves"
			}
			t.Run(name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
				bear := effectstest.B12Creature(g, opp.ID, "Their Bear", tc.prey, 2, 2)
				source := effectstest.CastHoldCreature(t, g, tc.name, "Enchantment Creature — Test", tc.oracleID, 2, 2)
				leave := func() {
					g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(source) })
					g.RunStateChecksForTest()
				}
				if leavesFirst {
					effectstest.PickCard(t, g, me.ID, bear)
					leave()
					effectstest.AssistCardSettle(t, g, me.ID, nil, true)
					if g.Battlefield.Contains(bear) || !g.Exile.Contains(bear) {
						t.Errorf("the target should be exiled for good: battlefield %v, exile %v", g.Battlefield.Contains(bear), g.Exile.Contains(bear))
					}
					return
				}
				effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetCard, ID: bear}, true)
				if !g.Exile.Contains(bear) {
					t.Fatal("the target is not exiled")
				}
				leave()
				if effectstest.NamedOnBattlefield(g, "Their Bear", opp.ID) != 0 || len(g.Stack.Cards)+len(g.StackItems) == 0 {
					t.Error("the return should be a trigger waiting on the stack")
				}
				effectstest.PassPriorityAroundTable(t, g)
				if n := effectstest.NamedOnBattlefield(g, "Their Bear", opp.ID); n != 1 {
					t.Errorf("%d Bears back under their owner's control, want 1", n)
				}
			})
		}
	}
}
