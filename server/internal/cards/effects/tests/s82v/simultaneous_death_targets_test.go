package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A trigger that targets a card in a graveyard chooses it when it goes on the
// stack (CR 603.3d), which is after the whole event that set it off. So it can
// take a card that died in the same event, or the spell that caused it, with
// the graveyard empty until then.

const (
	sdtScrapTrawler   = "164f3f85-21fc-40b7-9871-4f303ba98428"
	sdtMyrRetriever   = "d07d3be3-f69d-4484-8467-cffd43871788"
	sdtShatterstorm   = "96ce2403-4607-440a-92ae-80aceb458c5d"
	sdtEternalWitness = "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c"
	sdtReanimate      = "a044474a-cd72-4e9d-bd8d-a08f2de9cdc0"
)

func sdtArtifact(g *game.Game, p *game.Player, name, oracle, cost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Artifact Creature — Myr", OracleID: oracle,
		ManaCost: cost, Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID,
	})
}

// sdtAnswerPicks answers every target pick with its first card and returns
// what each offered.
func sdtAnswerPicks(t *testing.T, g *game.Game) [][]uuid.UUID {
	t.Helper()
	var offered [][]uuid.UUID
	for len(g.PendingChoices) > 0 {
		if effectstest.TriggerOrderPrompt(g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		c := g.PendingChoices[0]
		if c.Kind != game.PendingChoicePickTarget || len(c.PickTargetCards) == 0 {
			t.Fatalf("unexpected prompt %s offering %v", c.Kind, c.PickTargetCards)
		}
		offered = append(offered, c.PickTargetCards)
		if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]}); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
	return offered
}

func sdtShatter(t *testing.T, g *game.Game) [][]uuid.UUID {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Shatterstorm", "Sorcery", sdtShatterstorm, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return sdtAnswerPicks(t, g)
}

// Scrap Trawler (3), a two-drop and a one-drop die together: the Trawler's own
// death can take the two-drop and the two-drop's can take the one-drop,
// whichever order the engine moves them in.
func TestScrapTrawlerTriggersForArtifactsThatDieWithIt(t *testing.T) {
	for _, order := range [][]string{{"{3}", "{2}", "{1}"}, {"{1}", "{2}", "{3}"}, {"{2}", "{1}", "{3}"}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		for _, cost := range order {
			oracle := ""
			if cost == "{3}" {
				oracle = sdtScrapTrawler
			}
			sdtArtifact(g, me, "Artifact "+cost, oracle, cost)
		}
		sdtShatter(t, g)
		if n := len(g.StackMeta); n != 2 {
			t.Errorf("order %v: %d triggers on the stack, want 2", order, n)
		}
	}
}

func TestTwoMyrRetrieversDyingTogetherReturnEachOther(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := sdtArtifact(g, me, "Myr Retriever", sdtMyrRetriever, "{2}")
	b := sdtArtifact(g, me, "Myr Retriever", sdtMyrRetriever, "{2}")
	sdtShatter(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Errorf("in hand: %v and %v, want both", me.Hand.Contains(a), me.Hand.Contains(b))
	}
}

// With nothing else in the graveyard at the end of the event the ability is
// still removed (CR 603.3d).
func TestAMyrRetrieverDyingAloneAsksForNoTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	sdtArtifact(g, g.Seats[0], "Myr Retriever", sdtMyrRetriever, "{2}")
	if picks := sdtShatter(t, g); len(picks) != 0 || len(g.StackMeta) != 0 {
		t.Errorf("%d picks and %d stack items, want none", len(picks), len(g.StackMeta))
	}
}

// The spell is in the graveyard by the time the Witness's trigger goes on the
// stack (CR 608.2n).
func TestEternalWitnessTakesTheReanimateThatReturnedIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	witness := uuid.New()
	me.Graveyard.PushTop(game.Card{
		InstanceID: witness, Name: "Eternal Witness", TypeLine: "Creature — Human Shaman", OracleID: sdtEternalWitness,
		ManaCost: "{1}{G}{G}", Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	spell := effectstest.CastCatalogSpell(t, g, "Reanimate", "Sorcery", sdtReanimate,
		[]game.TargetRef{{Kind: game.TargetCard, ID: witness}})
	effectstest.PassPriorityAroundTable(t, g)
	sdtAnswerPicks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	if !me.Hand.Contains(spell) {
		t.Error("the Reanimate is not in hand")
	}
}
