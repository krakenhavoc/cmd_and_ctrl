package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signatureGuardTable is judged143's seed 14310600 shape (#10179): the
// bot (seat 0) on 11 life in its own main phase, heads-up, four lands
// untapped, with Counterspell and a 4/4 for four in hand. Seat 1 has
// its Oathbreaker (Garruk) out, four 2/2s, `lands` lands and Overrun
// (+3/+3 and trample to its team) in its command zone, refused a cast
// with `cantCast` ("" when castable). Seat 1 holds no cards, so the
// ordinary counter hold has no chance to price.
func signatureGuardTable(t *testing.T, lands int, cantCast string) aiseat.Input {
	t.Helper()
	return signatureGuardTableWith(t, 4, lands, cantCast, false)
}

// signatureGuardTableWith is signatureGuardTable with `mine` lands for
// the bot and, when ownSig, a second Counterspell as the bot's own
// castable signature spell in its command zone.
func signatureGuardTableWith(t *testing.T, mine, lands int, cantCast string, ownSig bool) aiseat.Input {
	t.Helper()
	cards := manaLands(mine, 0, 100)
	cards = append(cards, manaLands(lands, 1, 200)...)
	garruk := creature(cardID(40), 1, "Garruk Wildspeaker", 0, 0, commander())
	garruk.TypeLine = "Legendary Planeswalker — Garruk"
	garruk.Counters = map[string]int{"loyalty": 3}
	cards = append(cards, garruk)
	for i := range 4 {
		cards = append(cards, creature(cardID(50+i), 1, "Bear", 2, 2))
	}
	overrun := sorcery(cardID(41), 1, "Overrun", "{2}{G}{G}{G}",
		&protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample"}}})
	overrun.IsCommander, overrun.IsSignatureSpell, overrun.CantCast = true, true, cantCast
	body := creature(cardID(2), 0, "Ogre", 4, 4)
	body.ManaCost = "{2}{R}{R}"
	bot := newSeat(0, withHand(counterspell(cardID(1)), body), withLife(11))
	if ownSig {
		sig := counterspell(cardID(1))
		sig.IsCommander, sig.IsSignatureSpell = true, true
		sig.InstanceID = cardID(3)
		bot = newSeat(0, withHand(counterspell(cardID(1)), body), withLife(11), withCommand(sig))
	}
	v := newView(
		[]protocol.PlayerView{
			bot,
			newSeat(1, withLife(7), withCommand(overrun)),
			newSeat(2, withEliminated()),
			newSeat(3, withEliminated()),
		},
		withBattlefield(cards...), withTurn(30, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(2), "Cast Ogre"))
}

// The opponent's Overrun takes its four 2/2s from 8 to 20 trampling
// power at a bot on 11: Counterspell's mana stays open instead of the 4/4.
func TestCounterspellGuardsAgainstASignatureOverrun(t *testing.T) {
	in := signatureGuardTable(t, 5, "")
	off := heuristic.DefaultConfig()
	off.CounterGuardsSignature = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Ogre" {
		t.Fatalf("without the guard the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Counterspell") {
		t.Errorf("chose %q (%q), want Counterspell's mana held up", got, d.Reason)
	}
}

// The bot's own signature Counterspell, castable from its command zone,
// already answers the Overrun: the 4/4 is cast.
func TestSignatureGuardNotBesideTheBotsOwnSignatureCounter(t *testing.T) {
	in := signatureGuardTableWith(t, 4, 5, "", true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q, want the 4/4 cast", got)
	}
}

// Overrun refused a cast (its Oathbreaker gone, or another clause) is no
// line: the 4/4 is cast.
func TestSignatureGuardNotWhenTheSpellCantBeCast(t *testing.T) {
	in := signatureGuardTable(t, 5, "Your Oathbreaker isn't on the battlefield")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q, want the 4/4 cast", got)
	}
}

// Four lands don't pay Overrun's five: the 4/4 is cast.
func TestSignatureGuardNotWhenTheOpponentCantPay(t *testing.T) {
	in := signatureGuardTable(t, 4, "")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q, want the 4/4 cast", got)
	}
}

func TestCounterGuardsSignatureIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().CounterGuardsSignature || !heuristic.DefaultConfig().CounterGuardsSignature {
		t.Error("CounterGuardsSignature: want on in DefaultConfig and off in BaselineConfig")
	}
}
