package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f125_cards_test.go — S82 GAP7 batch f125 (#6479): Alchemy:
// Innistrad: Midnight Hunt cards with perpetual changes (seam S7-04).

const (
	f125BeginAnewOracle = "3ced2aa2-f102-4192-bb40-685b8f175c97"
	f125EscortOracle    = "6d17016c-9d66-49c9-aa00-915cd61fd530"
)

func TestF125EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{f125BeginAnewOracle: "Begin Anew", f125EscortOracle: "Ethereal Escort"} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f125Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f125Put(z *game.Zone, c game.Card, owner uuid.UUID) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = owner, owner
	z.PushTop(c)
	return c.InstanceID
}

func f125Empty(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

func f125Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

func TestF125BeginAnewDestroysEveryCreatureAndGrowsCreatureCardsInYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	f125Empty(me)
	mine := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Hill Giant", "Creature — Giant", "", 3, 3)
	land := effectstest.B12Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	elf := f125Put(me.Hand, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1}, me.ID)
	shock := f125Put(me.Hand, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	theirHand := f125Put(opp.Hand, game.Card{Name: "Their Elf", TypeLine: "Creature — Elf", Power: 1, Toughness: 1}, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Begin Anew", "Sorcery", f125BeginAnewOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if z := f125Zone(g, id); z != game.ZoneGraveyard {
			t.Errorf("a creature is in %s, want the graveyard", z)
		}
	}
	if z := f125Zone(g, land); z != game.ZoneBattlefield {
		t.Errorf("the land is in %s", z)
	}
	if c := f125Card(g, elf); c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("the creature card in hand is %d/%d, want 2/2", c.CurrentPower(), c.CurrentToughness())
	}
	if n := len(f125Card(g, shock).Perpetual) + len(f125Card(g, theirHand).Perpetual); n != 0 {
		t.Errorf("a noncreature card or an opponent's card changed (%d)", n)
	}
}

func TestF125EtherealEscortGivesAChosenCardLifelinkOnEnteringAndAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	f125Empty(me)
	// An empty hand asks nothing.
	effectstest.CastCatalogSpell(t, g, "Ethereal Escort", "Creature — Spirit", f125EscortOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("a prompt with an empty hand")
	}
	bear := f125Put(me.Hand, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	shock := f125Put(me.Hand, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	// Attack: the same ability fires again.
	escort := effectstest.B12Push(g, me.ID, "Ethereal Escort", "Creature — Spirit", f125EscortOracle, 3, 3)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, escort).SummonedThisTurn = false })
	effectstest.DeclareAttack(t, g, opp.ID, escort)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		effectstest.PassPriorityAroundTable(t, g)
		pick = effectstest.ChooseCardsChoiceFor(g, me.ID)
	}
	if pick == nil || len(pick.ChooseCards) != 2 {
		t.Fatalf("prompt %v, want both cards in hand offered", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, shock)
	effectstest.PassPriorityAroundTable(t, g)
	has := func(id uuid.UUID) bool {
		for _, a := range f125Card(g, id).Effective().Abilities {
			if a == "lifelink" {
				return true
			}
		}
		return false
	}
	if !has(shock) || has(bear) {
		t.Errorf("lifelink: Shock %v, Bears %v; want Shock only", has(shock), has(bear))
	}
}
