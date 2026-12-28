package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attach_after_entry_prompt_test.go — "put it onto the battlefield, then attach
// it" attaches as a keyed continuation, after any question the entry asks. Two
// enters-tapped effects ask one (CR 616.1), and the continuation still knows
// the creature and the source it was asked about.

// answerEntryOrder answers the entry's order question and resolves the rest.
func answerEntryOrder(t *testing.T, g *game.Game, equipment uuid.UUID) {
	t.Helper()
	c := effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder)
	if c == nil {
		t.Fatal("setup: the Equipment's entry asked nothing")
	}
	if g.Battlefield.Contains(equipment) {
		t.Fatal("setup: the Equipment entered before the question was answered")
	}
	if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestSwordOfTheMeekAttachesAfterTheEntryAsksAQuestion(t *testing.T) {
	for _, asks := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		sword := effectstest.GraveyardCardOf(g, me, "Sword of the Meek", "Artifact — Equipment", "{2}", effectstest.RprB13MeekOracle)
		mouse := game.Card{InstanceID: uuid.New(), Name: "Mouse", TypeLine: "Creature — Mouse", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(mouse)
		if err := g.CastSpell(me.ID, mouse.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if asks {
			effectstest.Pe2EntersTapped(g, g.Seats[1].ID)
		}
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if asks {
			answerEntryOrder(t, g, sword)
		}
		if !g.Battlefield.Contains(sword) || !effectstest.AttachedTo(t, g, sword, mouse.InstanceID) {
			t.Errorf("asks %v: the Sword is on the battlefield %v and not on the Mouse", asks, g.Battlefield.Contains(sword))
		}
	}
}

func TestInvincibleIronManAttachesAfterTheEntryAsksAQuestion(t *testing.T) {
	for _, asks := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		tony := game.Card{InstanceID: uuid.New(), OracleID: "4a46ea59-6c5d-4bed-9951-b5590f9a1bdb", Layout: game.LayoutTransform, Owner: me.ID, Controller: me.ID,
			Faces: []game.Face{
				{Name: "Tony Stark", TypeLine: "Legendary Creature — Human Artificer Hero", ManaCost: "{1}{U}", Colors: []string{"U"}, Power: 1, Toughness: 3},
				{Name: "The Invincible Iron Man", TypeLine: "Legendary Artifact Creature — Human Hero", Colors: []string{"U", "R"}, Power: 4, Toughness: 5},
			}}
		tony.SetFace(1)
		ironMan := effectstest.PushBattlefieldCardWithTimestamp(g, tony)
		blade := game.Card{InstanceID: uuid.New(), Name: "Test Blade", TypeLine: "Artifact — Equipment", Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(blade)
		if asks {
			effectstest.Pe2EntersTapped(g, g.Seats[1].ID)
		}
		effectstest.AdvanceTo(t, g, game.StepBeginCombat)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerChooseCards(t, g, me.ID, blade.InstanceID)
		if asks {
			answerEntryOrder(t, g, blade.InstanceID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(blade.InstanceID) || !effectstest.AttachedTo(t, g, blade.InstanceID, ironMan) {
			t.Errorf("asks %v: the Equipment is on the battlefield %v and not on The Invincible Iron Man", asks, g.Battlefield.Contains(blade.InstanceID))
		}
	}
}
