package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// double_counter_row_test.go is #8442 (Config.PriceDoubleCounterRows): an
// activated row that doubles the counters on its target is priced by what
// the doubling adds there.

const (
	vorelRow  = "{G}{U}, {T}: Double the number of each kind of counter on target artifact, creature, or land"
	vorelFoe  = "Vorel of the Hull Clade: " + vorelRow + " targeting Demolisher Spawn"
	vorelOwn  = "Vorel of the Hull Clade: " + vorelRow + " targeting Hakbal of the Surging Soul"
	vorelBare = "Vorel of the Hull Clade: " + vorelRow + " targeting Carrion Grub"
)

// vorelBoard is judged89's seed 8909207, round 14, cut down: the bot's
// untapped Vorel and Hakbal with hakbal +1/+1 counters; heuristic3's
// Demolisher Spawn (7/7, two finality counters) and Carrion Grub (2/5, no
// counters).
func vorelBoard(t *testing.T, hakbal int) aiseat.Input {
	t.Helper()
	vorel := creature(cardID(5), 0, "Vorel of the Hull Clade", 1, 4, withCost("{1}{G}{U}"))
	vorel.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: vorelRow, ManaCost: "{G}{U}", TapCost: true}}
	own := creature(cardID(6), 0, "Hakbal of the Surging Soul", 3+hakbal, 3+hakbal, withCost("{2}{G}{U}"))
	own.Counters = map[string]int{"+1/+1": hakbal}
	spawn := creature(cardID(7), 3, "Demolisher Spawn", 7, 7, keywords("trample", "haste"), withCost("{5}{B}{B}"))
	spawn.Counters = map[string]int{"finality": 2}
	grub := creature(cardID(8), 3, "Carrion Grub", 2, 5, keywords("trample"), withCost("{3}{B}"))
	bf := append(manaLands(4, 0, 100), vorel, own, spawn, grub)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(19)), newSeat(1, withEliminated()), newSeat(2, withEliminated()), newSeat(3, withLife(5))},
		withBattlefield(bf...), withTurn(14, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	cost := &legal.MoveCost{Mana: "{G}{U}"}
	return input(0, v, passMove(0),
		activateMove(t, 0, cardID(5), vorelFoe, cost, cardTarget(cardID(7))),
		activateMove(t, 0, cardID(5), vorelOwn, cost, cardTarget(cardID(6))),
		activateMove(t, 0, cardID(5), vorelBare, cost, cardTarget(cardID(8))))
}

func noDoubleCounterRows(c *heuristic.Config) { c.PriceDoubleCounterRows = false }

// Off, the opposing 7/7 is the best pick by its size. On, doubling its
// finality counters is a loss, the bare Grub gains nothing, and Hakbal's
// three +1/+1 counters are the pick.
func TestACounterDoublingRowGoesWhereTheCountersHelp(t *testing.T) {
	in := vorelBoard(t, 3)
	if foe, own := castPrice(t, in, vorelFoe, noDoubleCounterRows), castPrice(t, in, vorelOwn, noDoubleCounterRows); foe <= own {
		t.Errorf("with the switch off the opposing Spawn is priced %.2f and Hakbal %.2f; the test no longer shows the difference", foe, own)
	}
	foe, own, bare := castPrice(t, in, vorelFoe, nil), castPrice(t, in, vorelOwn, nil), castPrice(t, in, vorelBare, nil)
	if foe >= bare || bare >= own {
		t.Errorf("Vorel at the Spawn %.2f, at the bare Grub %.2f, at Hakbal %.2f; want Spawn < Grub < Hakbal", foe, bare, own)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == vorelFoe || got == vorelBare {
		t.Errorf("the heuristic chose %q", got)
	}
}
