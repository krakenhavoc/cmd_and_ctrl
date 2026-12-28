package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestAnjeFalkenrathUntapsForMadnessFalkenrathGorgerGives(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		untaps         bool
	}{
		{"Test Vampire", "Creature — Vampire", true},
		{"Test Bear", "Creature — Bear", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[0]
			effectstest.PushCatalogPermanent(g, me.ID, "Falkenrath Gorger", "Creature — Vampire Berserker",
				"26aba6fa-830f-4a7f-8618-488d8e00215a", false)
			anje := effectstest.PushCatalogPermanent(g, me.ID, "Anje Falkenrath", "Legendary Creature — Vampire",
				"4dab6a96-4376-4aea-983d-406167993214", false)
			card := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: card, Name: tc.name, TypeLine: tc.typeLine, ManaCost: "{1}{B}",
				Layout: "normal", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
				KnownBy: map[uuid.UUID]bool{me.ID: true}})
			effectstest.Pr7Activate(t, g, me.ID, anje, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}})
			for i := 0; i < 8; i++ {
				switch {
				case effectstest.TriggerOrderPrompt(g) != nil:
					effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
				case effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) != nil:
					effectstest.AnswerAllMayCast(t, g, me.ID, false)
				case len(g.StackMeta) > 0:
					effectstest.PassPriorityAroundTable(t, g)
				}
			}
			if len(g.StackMeta) > 0 || !me.Graveyard.Contains(card) {
				t.Fatalf("setup: %d items left on the stack, card in graveyard %v", len(g.StackMeta), me.Graveyard.Contains(card))
			}
			if c, _ := effectstest.BattlefieldCard(g, anje); c.Tapped == tc.untaps {
				t.Errorf("Anje tapped = %v after discarding %s", c.Tapped, tc.name)
			}
		})
	}
}
