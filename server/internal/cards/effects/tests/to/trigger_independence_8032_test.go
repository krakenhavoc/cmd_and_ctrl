package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8032_test.go — #8032: an eminence trigger whose
// Effect is a Do keeps its footprint behind a read of its source, so
// Edgar Markov's Vampire beside City of Brass's "1 damage to you" makes
// its token with no CR 603.3b prompt.

const (
	edgarMarkov8032 = "41e2790d-49f5-4e98-b8d9-04179f47f13a"
	inalla8032      = "21bdba6e-3f9d-4ead-8212-0cbb0ce7f8cc"
)

func edgar8032(p *game.Player) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "Edgar Markov", TypeLine: "Legendary Creature — Vampire Knight",
		ManaCost: "{3}{R}{W}{B}", OracleID: edgarMarkov8032, IsCommander: true,
		Owner: p.ID, Controller: p.ID, Power: 4, Toughness: 4,
	}
}

func TestEdgarMarkovsEminenceRowDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(edgarMarkov8032)
	if len(rows) == 0 {
		t.Fatal("Edgar Markov has no catalog triggers")
	}
	fp := rows[0].Footprint
	if len(fp) != 2 || fp[0].Kind != game.FootprintCondition || fp[0].Cond != game.FootprintCondSource ||
		fp[1].Kind != game.FootprintCreateToken {
		t.Fatalf("Edgar's eminence footprint is %+v, want a source read and the token", fp)
	}
}

// Tap City of Brass for mana and cast a Vampire: City's damage and Edgar's
// token, with Edgar in the command zone and on the battlefield.
func TestEdgarMarkovBesideCityOfBrassDoesNotAsk(t *testing.T) {
	for _, onBattlefield := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		edgar := edgar8032(me)
		if onBattlefield {
			effectstest.PushCatalogPermanentWithID(g, edgar.InstanceID, me.ID, edgar.Name, edgar.TypeLine, edgarMarkov8032, false)
		} else {
			me.Command.PushTop(edgar)
		}
		for g.Turn.Step != game.StepPrecombatMain {
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatal(err)
			}
		}
		city := effectstest.PushCatalogPermanent(g, me.ID, "City of Brass", "Land", effectstest.CityOfBrassOracle, false)
		life, tokens := me.Life, vampireTokens8032(g)

		castVampirePaidByCity8032(t, g, me)
		if !effectstest.IsTapped(g, city) {
			t.Fatal("City of Brass did not pay for the Vampire")
		}
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("Edgar on the battlefield %v: asked for an order: %q", onBattlefield, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := vampireTokens8032(g) - tokens; got != 1 {
			t.Errorf("Edgar on the battlefield %v: %d Vampire tokens, want 1", onBattlefield, got)
		}
		if life-me.Life != 1 {
			t.Errorf("Edgar on the battlefield %v: City of Brass dealt %d, want 1", onBattlefield, life-me.Life)
		}
	}
}

// The intervening "if" is still checked as the item resolves: Edgar
// moved to a graveyard before the trigger resolves makes no token.
func TestEdgarMarkovsEminenceStillChecksItsZoneOnResolution(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	edgar := edgar8032(me)
	me.Command.PushTop(edgar)
	tokens := vampireTokens8032(g)
	effectstest.CastCatalogSpell(t, g, "Vampire Bat", "Creature — Vampire Bat", "", nil)
	g.WithWriteLock(func() {
		c, err := me.Command.Remove(edgar.InstanceID)
		if err != nil {
			t.Fatal(err)
		}
		me.Graveyard.PushTop(c)
	})
	effectstest.SettleWithoutPrompts(t, g)
	if got := vampireTokens8032(g) - tokens; got != 0 {
		t.Errorf("Edgar in a graveyard made %d tokens", got)
	}
}

func vampireTokens8032(g *game.Game) int {
	return len(effectstest.BattlefieldIDsNamed(g, "Vampire"))
}

// castVampirePaidByCity8032 casts a {1} Vampire with the auto-tapper, which
// has only City of Brass to tap.
func castVampirePaidByCity8032(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Vampire Bat", TypeLine: "Creature — Vampire Bat", ManaCost: "{1}",
		Owner: me.ID, Controller: me.ID, Power: 0, Toughness: 1,
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
}

// A command-zone card that does watch permanents entering from there
// keeps the prompt: Inalla's eminence row watches a Wizard entering under
// its owner, and the check doesn't read which creature enters.
func TestACommandZoneEntryWatcherStillAsksBesideEdgar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Command.PushTop(edgar8032(me))
	me.Command.PushTop(game.Card{
		InstanceID: uuid.New(), Name: "Inalla, Archmage Ritualist", TypeLine: "Legendary Creature — Human Wizard",
		OracleID: inalla8032, IsCommander: true, Owner: me.ID, Controller: me.ID, Power: 4, Toughness: 5,
	})
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PushCatalogPermanent(g, me.ID, "City of Brass", "Land", effectstest.CityOfBrassOracle, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	castVampirePaidByCity8032(t, g, me)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("Inalla in the command zone watches entries: the batch must ask")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1 (why %q)", got, ch.TriggerOrderWhy)
	}
}
