package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_copy_engines_test.go is #9665's Config.PriceCastCopyEngines
// (cast_copy_engines.go).

func withoutCopyEngines() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceCastCopyEngines = false
	return c
}

// copyEngine is an enchantment of the bot's whose triggered row copies each
// instant or sorcery cast as pay declares.
func copyEngine(id, name string, pay protocol.CastPayoffView) protocol.CardView {
	c := spell(id, 0, name, "{3}{U}{U}{U}")
	c.TypeLine = "Enchantment"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{CastPayoff: &pay}}}
	return c
}

// engineTable is stormOrCreature without storm (Grapeshot as a plain
// 1-damage sorcery, the Bear beside it, an opponent at 3) with engines on
// the bot's battlefield and log as the turn's log.
func engineTable(t *testing.T, lands int, log []protocol.LogEvent, engines ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := stormOrCreature(t, lands, 0, creature(cardID(2), 0, "Bear", 2, 2))
	v := &in.View
	v.Battlefield.Cards = append(v.Battlefield.Cards, engines...)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	v.Log = append(v.Log, log...)
	return in
}

// sameScore is a == b up to the float noise of summing a board in another
// order.
func sameScore(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

var swarmPay = protocol.CastPayoffView{Spells: "instant_or_sorcery", Copies: 1}

// Swarm Intelligence copies the sorcery, so it is priced above the same
// cast without it, and the switch off prices the two alike.
func TestACastBesideACopyEngineIsPricedWithItsCopy(t *testing.T) {
	bare := engineTable(t, 3, nil)
	swarm := engineTable(t, 3, nil, copyEngine(cardID(800), "Swarm Intelligence", swarmPay))
	on, without := valueOfMove(t, heuristic.New(), swarm, 1), valueOfMove(t, heuristic.New(), bare, 1)
	if on <= without {
		t.Errorf("the sorcery under Swarm Intelligence scored %.2f, without it %.2f; want its copy priced", on, without)
	}
	off := heuristic.NewWithConfig(withoutCopyEngines())
	if a, b := valueOfMove(t, off, swarm, 1), valueOfMove(t, off, bare, 1); !sameScore(a, b) {
		t.Errorf("switch off: %.2f under Swarm Intelligence, %.2f without; want one price", a, b)
	}
	// Two engines copy twice.
	two := engineTable(t, 3, nil, copyEngine(cardID(800), "Swarm Intelligence", swarmPay),
		copyEngine(cardID(801), "Swarm Intelligence", swarmPay))
	if twice := valueOfMove(t, heuristic.New(), two, 1); twice <= on {
		t.Errorf("two engines scored %.2f, one %.2f; want two copies above one", twice, on)
	}
}

// The copy is an instant or sorcery's: the Bear cast beside Swarm
// Intelligence is priced as without it.
func TestACopyEngineAddsNothingToACreatureCast(t *testing.T) {
	bare := engineTable(t, 3, nil)
	swarm := engineTable(t, 3, nil, copyEngine(cardID(800), "Swarm Intelligence", swarmPay))
	if a, b := valueOfMove(t, heuristic.New(), swarm, 2), valueOfMove(t, heuristic.New(), bare, 2); !sameScore(a, b) {
		t.Errorf("the Bear scored %.2f under Swarm Intelligence, %.2f without", a, b)
	}
}

// Double Vision copies the turn's first instant or sorcery only: after
// an instant of the bot's this turn, it adds nothing.
func TestAFirstEachTurnCopyEngineIsSpentByAnEarlierCast(t *testing.T) {
	pay := protocol.CastPayoffView{Spells: "instant_or_sorcery", FirstEachTurn: true, Copies: 1}
	opt := spell(cardID(3), 0, "Opt", "{U}")
	opt.TypeLine = "Instant"
	gy := func(in aiseat.Input) aiseat.Input {
		in.View.Seats[0].Graveyard = protocol.ZoneView{Kind: "graveyard", Count: 1, Cards: []protocol.CardView{opt}}
		return in
	}
	cast := []protocol.LogEvent{{Kind: protocol.LogCast, Turn: 8, Seat: 0, CardID: opt.InstanceID}}
	bare := gy(engineTable(t, 3, cast))
	first := gy(engineTable(t, 3, nil, copyEngine(cardID(800), "Double Vision", pay)))
	second := gy(engineTable(t, 3, cast, copyEngine(cardID(800), "Double Vision", pay)))
	if f, b := valueOfMove(t, heuristic.New(), first, 1), valueOfMove(t, heuristic.New(), bare, 1); f <= b {
		t.Errorf("the turn's first sorcery under Double Vision scored %.2f, without it %.2f; want the copy priced", f, b)
	}
	if s, b := valueOfMove(t, heuristic.New(), second, 1), valueOfMove(t, heuristic.New(), bare, 1); !sameScore(s, b) {
		t.Errorf("after Opt, Double Vision's sorcery scored %.2f, without it %.2f; want no copy", s, b)
	}
}

// Thousand-Year Storm copies once for each earlier instant and sorcery of
// the bot's this turn: none adds nothing, two add more than one.
func TestThousandYearStormIsPricedByTheEarlierCasts(t *testing.T) {
	pay := protocol.CastPayoffView{Spells: "instant_or_sorcery", CopiesEarlierCasts: true}
	var cards []protocol.CardView
	var log []protocol.LogEvent
	for i := range 2 {
		c := spell(cardID(10+i), 0, "Opt", "{U}")
		c.TypeLine = "Instant"
		cards = append(cards, c)
		log = append(log, protocol.LogEvent{Kind: protocol.LogCast, Turn: 8, Seat: 0, CardID: c.InstanceID})
	}
	at := func(n int) aiseat.Input {
		in := engineTable(t, 3, log[:n], copyEngine(cardID(800), "Thousand-Year Storm", pay))
		in.View.Seats[0].Graveyard = protocol.ZoneView{Kind: "graveyard", Count: 2, Cards: cards}
		return in
	}
	p := heuristic.New()
	zero, one, two := valueOfMove(t, p, at(0), 1), valueOfMove(t, p, at(1), 1), valueOfMove(t, p, at(2), 1)
	if bare := valueOfMove(t, p, engineTable(t, 3, nil), 1); !sameScore(zero, bare) {
		t.Errorf("the turn's first sorcery under Thousand-Year Storm scored %.2f, without it %.2f; want no copy", zero, bare)
	}
	if !(zero < one && one < two) {
		t.Errorf("Thousand-Year Storm after 0, 1, 2 casts scored %.2f, %.2f, %.2f; want each above the last", zero, one, two)
	}
}

// An opponent's copy engine copies their spells, not the bot's.
func TestAnOpponentsCopyEngineAddsNothing(t *testing.T) {
	theirs := copyEngine(cardID(800), "Swarm Intelligence", swarmPay)
	theirs.Controller = seatID(1).String()
	bare := engineTable(t, 3, nil)
	in := engineTable(t, 3, nil, theirs)
	if a, b := valueOfMove(t, heuristic.New(), in, 1), valueOfMove(t, heuristic.New(), bare, 1); !sameScore(a, b) {
		t.Errorf("the sorcery scored %.2f beside an opponent's Swarm Intelligence, %.2f without", a, b)
	}
}
