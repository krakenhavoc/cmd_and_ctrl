package testsp

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyromancy 101 (Mystery Booster 2 playtest): 1 damage to any target, then
// teach {1}{R} (game/teach.go).

const pyromancy101Oracle = "05cae189-f0c5-403b-9216-262ff186c92d"

func pyromancyCast(t *testing.T, g *game.Game, target uuid.UUID) uuid.UUID {
	t.Helper()
	return effectstest.CastCatalogSpell(t, g, "Pyromancy 101", "Sorcery — Lesson", pyromancy101Oracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: target}})
}

func pyromancyTaughtTo(g *game.Game, card uuid.UUID) (uuid.UUID, bool) {
	return effectstest.EncodedOn(g, card)
}

func TestPyromancy101IsFull(t *testing.T) {
	s, ok := effects.Lookup(pyromancy101Oracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || s.TeachCost != "{1}{R}" {
		t.Fatalf("Pyromancy 101 is registered Full with no caveats and teach {1}{R}: %+v", s)
	}
}

// One creature: the damage, then the card is exiled taught to it with no
// question, and only that creature has the copy ability.
func TestPyromancy101DealsOneThenIsTaughtToYourOnlyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	bear := effectstest.SeedBear(g, me.ID)
	theirs := effectstest.SeedBear(g, opp.ID)
	life := opp.Life
	id := pyromancyCast(t, g, opp.ID)
	if pick := effectstest.CipherResolveToPrompt(t, g, me.ID); pick != nil {
		t.Fatalf("asked %q with one creature to teach", pick.Reason)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent life %d → %d, want 1 damage", life, opp.Life)
	}
	if !effectstest.InExile(g, id) || me.Graveyard.Contains(id) {
		t.Fatal("the card is exiled taught, not put into the graveyard")
	}
	if on, ok := pyromancyTaughtTo(g, id); !ok || on != bear {
		t.Fatalf("taught to %v (%v), want the bear", on, ok)
	}
	granted := game.GrantedAbilitiesOf(effectstest.GaLayered(t, g, bear))
	if len(granted) != 1 || granted[0].Source != id || !strings.Contains(granted[0].Text, "Copy the exiled card") {
		t.Errorf("the taught creature's granted abilities are %+v", granted)
	}
	if n := len(game.GrantedAbilitiesOf(effectstest.GaLayered(t, g, theirs))); n != 0 {
		t.Errorf("an opponent's creature has %d granted abilities", n)
	}
}

// Several creatures: the controller chooses one, and must (no decline).
func TestPyromancy101AsksWhichCreatureWithNoDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.SeedBear(g, me.ID)
	other := effectstest.SeedBear(g, me.ID)
	id := pyromancyCast(t, g, opp.ID)
	pick := effectstest.CipherResolveToPrompt(t, g, me.ID)
	if pick == nil {
		t.Fatal("teach asks which creature")
	}
	if len(pick.PickOptions) != 2 {
		t.Fatalf("options %+v, want the two creatures and no decline", pick.PickOptions)
	}
	idx := -1
	for i, o := range pick.PickOptions {
		if len(o.Cards) == 1 && o.Cards[0] == other {
			idx = i
		}
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	g.SettleResolution()
	if on, ok := pyromancyTaughtTo(g, id); !ok || on != other {
		t.Fatalf("taught to %v (%v), want the chosen creature", on, ok)
	}
}

// No creature: the card goes to the graveyard as usual.
func TestPyromancy101WithNoCreatureGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.SeedBear(g, opp.ID)
	id := pyromancyCast(t, g, opp.ID)
	if pick := effectstest.CipherResolveToPrompt(t, g, me.ID); pick != nil {
		t.Fatalf("asked %q with no creature", pick.Reason)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(id) {
		t.Error("the card goes to the graveyard")
	}
}

// The taught creature taps to copy the card; the copy costs {1}{R} in place
// of {R}, deals its damage, and ceases to exist rather than being taught.
// The original stays exiled and taught, and the ability can be used again.
func TestPyromancy101TaughtCreatureCastsACopyForTheTeachCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	bear := effectstest.SeedBear(g, me.ID)
	id := pyromancyCast(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := pyromancyTaughtTo(g, id); !ok {
		t.Fatal("taught")
	}
	life := opp.Life
	if err := effectstest.ActivateOn(t, g, me.ID, bear, 0, uuid.Nil); err != nil {
		t.Fatalf("the taught creature's {T} ability: %v", err)
	}
	if !effectstest.HmlTapped(t, g, bear) {
		t.Error("{T} taps the creature")
	}
	effectstest.PassPriorityUntilChoice(t, g)
	cp := effectstest.CopyOf(t, g, "Pyromancy 101")
	if cp.InstanceID == id {
		t.Fatal("the offer is a copy, not the taught card")
	}
	target := game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}
	effectstest.FillPoolColored(me, "R", 1)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, cp.InstanceID, target); err == nil {
		t.Fatal("the copy cast for {R} alone: the teach cost is {1}{R}")
	}
	effectstest.FillPoolColored(me, "R", 1)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, cp.InstanceID, target); err != nil {
		t.Fatalf("the copy is cast for {1}{R}: %v", err)
	}
	if n := effectstest.PoolSize(g, me.ID); n != 0 {
		t.Errorf("%d mana left: the copy costs {1}{R}", n)
	}
	g.SettleResolution()
	if pick := effectstest.CipherResolveToPrompt(t, g, me.ID); pick != nil {
		t.Fatalf("a copy is not this card, yet teach asked %q", pick.Reason)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent life %d → %d, the copy deals 1", life, opp.Life)
	}
	if n := len(effectstest.CardCopies(g)); n != 0 {
		t.Errorf("%d copies left, want 0", n)
	}
	if on, ok := pyromancyTaughtTo(g, id); !ok || on != bear {
		t.Error("the original stays exiled and taught to the creature")
	}
	// Tapped: it cannot copy again until it untaps (strict activation).
	if err := effectstest.ActivateOn(t, g, me.ID, bear, 0, uuid.Nil); err == nil {
		t.Error("a tapped creature activated a {T} ability")
	}
}

// The creature leaving the battlefield ends the teaching: the card stays in
// exile, and no creature has the ability any more (CR 400.7).
func TestPyromancy101CreatureLeavingEndsTheAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	bear := effectstest.SeedBear(g, me.ID)
	id := pyromancyCast(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var err error
	g.WithWriteLock(func() { err = g.BounceToHandForEffect(bear) })
	if err != nil {
		t.Fatalf("bounce: %v", err)
	}
	if !effectstest.InExile(g, id) {
		t.Fatal("the card stays in exile")
	}
	if _, ok := pyromancyTaughtTo(g, id); ok {
		t.Error("still taught after the creature left")
	}
	other := effectstest.SeedBear(g, me.ID)
	if n := len(game.GrantedAbilitiesOf(effectstest.GaLayered(t, g, other))); n != 0 {
		t.Errorf("another creature has %d granted abilities", n)
	}
	if err := effectstest.ActivateOn(t, g, me.ID, other, 0, uuid.Nil); err == nil {
		t.Error("a creature never taught activated the teach ability")
	}
}
