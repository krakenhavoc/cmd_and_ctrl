package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_vast_scrier_test.go — S9-14: a creature put onto the battlefield
// attacking has its own "whenever this creature attacks" triggers trigger,
// and only those.

const (
	theVastScrierOracle    = "173d63fa-c467-4871-b2e1-6507cf3fb2c2"
	vastSkystrikeOfficerID = "862798c6-1c38-4bb9-b4a1-3ef1fcf8f7f7"
)

func vastHandCard(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	c := game.NewCard(name, p.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = typeLine, oracle, 2, 3
	p.Hand.PushTop(c)
	return c.InstanceID
}

func vastSoldierTokens(g *game.Game, owner uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.IsToken() && c.Name == "Soldier" {
			n++
		}
	}
	return n
}

func TestTheVastScrierPutsAnAttackerWhoseAttackTriggerTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scrier := effectstest.PushCatalogPermanent(g, me.ID, "The Vast Scrier", "Legendary Creature — Human Cleric", theVastScrierOracle, false)
	officer := vastHandCard(me, "Skystrike Officer", "Creature — Human Soldier", vastSkystrikeOfficerID)
	effectstest.DeclareAttack(t, g, opp.ID, scrier)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != officer {
		t.Fatalf("pick %+v, want the Soldier only", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, officer)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, officer)
	if !ok || !c.Tapped || c.AttackingTarget != opp.ID {
		t.Fatalf("officer on battlefield=%v tapped=%v attacking=%v", ok, c.Tapped, c.AttackingTarget)
	}
	if n := vastSoldierTokens(g, me.ID); n != 1 {
		t.Fatalf("%d Soldier tokens, want 1: the Officer's attack trigger did not trigger", n)
	}
	if g.PendingChoices != nil {
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoiceScry {
				t.Fatal("scried although a card was put onto the battlefield")
			}
		}
	}
}

func TestTheVastScrierScriesWhenNothingIsPut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scrier := effectstest.PushCatalogPermanent(g, me.ID, "The Vast Scrier", "Legendary Creature — Human Cleric", theVastScrierOracle, false)
	vastHandCard(me, "Bear", "Creature — Bear", "")
	effectstest.DeclareAttack(t, g, opp.ID, scrier)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("a put prompt with no Soldier, Warrior or Wizard in hand")
	}
	found := false
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == game.PendingChoiceScry && pc.Chooser == me.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("no scry 2")
	}
}

// Only "whenever this creature attacks": a "whenever a creature you control
// attacks" printed on the same creature is about every attack and does not
// trigger.
func TestTriggerOwnAttackTriggersSkipsAnyCreatureAttacks(t *testing.T) {
	const oracle = "test-s9-14-own-attack"
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID:     oracle,
		Name:         "Test Raider",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Test Raider — gain 1", effects.Do(effects.GainLife{Amount: 1})),
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Test Raider — gain 5", effects.Do(effects.GainLife{Amount: 5})),
		},
	})
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	raider := effectstest.PushCatalogPermanent(g, me.ID, "Test Raider", "Creature — Human Warrior", oracle, false)
	var n int
	g.WithWriteLock(func() { n = g.TriggerOwnAttackTriggersForEffect(raider, opp.ID) })
	if n != 1 {
		t.Fatalf("%d triggers, want 1 (only the self-attack one)", n)
	}
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Fatalf("life %d, want %d", me.Life, life+1)
	}
}
