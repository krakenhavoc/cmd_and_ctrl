package protocol

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// creature_card_name_view_test.go — #6097: a "choose a creature card
// name" prompt says so on the wire (creature_card_name) and suggests only
// the public names the card database knows as creature cards.

type viewCreatureNames []string

func (f viewCreatureNames) CreatureCardName(name string) (string, bool) {
	for _, n := range f {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func (f viewCreatureNames) SearchCreatureCardNames(string, int) []string { return nil }

func TestCreatureCardNamePromptSuggestsOnlyCreatureCardNames(t *testing.T) {
	prev := game.CreatureCardNames
	game.CreatureCardNames = viewCreatureNames{"Serra Angel"}
	t.Cleanup(func() { game.CreatureCardNames = prev })

	g := buildActiveGame(t)
	me := g.Seats[0]
	var creature, plain uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range []game.Card{
			{Name: "Serra Angel", TypeLine: "Creature — Angel"},
			{Name: "Sol Ring", TypeLine: "Artifact"},
		} {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
			g.Battlefield.PushTop(c)
		}
		creature = g.QueueCardNamePromptForEffect(game.CardNamePrompt{
			Chooser: me.ID, Source: uuid.New(), Reason: "Psychic Paper", CreatureCardName: true,
		})
		plain = g.QueueCardNamePromptForEffect(game.CardNamePrompt{
			Chooser: me.ID, Source: uuid.New(), Reason: "Pithing Needle",
		})
	})

	v := ViewOfGameFor(g, me.ID.String())
	var sawCreature, sawPlain bool
	for _, c := range v.PendingChoices {
		switch c.ID {
		case creature.String():
			sawCreature = true
			if !c.CreatureCardName {
				t.Error("the creature card name prompt does not say so")
			}
			if len(c.NameOptions) != 1 || c.NameOptions[0] != "Serra Angel" {
				t.Errorf("creature prompt suggests %v, want [Serra Angel]", c.NameOptions)
			}
		case plain.String():
			sawPlain = true
			if c.CreatureCardName {
				t.Error("a plain card name prompt says it wants a creature card name")
			}
			if !slices.Contains(c.NameOptions, "Sol Ring") {
				t.Errorf("plain prompt suggests %v, want Sol Ring among them", c.NameOptions)
			}
		}
	}
	if !sawCreature || !sawPlain {
		t.Fatalf("prompts on the view: creature %v, plain %v", sawCreature, sawPlain)
	}
}
