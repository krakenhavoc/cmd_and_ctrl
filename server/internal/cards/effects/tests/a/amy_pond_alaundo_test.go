package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 702.62b: a suspended card has suspend. A card Alaundo the Seer exiled with
// time counters doesn't, so Amy Pond can't choose it.
func TestAmyPondLeavesACardAlaundoExiledAlone(t *testing.T) {
	for _, tc := range []struct {
		name    string
		suspend bool
		want    int
	}{{"exiled by Alaundo", false, 6}, {"suspended", true, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[0], g.Seats[1]
			alaundo := effectstest.PushCatalogPermanent(g, me.ID, "Alaundo the Seer", "Legendary Creature — Human Wizard",
				"1e048c15-50d6-4313-880a-e04348952a51", false)
			amy := effectstest.B12Push(g, me.ID, "Amy Pond", "Legendary Creature — Human", "aa7d3e99-fc14-4f62-bf00-c0428c11e4f2", 2, 2)
			g.WithWriteLock(func() { me.Hand.Cards = nil })
			card := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: card, Name: "Big Beast", TypeLine: "Creature — Beast", ManaCost: "{4}{G}{G}",
				Layout: "normal", Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
			effectstest.Pr7Activate(t, g, me.ID, alaundo, 0, game.ActivateAbilityParams{})
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerChooseCards(t, g, me.ID, card)
			counters := func() int {
				for _, c := range g.Exile.Cards {
					if c.InstanceID == card {
						return c.Counters[game.CounterTime]
					}
				}
				return -1
			}
			if counters() != 6 {
				t.Fatalf("setup: %d time counters after Alaundo, want 6", counters())
			}
			if tc.suspend {
				g.WithWriteLock(func() {
					for i := range g.Exile.Cards {
						g.Exile.Cards[i].SuspendGranted = true
					}
				})
			}
			life := opp.Life
			effectstest.DeclareAttack(t, g, opp.ID, amy)
			effectstest.AdvanceTo(t, g, game.StepCombatDamage)
			effectstest.PassPriorityAroundTable(t, g)
			if opp.Life != life-2 {
				t.Fatalf("setup: Amy Pond dealt %d, want 2", life-opp.Life)
			}
			if got := counters(); got != tc.want {
				t.Errorf("%d time counters after Amy Pond's 2 damage, want %d", got, tc.want)
			}
		})
	}
}
