package botarena_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_before_scry_test.go — trig134 on a real engine. The bot plays
// Temple of Mystery beside an untapped Polluted Delta. With the Temple's
// "scry 1" on the stack it passed, scried, and cracked the Delta later in
// the turn, so the search's shuffle lost the scry. It now cracks the
// Delta in response (Config.FetchBeforeOwnScry, fetch_before_scry.go).

const (
	oracleDeltaArena   = "ef86989d-ce80-4e55-aece-7d11710eeffa"
	oracleTempleArena  = "7e26f0b7-20e6-46d5-8130-d98c14d6aa29"
	oracleTatyovaArena = "0715e860-3b3b-4331-9718-207973e94fee"
	oracleCobraArena   = "8ad91f64-ccab-4edc-bd54-b2ee9267d614"
)

// templeBesideDelta plays the Temple with the Delta untapped and, when
// asked, a landfall creature (Tatyova) out, or a landfall card (Lotus
// Cobra) in hand.
func templeBesideDelta(t *testing.T, tatyovaOut, cobraInHand bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedLibrary(me, "A", "B", "C", "D", "E", "F")
	effectstest.StapleLibraryCard(me, "Watery Grave", "Land — Island Swamp")
	effectstest.PushCatalogPermanent(g, me.ID, "Polluted Delta", "Land", oracleDeltaArena, false)
	if tatyovaOut {
		effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", oracleTatyovaArena, false)
	}
	if cobraInHand {
		effectstest.B13HandCard(me, "Lotus Cobra", "Creature — Snake", oracleCobraArena)
		for i := range me.Hand.Cards {
			me.Hand.Cards[i].KnownBy = map[uuid.UUID]bool{me.ID: true}
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	effectstest.B13PlayAs(t, g, g.Turn.ActiveSeat, "Temple of Mystery", "Land", oracleTempleArena)
	return g, me
}

// botMove is the policy's move for me on g, the Temple's scry still on
// the stack. A trigger-order prompt is answered with the policy's order
// first.
func scryWindowMove(t *testing.T, g *game.Game, me *game.Player, cfg heuristic.Config) legal.Move {
	t.Helper()
	pol := heuristic.NewWithConfig(cfg)
	for range 4 {
		view := protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String())
		in := aiseat.Input{View: view, Seat: me.ID}
		moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
		in.Moves = moves
		d, err := pol.Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		if d.Index < 0 || d.Index >= len(moves) {
			t.Fatalf("no move: %s", d.Reason)
		}
		m := moves[d.Index]
		if m.Kind != legal.KindChoice {
			if len(view.StackItems) == 0 {
				t.Fatal("the Temple's scry is not on the stack")
			}
			return m
		}
		if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: me.ID, Caller: me.ID, Params: m.Params}); err != nil {
			t.Fatalf("answer %s: %v", m.Label, err)
		}
	}
	t.Fatal("the bot never got priority over the scry")
	return legal.Move{}
}

func cracksDelta(m legal.Move) bool {
	return m.Kind == legal.KindActivate && len(m.Label) > len("Polluted Delta") && m.Label[:len("Polluted Delta")] == "Polluted Delta"
}

func TestBotCracksAFetchInResponseToItsOwnScry(t *testing.T) {
	for _, tatyova := range []bool{false, true} {
		g, me := templeBesideDelta(t, tatyova, false)
		if m := scryWindowMove(t, g, me, heuristic.DefaultConfig()); !cracksDelta(m) {
			t.Errorf("Tatyova out %v: the bot chose %s %q over the scry; want the Delta cracked first", tatyova, m.Kind, m.Label)
		}
	}
	off := heuristic.DefaultConfig()
	off.FetchBeforeOwnScry = false
	g, me := templeBesideDelta(t, false, false)
	if m := scryWindowMove(t, g, me, off); cracksDelta(m) {
		t.Error("with FetchBeforeOwnScry off the bot still cracks the Delta; the switch is not what does it")
	}
}

// A landfall card in hand keeps the fetch for its trigger.
func TestBotKeepsTheFetchForALandfallCardInHand(t *testing.T) {
	g, me := templeBesideDelta(t, false, true)
	if m := scryWindowMove(t, g, me, heuristic.DefaultConfig()); cracksDelta(m) {
		t.Errorf("the bot cracked the Delta with Lotus Cobra in hand: %q", m.Label)
	}
}
