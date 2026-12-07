package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_suspend_view_test.go — S8-15 (#6479): a card in its owner's
// command zone that declares its own special action there (Commander
// Suspend) carries the row, priced with the commander tax, on its owner's
// frame and nobody else's.

func TestCommandZoneSuspendRowIsTheOwnersAndCarriesTheTax(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	const oracle = "protocol-test-commander-suspend"
	hand := game.SpecialAction{Kind: game.SpecialActionSuspend, Cost: "{B}{G}", Counters: 4, Label: "Commander Suspend 4—{B}{G}"}
	command := hand
	command.Zone = game.ZoneCommand
	command.CommanderTax = true
	installSpecialAction(t, oracle, hand, command)
	id := uuid.New()
	me.Command.PushTop(game.Card{
		InstanceID: id, Name: "Groaaaaag", TypeLine: "Legendary Creature — Ooze", OracleID: oracle,
		ManaCost: "{4}{B}{G}", Owner: me.ID, Controller: me.ID, IsCommander: true,
		// The command zone is public (CR 400.2): every seat knows it.
		KnownBy: map[uuid.UUID]bool{me.ID: true, opp.ID: true},
	})
	me.CommanderCasts[id] = 1

	row := func(viewer uuid.UUID) []SpecialActionView {
		v := FilterViewFor(ViewOfGame(g), viewer.String())
		for _, s := range v.Seats {
			if s.ID != me.ID.String() {
				continue
			}
			for _, c := range s.Command.Cards {
				if c.InstanceID == id.String() {
					return c.SpecialActions
				}
			}
		}
		t.Fatalf("viewer %s: the commander is not in the command zone view", viewer)
		return nil
	}
	mine := row(me.ID)
	if len(mine) != 1 || mine[0].Kind != string(game.SpecialActionSuspend) {
		t.Fatalf("owner's rows %+v, want one suspend row", mine)
	}
	if got := mustChargedCost(t, mine[0].ChargedCost); got != "{2}{B}{G}" {
		t.Errorf("charged cost %q, want {2}{B}{G} (one previous cast)", got)
	}
	// The command zone is public, and so is the row; only the owner may
	// take it (the engine's check, PerformSpecialAction).
	if theirs := row(opp.ID); len(theirs) != 1 {
		t.Errorf("an opponent's view of the row: %+v", theirs)
	}
	if err := g.PerformSpecialAction(opp.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{}); err == nil {
		t.Error("an opponent suspended my commander")
	}
}
