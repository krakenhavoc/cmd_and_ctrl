package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A creature that dies in response and comes back is a new object, so the
// spell that targeted it does nothing to it. My opponent's removal targets
// my Young Wolf; I sacrifice the Wolf to Viscera Seer in response and undying
// returns it with a +1/+1 counter.
func TestRemovalMissesACreatureThatDiedAndCameBack(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Murder", "938b4e2c-88d9-4637-bc00-e228920c9a78"},
		{"Swords to Plowshares", "b1544f21-7e98-461b-aed5-e748b0168c52"},
		{"Lightning Bolt", "4457ed35-7c10-48c8-9776-456485fdf070"},
	} {
		for _, restore := range []bool{false, true} {
			t.Run(tc.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				wolf := effectstest.PushDiesCreatureForTest(g, me.ID, "Young Wolf", "8b492764-10b6-4506-be11-22daa9220a91", "Creature — Wolf", 1, 1)
				seer := effectstest.PushDiesCreatureForTest(g, me.ID, "Viscera Seer", "f82a4e85-526d-4456-b700-7760043a31be", "Creature — Vampire Wizard", 1, 1)
				effectstest.CastCatalogSpell(t, g, "Filler", "Instant", "", nil)
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
				spell := uuid.New()
				opp.Hand.PushTop(game.Card{InstanceID: spell, Name: tc.name, TypeLine: "Instant", OracleID: tc.oracle,
					Owner: opp.ID, Controller: opp.ID, BaseController: opp.ID})
				if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wolf}}}); err != nil {
					t.Fatal(err)
				}
				if err := g.ActivateCatalogAbility(me.ID, seer, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{wolf}}); err != nil {
					t.Fatal(err)
				}
				if restore {
					// The record of what was targeted survives a saved game.
					back, err := effectstest.DecodeRestorePoint(t, effectstest.MustMarshal(t, g.CaptureSnapshot())).Restore()
					if err != nil {
						t.Fatal(err)
					}
					g = back
					me = g.Seats[0]
				}
				for i := 0; i < 40 && g.Stack.Size()+len(g.PendingTriggers)+len(g.PendingChoices)+len(g.StackMeta) > 0; i++ {
					if len(g.PendingChoices) > 0 {
						effectstest.AnswerScryKeepAll(t, g, me.ID)
						continue
					}
					if err := g.PassPriority(); err != nil {
						t.Fatal(err)
					}
				}
				var got *game.Card
				for i := range g.Battlefield.Cards {
					if g.Battlefield.Cards[i].InstanceID == wolf {
						got = &g.Battlefield.Cards[i]
					}
				}
				if got == nil {
					t.Fatalf("%s hit the Young Wolf that came back; it is a new object and should be untouched", tc.name)
				}
				if got.Counters["+1/+1"] != 1 || got.DamageMarked != 0 {
					t.Errorf("Young Wolf has counters %v and %d damage, want one +1/+1 counter and no damage", got.Counters, got.DamageMarked)
				}
			})
		}
	}
}
