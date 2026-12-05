package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_vanguard_avatars_two_test.go — more MTGO Vanguard avatars of batches
// f226–f227 (S82 #6479, seam S7-20, ADR 0232): the ones with a random
// choice, a coin flip or a combat-damage trigger.

const (
	vgHigure         = "9e3e8fdf-7c88-4080-861a-0e87cbc7d068"
	vgFlametongue    = "c69c410e-dabc-422c-9b3e-8efeec6daa7a"
	vgFreneticEfreet = "df33f381-ff74-4ef2-8396-443019590006"
	vgEightAndAHalf  = "108669ed-bc2e-4147-9d74-f4ae52e35091"
)

func TestVanguardAvatarsTwoAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		vgHigure: "Higure, the Still Wind Avatar", vgFlametongue: "Flametongue Kavu Avatar",
		vgFreneticEfreet: "Frenetic Efreet Avatar", vgEightAndAHalf: "Eight-and-a-Half-Tails Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func vgCombatHit(g *game.Game, source, victim, controller uuid.UUID) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: controller, Source: source, Target: victim, Amount: 2, Combat: true})
	})
	g.RunStateChecksForTest()
}

// "Whenever a nontoken creature you control deals combat damage to an
// opponent, choose a creature card at random from your library, reveal
// that card, put it into your hand, then shuffle." — not for a token, and
// only a creature card is taken.
func TestVanguardHigureAvatarTakesARandomCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgHigure, -1, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Spirit", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	giant := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: giant, Name: "Giant", TypeLine: "Creature — Giant", Owner: me.ID, Controller: me.ID})
	})
	hand := me.Hand.Size()
	vgCombatHit(g, token, opp.ID, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Fatalf("a token's combat damage took a card")
	}
	vgCombatHit(g, bear, opp.ID, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(giant) {
		t.Fatalf("the only creature card of the library is not in hand")
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d: only the creature card is taken", me.Hand.Size(), hand+1)
	}
	revealed, shuffled := false, false
	for _, ev := range g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == giant {
			revealed = true
		}
		if ev.Kind == game.EventLibraryShuffled && ev.Actor == me.ID {
			shuffled = true
		}
	}
	if !revealed {
		t.Error("the card was not revealed")
	}
	if !shuffled {
		t.Error("the library was not shuffled")
	}
	// No creature card left: nothing is taken, the library is still
	// shuffled.
	vgCombatHit(g, bear, opp.ID, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("a noncreature card was taken")
	}
}

// "Whenever a nontoken creature you control enters, that creature deals X
// damage to target creature, where X is a number chosen at random from 0
// to 4." — the entering creature is the source; a token does nothing.
func TestVanguardFlametongueKavuAvatarDealsZeroToFourDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgFlametongue, 0, -6)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 10)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1})
	g.RunStateChecksForTest()
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		t.Fatalf("a token entering triggered the vanguard")
	}
	effectstest.EnterCard(t, g, opp.ID, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	g.RunStateChecksForTest()
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		t.Fatalf("an opponent's creature entering triggered the vanguard")
	}
	kavu := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Kavu", TypeLine: "Creature — Kavu", Power: 4, Toughness: 2})
	g.RunStateChecksForTest()
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, wall)
	effectstest.PassPriorityAroundTable(t, g)
	dealt := -1
	for _, ev := range g.Events {
		if ev.Kind == game.EventDealDamage && ev.Target == wall {
			if ev.Source != kavu {
				t.Errorf("the damage's source is %v, want the creature that entered", ev.Source)
			}
			dealt = ev.Amount
		}
	}
	w, _ := effectstest.BattlefieldCard(g, wall)
	if w.DamageMarked < 0 || w.DamageMarked > 4 {
		t.Errorf("the Wall has %d damage, want 0 to 4", w.DamageMarked)
	}
	if dealt > 0 && w.DamageMarked != dealt {
		t.Errorf("the Wall has %d damage, the event says %d", w.DamageMarked, dealt)
	}
}

