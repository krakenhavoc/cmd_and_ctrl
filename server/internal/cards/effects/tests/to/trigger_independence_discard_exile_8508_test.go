package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_discard_exile_8508_test.go — #8508 (the data113
// audit): Currency Converter's "you may exile that card from your
// graveyard" was a closure with no footprint, so a batch beside it asked
// "The game can't yet compare Currency Converter's trigger" (beside
// Ethereal Investigator's Spirit: 11310304 T4/T6, 11310904 T9). It and
// Bag of Holding's unconditional twin are now Do steps that declare
// game.FootprintExileDiscardedCard.

func TestTheDiscardExileRowsDeclareAFootprint(t *testing.T) {
	for _, name := range []string{"Currency Converter", "Bag of Holding"} {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintExileDiscardedCard {
			t.Errorf("%s: %d rows, want one row declaring %q", name, len(rows), game.FootprintExileDiscardedCard)
		}
	}
}

// t8508DrawSecondAndDiscard has me, who drew my first card of the turn
// in my draw step, draw my second and discard a card in one go: the loot
// of Currency Converter's own "{2}, {T}: draw a card, then discard a
// card", so a "second card" watcher and a discard watcher trigger into
// one batch. It settles the stack saying yes to every "you may" and
// returns the order prompts and the discarded card.
func t8508DrawSecondAndDiscard(t *testing.T, g *game.Game, me *game.Player, batch int) (orders int, discarded game.Card) {
	t.Helper()
	graveyard := me.Graveyard.Size()
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 1); err != nil {
			t.Fatalf("second draw: %v", err)
		}
		if err := g.DiscardRandomForEffect(me.ID, 1); err != nil {
			t.Fatalf("discard: %v", err)
		}
	})
	if me.Graveyard.Size() != graveyard+1 {
		t.Fatalf("graveyard %d → %d, want the discard", graveyard, me.Graveyard.Size())
	}
	if len(g.PendingTriggers) != batch {
		t.Fatalf("%d triggers in the batch, want %d", len(g.PendingTriggers), batch)
	}
	discarded = me.Graveyard.Cards[me.Graveyard.Size()-1]
	orders, _ = settleSayingYes(t, g)
	return orders, discarded
}

func t8508Board(t *testing.T, names ...string) (*game.Game, *game.Player, map[string]string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	ids := map[string]string{}
	for _, n := range names {
		typeLine := "Artifact"
		if n == "Ethereal Investigator" {
			typeLine = "Creature — Spirit Detective"
		}
		ids[n] = pushByName(t, g, me, n, typeLine).String()
	}
	effectstest.ToMain(t, g)
	settleSayingYes(t, g)
	return g, me, ids
}

// The issue's batch: Currency Converter's exile beside Ethereal
// Investigator's Spirit. Neither touches what the other does. No prompt;
// the card is exiled and the Spirit made.
func TestCurrencyConverterBesideEtherealInvestigatorDoesNotAsk(t *testing.T) {
	g, me, ids := t8508Board(t, "Currency Converter", "Ethereal Investigator")
	spirits := effectstest.CountOnBattlefield(g, "Spirit", me.ID)
	orders, card := t8508DrawSecondAndDiscard(t, g, me, 2)
	if orders != 0 {
		t.Errorf("Currency Converter beside Ethereal Investigator asked %d times, want none", orders)
	}
	if z := g.FindCardZoneForEffect(card.InstanceID); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the discarded card is in %v, want exile", z)
	}
	for _, c := range g.Exile.Cards {
		if c.InstanceID == card.InstanceID && c.ExiledWith.ID.String() != ids["Currency Converter"] {
			t.Errorf("the card is exiled with %v, want Currency Converter", c.ExiledWith.ID)
		}
	}
	if got := effectstest.CountOnBattlefield(g, "Spirit", me.ID) - spirits; got != 1 {
		t.Errorf("made %d Spirits, want 1", got)
	}
}

// Bag of Holding and Currency Converter on one discard: whichever
// resolves first takes the card and links it to its own source, so the
// order shows. It still asks.
func TestBagOfHoldingBesideCurrencyConverterStillAsks(t *testing.T) {
	g, me, _ := t8508Board(t, "Currency Converter", "Bag of Holding")
	orders, card := t8508DrawSecondAndDiscard(t, g, me, 2)
	if orders != 1 {
		t.Errorf("two exiles of one discarded card asked %d times, want 1", orders)
	}
	if z := g.FindCardZoneForEffect(card.InstanceID); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the discarded card is in %v, want exile", z)
	}
}
