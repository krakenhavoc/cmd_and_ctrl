package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// putAskCases are the cards that put a card onto the battlefield from
// somewhere other than a graveyard (or put themselves back) and then go on
// with it.
var putAskCases = []returnedAskCase{
	{
		name: "Killer Instinct",
		start: func(r *returnedAsk) {
			r.source("Killer Instinct", "Enchantment")
			r.me.Library.PushTop(r.newCard(r.me))
			effectstest.AdvanceToUpkeepOf(r.t, r.g, r.opp.Seat)
			effectstest.AdvanceToUpkeepOf(r.t, r.g, r.me.Seat)
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantAtEndStep(game.ZoneGraveyard)
		},
	},
	{
		name: "Hellkite Courser",
		start: func(r *returnedAsk) {
			c := r.newCard(r.me)
			c.IsCommander = true
			r.me.Command.PushTop(c)
			effectstest.CastCatalogSpell(r.t, r.g, "Hellkite Courser", "Creature — Dragon", returnedAskOracle(r.t, "Hellkite Courser"), nil)
			r.pass()
			r.pick()
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantAtEndStep(game.ZoneCommand)
		},
	},
	{
		name: "Next of Kin",
		start: func(r *returnedAsk) {
			host := effectstest.B27Push(r.g, r.me.ID, "Host", "Creature — Human", "", "{2}{G}", 2, 2, "G")
			r.other = effectstest.AuraCast(r.t, r.g, "Next of Kin", returnedAskOracle(r.t, "Next of Kin"), host)
			r.me.Hand.PushTop(r.newCard(r.me))
			effectstest.KillCreature(r.t, r.g, r.me.ID, host)
			r.pass()
			r.pick()
		},
		check: func(r *returnedAsk) {
			effectstest.AdvanceToEndStep(r.t, r.g)
			r.pass()
			if !r.g.Battlefield.Contains(r.other) {
				r.t.Fatal("the Aura did not return at the end step")
			}
			if h := effectstest.AttachmentHostOf(r.t, r.g, r.other); h.ID != r.card {
				r.t.Errorf("the Aura is attached to %v, want the creature that entered", h.ID)
			}
		},
	},
	{
		name: "Primal Surge",
		start: func(r *returnedAsk) {
			effectstest.SeedLibraryTop(r.me, "Next Card", "Instant", "{U}")
			r.me.Library.PushTop(r.newCard(r.me))
			effectstest.CastCatalogSpell(r.t, r.g, "Primal Surge", "Sorcery", returnedAskOracle(r.t, "Primal Surge"), nil)
			r.pass()
			effectstest.AnswerOptionPick(r.t, r.g, r.me.ID, 0)
		},
		check: func(r *returnedAsk) {
			for _, c := range r.g.Exile.Cards {
				if c.Name == "Next Card" {
					return
				}
			}
			r.t.Error("the process was not repeated: the next card was not exiled")
		},
	},
	{
		name: "Not Dead After All",
		start: func(r *returnedAsk) {
			r.inPlay(r.me)
			effectstest.CastCatalogSpell(r.t, r.g, "Not Dead After All", "Instant", effectstest.NotDeadOracle, effectstest.CardRefs(r.card))
			r.pass()
			effectstest.KillCreature(r.t, r.g, r.opp.ID, r.card)
			r.g.RunStateChecksForTest()
		},
		check: func(r *returnedAsk) { effectstest.WantRole(r.t, r.g, r.card, "Wicked Role") },
	},
}

// pick answers the open choose-cards prompt with the card.
func (r *returnedAsk) pick() {
	r.t.Helper()
	p := effectstest.LatestChooseCardsFor(r.g, r.me.ID)
	if p == nil {
		r.t.Fatal("no pick prompt")
	}
	if err := r.g.ResolveChooseCards(p.ID, r.me.ID, []uuid.UUID{r.card}); err != nil {
		r.t.Fatalf("pick: %v", err)
	}
}

func TestPutCardThatAsksAsItEntersStillGetsTheRest(t *testing.T) {
	for _, tc := range putAskCases {
		for _, kind := range []struct {
			name string
			asks bool
		}{{"a Clone", true}, {"a creature that asks nothing", false}} {
			t.Run(tc.name+" puts in "+kind.name, func(t *testing.T) {
				r := newReturnedAsk(t, tc, kind.asks)
				tc.start(r)
				r.settle()
				tc.check(r)
			})
		}
	}
}