// "Each permanent you control has phasing." and "At the beginning of your
// end step, flip a coin. If you win the flip, take an extra turn after
// this one."
func TestVanguardFreneticEfreetAvatarPhasingAndTheFlip(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgFreneticEfreet, -1, -3)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Forest", "Basic Land — Forest")
	if !effectstest.HasKeywordOnBattlefield(t, g, land, game.KeywordPhasing) {
		t.Error("my permanent lacks phasing")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, theirs, game.KeywordPhasing) {
		t.Error("an opponent's permanent has phasing")
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.Pr7bPrompt(t, g, game.PendingChoiceCoinCall)
	if err := g.ResolveCoinCall(c.ID, me.ID, "heads"); err != nil {
		t.Fatal(err)
	}
	var won bool
	for _, ev := range g.Events {
		if ev.Kind == game.EventFlipCoin {
			won = ev.Won
		}
	}
	effectstest.EndTurn(t, g)
	if won {
		effectstest.AssertTurnOf(t, g, 0, true, "an extra turn for a won flip")
	} else {
		effectstest.AssertTurnOf(t, g, 1, false, "no extra turn for a lost flip")
	}
	// My permanent phased out in my next untap step only if the next turn
	// is mine; either way the opponent's never phases.
	if g.Battlefield.Contains(theirs) == false {
		t.Error("an opponent's permanent phased out")
	}
}

// "{1}: Until end of turn, target permanent you control gains protection
// from a color chosen at random from colors it doesn't have protection
// from." — never a color it already has protection from.
func TestVanguardEightAndAHalfTailsAvatarGivesAMissingColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, vgEightAndAHalf, 2, -3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords,
					game.ProtectionFromColor("W"), game.ProtectionFromColor("U"),
					game.ProtectionFromColor("B"), game.ProtectionFromColor("R"))
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}); err == nil {
		t.Fatal("an opponent's permanent was a legal target")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, game.ProtectionFromColor("G")) {
		t.Errorf("the Bear did not gain protection from green, the one color it lacked")
	}
}

const vgFigureOfDestiny = "4920fd37-35d5-4e31-a6b8-3fb7492aaa38"

func vgPutPlusOnes(g *game.Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				if g.Battlefield.Cards[i].Counters == nil {
					g.Battlefield.Cards[i].Counters = map[string]int{}
				}
				g.Battlefield.Cards[i].Counters[game.CounterPlusOne] += n
			}
		}
	})
}

// "{X}: Put a +1/+1 counter on target creature with fewer than X +1/+1
// counters on it." — the bound is strict, read at announce and again on
// resolution; any creature may be the target.
func TestVanguardFigureOfDestinyAvatarCountsTheCountersAgainstX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if spec, ok := effects.Lookup(vgFigureOfDestiny); !ok || spec.Name != "Figure of Destiny Avatar" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Figure of Destiny Avatar: registered %v, %+v", ok, spec)
	}
	v := effectstest.GiveVanguard(t, g, me, vgFigureOfDestiny, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	vgPutPlusOnes(g, bear, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C")
	// Two counters is not fewer than two.
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("a creature with X counters was a legal target")
	}
	// An opponent's creature with none is.
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.CardTarget(theirs)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOnes(g, theirs); n != 1 {
		t.Errorf("the target has %d +1/+1 counters, want 1", n)
	}
	// X = 3 reaches the two-counter Bear; a counter added in response
	// makes it illegal on resolution.
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("X = 3 on a two-counter creature: %v", err)
	}
	vgPutPlusOnes(g, bear, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOnes(g, bear); n != 3 {
		t.Errorf("the Bear has %d +1/+1 counters, want 3: the ability should have found it illegal", n)
	}
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 4, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOnes(g, bear); n != 4 {
		t.Errorf("the Bear has %d +1/+1 counters, want 4", n)
	}
}
