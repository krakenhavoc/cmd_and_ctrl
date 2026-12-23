package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_land_types_test.go is Config.CastNeedsLandTypes (#7442, #3615
// data49): a spell that does nothing without a land of some type is not
// cast without one.

// nonbasicTypes is what March from Velis Vel declares: CR 205.3i's land
// types other than the five basic ones.
const nonbasicTypes = "Cave Desert Gate Lair Locus Mine Planet Power-Plant Sphere Tower Town Urza's"

const castMarch = "Cast March from Velis Vel targeting Bear"

// marchOver is data49's seed 7490216 B, turn 4, cut down: the bot holds
// March from Velis Vel ({2}{U}) in its main phase with one creature, and
// controls a land of each given type line. An opponent controls a Gate,
// which is not the bot's to animate.
func marchOver(t *testing.T, typeLines ...string) aiseat.Input {
	t.Helper()
	march := spell(cardID(1), 0, "March from Velis Vel", "{2}{U}")
	march.TypeLine = "Sorcery"
	march.Purpose = &protocol.PurposeView{Answers: &[]string{"value"}, NeedsLandTypes: nonbasicTypes}
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	theirs := land(cardID(3), 1, func(c *protocol.CardView) { c.Name, c.TypeLine = "Simic Guildgate", "Land — Gate" })
	bf := []protocol.CardView{bear, theirs}
	for i, tl := range typeLines {
		bf = append(bf, namedLand(cardID(20+i), "Land", tl, tapsFor("{U}")))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(march)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, march.InstanceID, castMarch, cardTarget(bear.InstanceID)))
}

func landlessCasts() heuristic.Config {
	cfg := heuristic.DefaultConfig()
	cfg.CastNeedsLandTypes = false
	return cfg
}

// Two Islands and a Forest: no type March can name animates a land, so
// the cast is priced below passing. Off, it is cast.
func TestMarchIsNotCastWithoutANonbasicLandType(t *testing.T) {
	in := marchOver(t, "Basic Land — Island", "Basic Land — Island", "Basic Land — Forest")
	if cast, pass := priceOf(heuristic.DefaultConfig(), in); cast >= pass {
		t.Errorf("March priced %.2f with nothing to animate, want below passing (%.2f)", cast, pass)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep March", got)
	}
	if cast, pass := priceOf(landlessCasts(), in); cast <= pass {
		t.Errorf("with CastNeedsLandTypes off March priced %.2f, not above passing (%.2f); the test shows nothing", cast, pass)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(landlessCasts()), in)); got != castMarch {
		t.Errorf("with CastNeedsLandTypes off the heuristic chose %q; the test shows nothing", got)
	}
}

// What is and is not a land with a nonbasic type. With one, the cast keeps
// the price it has with the switch off.
func TestMarchReadsEachLandsTypes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lands []string
		cast  bool
	}{
		{"Urza's lands", []string{"Land — Urza's Mine", "Land — Urza's Tower", "Basic Land — Forest"}, true},
		{"one Desert", []string{"Land — Desert", "Basic Land — Island", "Basic Land — Island"}, true},
		{"a Gate that is also an Island", []string{"Land — Island Gate", "Basic Land — Island", "Basic Land — Island"}, true},
		{"a hyphenated type alone", []string{"Land — Power-Plant", "Basic Land — Island", "Basic Land — Island"}, true},
		{"nonbasic lands with basic types", []string{"Land — Forest Island", "Snow Land — Plains Island", "Land — Island"}, false},
		{"nonbasic lands with no type", []string{"Land", "Land", "Legendary Land"}, false},
		{"a land creature's creature type", []string{"Land Creature — Forest Dryad", "Basic Land — Island", "Basic Land — Island"}, false},
		{"a nonland permanent's subtype", []string{"Artifact — Tower", "Basic Land — Island", "Basic Land — Island"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := marchOver(t, tc.lands...)
			cast, pass := priceOf(heuristic.DefaultConfig(), in)
			if !tc.cast {
				if cast >= pass {
					t.Errorf("March priced %.2f, want below passing (%.2f)", cast, pass)
				}
				return
			}
			if off, _ := priceOf(landlessCasts(), in); cast != off || cast <= pass {
				t.Errorf("March priced %.2f, want the %.2f it has with the switch off, above passing (%.2f)", cast, off, pass)
			}
		})
	}
}

// A spell that declares nothing but the land type it needs keeps the price
// of one that declares nothing at all, once the bot has the land.
func TestNeedingALandTypeIsNoPrice(t *testing.T) {
	price := func(p *protocol.PurposeView) float64 {
		in := marchOver(t, "Basic Land — Island")
		in.View.Seats[0].Hand.Cards[0].Purpose = p
		cast, _ := priceOf(heuristic.DefaultConfig(), in)
		return cast
	}
	bare, needs := price(nil), price(&protocol.PurposeView{NeedsLandTypes: "Island"})
	if math.Abs(bare-needs) > 1e-9 {
		t.Errorf("a cast that needs an Island priced %.3f beside one, want the undeclared %.3f", needs, bare)
	}
}
