package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_guard_test.go: what the trigger-subject guard answers for
// an item whose event was about an earlier object with the creature's card.
// Nim Deathmantle's test covers a card the resolution itself returned.
func TestTheTriggerSubjectGuardOnlyRefusesANewObjectOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	source := effectstest.B12Creature(g, me.ID, "Source", "Creature — Elf", 1, 1)
	dead := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Elk", TypeLine: "Creature — Elk", Owner: me.ID, Controller: me.ID})
	now := effectstest.ObjectOf(t, g, bear).Epoch
	item := func(subject uuid.UUID, epoch int) *game.StackItem {
		return &game.StackItem{ID: uuid.New(), Kind: game.StackItemTriggered, SourceCardID: source, Controller: me.ID,
			Trigger: &game.TriggerContext{Event: game.Event{CardID: subject}, Object: &game.ObjectSnapshot{ID: subject, Epoch: epoch}}}
	}
	targeted := item(bear, now+1)
	targeted.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: bear}}
	bare := item(bear, now+1)
	bare.Trigger.Object = nil
	for _, tc := range []struct {
		name   string
		item   *game.StackItem
		target uuid.UUID
		want   bool
	}{
		{"another object now", item(bear, now+1), bear, true},
		{"the same object", item(bear, now), bear, false},
		{"a card in the graveyard", item(dead, 99), dead, false},
		{"another permanent", item(bear, now+1), source, false},
		{"also the trigger's target", targeted, bear, false},
		{"an item with no snapshot", bare, bear, false},
	} {
		ctx := effects.NewContext(g, tc.item)
		if got := ctx.IsNewTriggerSubject(tc.target); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
		if ctx.AsGroupMember().IsNewTriggerSubject(tc.target) {
			t.Errorf("%s: refused as a member of a group", tc.name)
		}
	}
}
