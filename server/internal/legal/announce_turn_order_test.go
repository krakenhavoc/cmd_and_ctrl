package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7468: while the active player still has a trigger's target to choose,
// the next player's own target prompt is on neither the wire nor their
// move list. The active player's answer brings it up.
func TestAWaitingTargetPromptIsNotOffered(t *testing.T) {
	const oracle = "test-7468-poke"
	prev := game.CatalogTriggers
	game.CatalogTriggers = func(id string) []game.TriggeredAbility {
		if id != oracle {
			return nil
		}
		return []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventCast},
			AppliesTo: func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
			Targets:   &game.TargetSpec{Mode: "player", Label: "target player", Players: true, Min: 1, Max: 1},
			Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, "Poke — target player")
				item.Effect = func(*game.Game, *game.StackItem) error { return nil }
				return item
			},
		}}
	}
	t.Cleanup(func() { game.CatalogTriggers = prev })

	g := newTable(t)
	me, next := g.Seats[0], g.Seats[1]
	advanceTo(t, g, game.StepPrecombatMain)
	// The next player's source is first on the battlefield, so its prompt
	// is first in the queue.
	for _, p := range []*game.Player{next, me} {
		c := creature("Poker", "{R}", 1, 1)
		c.OracleID = oracle
		battlefieldCard(g, p, c)
	}
	if err := g.CastSpell(me.ID, handCard(me, game.Card{Name: "Shock", TypeLine: "Instant"}), game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}

	choosers := func() []string {
		var out []string
		for _, c := range protocol.ViewOfGame(g).PendingChoices {
			out = append(out, c.Chooser)
		}
		return out
	}
	if got := choosers(); len(got) != 1 || got[0] != me.ID.String() {
		t.Fatalf("prompts on the wire are for %v, want only the active player %s", got, me.ID)
	}
	if tt := protocol.FilterViewFor(protocol.ViewOfGame(g), next.ID.String()).TriggerTurns; tt == nil ||
		tt.Choosing != me.ID.String() || len(tt.Waiting) != 1 || tt.Waiting[0] != next.ID.String() {
		t.Errorf("trigger turns = %+v, want the active player choosing and the next one waiting", tt)
	}
	if moves := legal.EnumerateFor(g, next.ID); len(moves) != 0 {
		t.Errorf("the waiting player is offered %v", labels(moves))
	}
	if len(legal.EnumerateFor(g, me.ID)) == 0 {
		t.Fatal("the active player is offered nothing")
	}

	var mine uuid.UUID
	for _, c := range g.PendingChoices {
		if c.Chooser == me.ID {
			mine = c.ID
		}
	}
	if err := g.ResolvePickTarget(mine, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: next.ID}); err != nil {
		t.Fatalf("the active player's answer: %v", err)
	}
	if got := choosers(); len(got) != 1 || got[0] != next.ID.String() {
		t.Errorf("prompts on the wire are for %v, want only the next player %s", got, next.ID)
	}
	if tt := protocol.ViewOfGame(g).TriggerTurns; tt != nil {
		t.Errorf("trigger turns = %+v with nobody waiting", tt)
	}
	if len(legal.EnumerateFor(g, next.ID)) == 0 {
		t.Error("the next player is still offered nothing")
	}
}
