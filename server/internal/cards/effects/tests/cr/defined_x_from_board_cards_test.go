package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// defined_x_from_board_cards_test.go — #5458 (S82 seam defined-x-from-board):
// Voodoo Doll (#5639) and Reflecting Mirror (#5638) through the real engine.

const (
	voodooDollOracle       = "4d330c40-3d72-4528-a254-d036683958d3"
	reflectingMirrorOracle = "2fb505c6-3d28-4b83-9820-4b9db64c8304"
)

func TestDefinedXFromBoardCardsAreFull(t *testing.T) {
	for _, id := range []string{voodooDollOracle, reflectingMirrorOracle} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s is not registered", id)
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// The upkeep trigger puts a pin counter on the Doll; a tapped Doll is not
// destroyed at the end step (CR 603.4).
func TestVoodooDollGetsAPinEachUpkeepAndSurvivesTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	doll := effectstest.PushCatalogPermanent(g, me.ID, "Voodoo Doll", "Artifact", voodooDollOracle, false)
	// Tapped through this turn's end step, untapped in the next untap step.
	effectstest.TapCard(g, doll)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, doll, "pin"); got != 1 {
		t.Fatalf("%d pin counters after an upkeep, want 1", got)
	}
	effectstest.AdvanceToMain(t, g)
	// {X}{X} with one pin: {2}. One mana is refused.
	if err := effectstest.RavB2Activate(t, g, me.ID, doll, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}}, "C"); err == nil {
		t.Fatal("{1} paid {X}{X} with one pin counter")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, doll, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}}, "C")
	if got := effectstest.LifeOf(g, g.Seats[1].ID); got != 39 {
		t.Errorf("the opponent is at %d, want 39 (one pin counter)", got)
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(doll) {
		t.Fatal("a tapped Doll was destroyed at the end step")
	}
	if got := effectstest.LifeOf(g, me.ID); got != 40 {
		t.Errorf("you are at %d, want 40", got)
	}
}

// CR 603.4: an untapped Doll at your end step is destroyed and deals you
// damage equal to its pin counters.
func TestVoodooDollUntappedAtYourEndStepIsDestroyedAndHitsYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	doll := effectstest.PushCatalogPermanent(g, me.ID, "Voodoo Doll", "Artifact", voodooDollOracle, false)
	effectstest.AddCountersForTest(g, doll, "pin", 3)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(doll) {
		t.Fatal("the untapped Doll survived the end step")
	}
	if got := effectstest.LifeOf(g, me.ID); got != 37 {
		t.Errorf("you are at %d, want 37 (three pin counters)", got)
	}
}

// CR 107.3c: three pins price {X}{X} at {6}, and the Doll deals 3.
func TestVoodooDollChargesTwoManaPerPinAndDealsThePins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	doll := effectstest.PushCatalogPermanent(g, me.ID, "Voodoo Doll", "Artifact", voodooDollOracle, false)
	effectstest.AddCountersForTest(g, doll, "pin", 3)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 4)
	params := game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}
	if err := effectstest.RavB2Activate(t, g, me.ID, doll, 0, params, "C", "C", "C", "C", "C"); err == nil {
		t.Fatal("{5} paid {X}{X} with three pin counters")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, doll, 0, params, "C")
	if got := effectstest.DamageMarkedOn(g, bear); got != 3 {
		t.Errorf("the Bear has %d damage, want 3", got)
	}
}

// Reflecting Mirror moves a spell aimed at you to another player, and costs
// twice that spell's mana value (CR 107.3c, 602.2b): Fireball with X = 3 has
// mana value 4 on the stack (CR 202.3e), so {8}.
func TestReflectingMirrorMovesASpellAimedAtYouForTwiceItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mirror := effectstest.PushCatalogPermanent(g, me.ID, "Reflecting Mirror", "Artifact", reflectingMirrorOracle, false)
	bear := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	fireball := effectstest.CastXSpell(t, g, "Fireball", "Sorcery", effectstest.FireballOracle, "{X}{R}", 3,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	params := game.ActivateAbilityParams{Targets: effectstest.CardRefs(fireball)}
	if err := effectstest.RavB2Activate(t, g, me.ID, mirror, 0, params, "C", "C", "C", "C", "C", "C", "C"); err == nil {
		t.Fatal("{7} paid twice a mana value of 4")
	}
	if err := effectstest.RavB2Activate(t, g, me.ID, mirror, 0, params, "C"); err != nil {
		t.Fatalf("{8}: %v", err)
	}
	// Resolve the Mirror's ability only.
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestRetarget(g, me.ID)
	if prompt == nil {
		t.Fatal("the Mirror opened no retarget prompt")
	}
	if len(prompt.PickTargetCards) != 0 || len(prompt.PickTargetPlayers) == 0 {
		t.Errorf("the prompt offers cards %v and players %v, want players only", prompt.PickTargetCards, prompt.PickTargetPlayers)
	}
	if err := g.ResolveRetarget(prompt.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err == nil {
		t.Error("the new target was a creature")
	}
	if err := g.ResolveRetarget(prompt.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("ResolveRetarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LifeOf(g, me.ID) != 40 || effectstest.LifeOf(g, opp.ID) != 37 {
		t.Errorf("life: me %d, opponent %d; want 40 and 37", effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID))
	}
}

// "If that target is you" is read on resolution: a single-target spell aimed
// at another player can be targeted, and keeps its target.
func TestReflectingMirrorLeavesASpellAimedAtAnotherPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mirror := effectstest.PushCatalogPermanent(g, me.ID, "Reflecting Mirror", "Artifact", reflectingMirrorOracle, false)
	fireball := effectstest.CastXSpell(t, g, "Fireball", "Sorcery", effectstest.FireballOracle, "{X}{R}", 1,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.RavB2MustActivate(t, g, me.ID, mirror, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(fireball)}, "C", "C", "C", "C")
	if effectstest.LatestRetarget(g, me.ID) != nil {
		t.Fatal("the Mirror offered to move a spell that does not target you")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LifeOf(g, opp.ID) != 39 {
		t.Errorf("the opponent is at %d, want 39", effectstest.LifeOf(g, opp.ID))
	}
}

// "Target spell with a single target" (CR 601.2c): a Fireball split between
// two targets is not a legal target.
func TestReflectingMirrorCannotTargetASpellWithTwoTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mirror := effectstest.PushCatalogPermanent(g, me.ID, "Reflecting Mirror", "Artifact", reflectingMirrorOracle, false)
	fireball := effectstest.CastXSpell(t, g, "Fireball", "Sorcery", effectstest.FireballOracle, "{X}{R}", 2,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}, {Kind: game.TargetPlayer, ID: opp.ID}})
	if err := effectstest.RavB2Activate(t, g, me.ID, mirror, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(fireball)},
		"C", "C", "C", "C", "C", "C", "C", "C", "C", "C"); err == nil {
		t.Error("the Mirror targeted a spell with two targets")
	}
}
