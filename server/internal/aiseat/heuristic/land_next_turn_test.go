package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8436, judged88 T2-05 (seed 8898200, round 2): an Island out, Island,
// Forest and Plains in hand, Tezzeret's {2}{U}{U} and a four-mana rock,
// and Morska, Undersea Sleuth {G}{W}{U} in the command zone. Nothing is
// castable this turn, so every land has the plain price, and the colour
// tie-break put a second Island (two blue pips over one source) first.
// Forest or Plains now, and the other next turn, casts Morska on curve.
func TestUntappedLandDropCastsTheCommanderNextTurn(t *testing.T) {
	basic := func(id, name, colour string) protocol.CardView {
		l := land(id, 0)
		l.Name, l.TypeLine = name, "Basic Land — "+name
		l.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{" + colour + "}"}}
		l.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
		return l
	}
	island := basic(cardID(10), "Island", "U")
	forest := basic(cardID(11), "Forest", "G")
	plains := basic(cardID(12), "Plains", "W")
	tezz := creature(cardID(13), 0, "Tezzeret, Betrayer of Flesh", 0, 0, withCost("{2}{U}{U}"))
	tezz.TypeLine = "Legendary Planeswalker — Tezzeret"
	archive := creature(cardID(14), 0, "Hedron Archive", 0, 0, withCost("{4}"))
	archive.TypeLine = "Artifact"
	morska := creature(cardID(999), 0, "Morska, Undersea Sleuth", 2, 3, withCost("{G}{W}{U}"))
	morska.IsCommander = true
	view := func(commander bool) protocol.GameView {
		seat := newSeat(0, withHand(island, forest, plains, tezz, archive))
		if commander {
			seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{morska}}
		}
		return newView([]protocol.PlayerView{seat, newSeat(1)}, withTurn(5, 0, "precombat_main"), withBattlefield(basic(cardID(20), "Island", "U")))
	}
	moves := []legal.Move{passMove(0), landMove(t, 0, island.InstanceID), landMove(t, 0, forest.InstanceID), landMove(t, 0, plains.InstanceID)}
	notIsland := func(t *testing.T, p *heuristic.Policy, v protocol.GameView) string {
		t.Helper()
		d := decide(t, p, input(0, v, moves...))
		return moves[d.Index].Source.String()
	}
	if got := notIsland(t, heuristic.New(), view(true)); got != forest.InstanceID && got != plains.InstanceID {
		t.Fatalf("played %s; want the Forest or the Plains that casts Morska next turn", got)
	}
	// Without the commander, nothing next turn turns on the colour: the
	// colour tie-break chooses, as before.
	if got := notIsland(t, heuristic.New(), view(false)); got != island.InstanceID {
		t.Fatalf("with no commander played %s; want the colour tie-break's Island", got)
	}
	off := heuristic.DefaultConfig()
	off.LandDropNextTurnCasts = false
	if got := notIsland(t, heuristic.NewWithConfig(off), view(true)); got != island.InstanceID {
		t.Fatalf("switch off played %s; want develop's Island", got)
	}
}
