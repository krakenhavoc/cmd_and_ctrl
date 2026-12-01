package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const jestersScepterOracle = "396b943c-b45d-4e5b-a9c1-f70bc603ee9f"

func TestJestersScepterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(jestersScepterOracle)
	if !ok {
		t.Fatal("Jester's Scepter is not registered")
	}
	if spec.Name != "Jester's Scepter" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

type scepterScene struct {
	g       *game.Game
	me, opp *game.Player
	scepter uuid.UUID
	exiled  []uuid.UUID // top card first
}

// newScepterScene casts the Scepter and resolves its trigger against the
// next seat, whose library's top five are named Card 1 … Card 5.
func newScepterScene(t *testing.T) scepterScene {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	s := scepterScene{g: g, me: me, opp: opp}
	var pushed []uuid.UUID
	for i := 5; i >= 1; i-- {
		c := game.NewCard("Card "+string(rune('0'+i)), opp.ID)
		c.TypeLine = "Instant"
		opp.Library.PushTop(c)
		pushed = append(pushed, c.InstanceID)
	}
	for i := len(pushed) - 1; i >= 0; i-- {
		s.exiled = append(s.exiled, pushed[i])
	}
	s.scepter = effectstest.CastCatalogSpell(t, g, "Jester's Scepter", "Artifact", jestersScepterOracle, nil)
	effectstest.PassUntilSpellResolves(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return s
}

func scepterExileCard(g *game.Game, id uuid.UUID) (game.Card, bool) {
	for _, c := range g.Exile.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return game.Card{}, false
}

// CR 406.3: the five cards are exiled face down; the player who exiled them
// may look at them, nobody else may, and the look stays with that player when
// the Scepter changes hands.
func TestJestersScepterExilesFiveFaceDownTheExilerMayLook(t *testing.T) {
	s := newScepterScene(t)
	for _, id := range s.exiled {
		c, ok := scepterExileCard(s.g, id)
		if !ok || !c.FaceDown {
			t.Fatalf("card %v is not face down in exile (in exile %v)", id, ok)
		}
		if !c.IsKnownTo(s.me.ID) {
			t.Error("the player who exiled the card can't look at it")
		}
		for _, p := range s.g.Seats {
			if p.ID != s.me.ID && c.IsKnownTo(p.ID) {
				t.Errorf("%s may look at a card exiled face down", p.Name)
			}
		}
	}
	s.g.WithWriteLock(func() {
		s.g.GainControlForEffect(uuid.Nil, s.scepter, s.opp.ID, game.IndefiniteDuration(), "test — take the Scepter")
	})
	s.g.RunStateChecksForTest()
	for _, id := range s.exiled {
		c, _ := scepterExileCard(s.g, id)
		if !c.IsKnownTo(s.me.ID) || c.IsKnownTo(s.opp.ID) {
			t.Errorf("after the Scepter changed hands: exiler knows %v, new controller knows %v; want true, false",
				c.IsKnownTo(s.me.ID), c.IsKnownTo(s.opp.ID))
		}
	}
}

func (s scepterScene) castSpellNamed(t *testing.T, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	// A creature spell: countered it ends in the graveyard, resolved on the
	// battlefield, so the two outcomes can't be confused.
	s.me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: s.me.ID, Controller: s.me.ID})
	if err := s.g.CastSpell(s.me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func scepterOnStack(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Stack.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

// The cost puts the named card into its owner's graveyard; the target spell
// is countered when it has that card's name.
func TestJestersScepterCountersASpellWithThatName(t *testing.T) {
	s := newScepterScene(t)
	spell := s.castSpellNamed(t, "Card 3")
	effectstest.FloatMana(t, s.g, s.me, "{C}{C}")
	effectstest.B16Activate(t, s.g, s.me.ID, s.scepter, 0, game.ActivateAbilityParams{
		Strict: true, ExileIDs: []uuid.UUID{s.exiled[2]}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}},
	})
	if s.opp.Graveyard.Contains(s.exiled[2]) == false {
		t.Fatal("the card named to the cost is not in its owner's graveyard")
	}
	effectstest.PassPriorityAroundTable(t, s.g)
	if scepterOnStack(s.g, spell) {
		t.Fatal("the spell with that card's name is still on the stack")
	}
	if !s.me.Graveyard.Contains(spell) || s.g.Battlefield.Contains(spell) {
		t.Error("the spell with that card's name was not countered")
	}
}

// A spell with another name is not countered, though the cost is paid.
func TestJestersScepterLeavesASpellWithAnotherName(t *testing.T) {
	s := newScepterScene(t)
	spell := s.castSpellNamed(t, "Something Else")
	effectstest.FloatMana(t, s.g, s.me, "{C}{C}")
	effectstest.B16Activate(t, s.g, s.me.ID, s.scepter, 0, game.ActivateAbilityParams{
		Strict: true, ExileIDs: []uuid.UUID{s.exiled[0]}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}},
	})
	effectstest.PassPriorityAroundTable(t, s.g)
	if !s.g.Battlefield.Contains(spell) {
		t.Error("a spell with a different name was countered")
	}
	if !s.opp.Graveyard.Contains(s.exiled[0]) {
		t.Error("the cost was not paid")
	}
}

// Only a card exiled with this Scepter pays the cost.
func TestJestersScepterRefusesACardNotExiledWithIt(t *testing.T) {
	s := newScepterScene(t)
	other := game.NewCard("Card 3", s.opp.ID)
	other.TypeLine = "Instant"
	s.g.WithWriteLock(func() { s.g.Exile.PushTop(other) })
	spell := s.castSpellNamed(t, "Card 3")
	effectstest.FloatMana(t, s.g, s.me, "{C}{C}")
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.scepter, 0, game.ActivateAbilityParams{
		Strict: true, ExileIDs: []uuid.UUID{other.InstanceID}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}},
	}); err == nil {
		t.Error("a card not exiled with the Scepter paid its cost")
	}
}
