package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_cards_x145_test.go pins the S82 GAP7 f145 Contraption cards
// (#6479, seam S7-08): Boomflinger, Buzz Buggy, Chipper Chopper, Clock of
// DOOOOOOOOOOOOM!, Cogmentor, Contraption Cannon, Deadly Poison Sampler,
// Dictation Quillograph, Dispatch Dispensary and Division Table.

const (
	f145Boomflinger   = "f5af85a0-73be-4210-89ae-357e8966cd91"
	f145BuzzBuggy     = "dcde16e9-9fdd-42cb-9354-f7638fa5eef7"
	f145ChipperChop   = "71c01e90-eaf8-462e-abf9-a378dfae6a84"
	f145Clock         = "42617d1f-e00a-47e7-ae34-39654ea00ec5"
	f145Cogmentor     = "5e2ad0e1-d422-4603-9d43-627ed8a34a0f"
	f145Cannon        = "56f998bb-9b06-4622-9b11-5572dd875314"
	f145PoisonSampler = "fe7aafbf-fd19-44f9-b82f-032ae74e8b6f"
	f145Quillograph   = "87e1e5a5-6970-4025-a068-2f53b038dec6"
	f145Dispensary    = "18d8eff2-4f0f-42c2-beb5-95b3c3df2603"
	f145DivisionTable = "a96636d9-e7ae-40e1-a135-734a3dbbfa04"
)

// f145Answers are the scripted answers f145Settle gives, each list in order.
type f145Answers struct {
	options   []int // option picks (sprockets, may questions), by index
	cranks    [][]uuid.UUID
	targets   []game.TargetRef
	sacrifice [][]uuid.UUID // own_permanents picks; nil declines
	confirm   []bool
	discard   bool // answer a discard prompt with the first card
}

// f145Settle answers the open questions from `a` and passes priority until
// the stack is empty. A question it has no answer for fails the test.
func f145Settle(t *testing.T, g *game.Game, a *f145Answers) {
	t.Helper()
	for i := 0; i < 256; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open != nil {
			var err error
			switch open.Kind {
			case game.PendingChoiceTriggerOrder:
				err = g.ResolveTriggerOrder(open.ID, open.Chooser, append([]uuid.UUID(nil), open.TriggerOrderIDs...))
			case game.PendingChoiceOptionPick:
				if len(a.options) == 0 {
					t.Fatalf("unexpected option pick %v", open.PickOptions)
				}
				err = g.ResolveOptionPick(open.ID, open.Chooser, a.options[0])
				a.options = a.options[1:]
			case game.PendingChoiceChooseCards:
				if len(a.cranks) == 0 && a.discard {
					err = g.ResolveChooseCards(open.ID, open.Chooser, open.ChooseCards[:1])
					break
				}
				if len(a.cranks) == 0 {
					t.Fatalf("unexpected choose_cards %v", open.ChooseCards)
				}
				err = g.ResolveChooseCards(open.ID, open.Chooser, a.cranks[0])
				a.cranks = a.cranks[1:]
			case game.PendingChoicePickTarget:
				if len(a.targets) == 0 {
					t.Fatalf("unexpected target pick")
				}
				err = g.ResolvePickTargets(open.ID, open.Chooser, []game.TargetRef{a.targets[0]})
				a.targets = a.targets[1:]
			case game.PendingChoiceOwnPermanents:
				if len(a.sacrifice) == 0 {
					t.Fatalf("unexpected own_permanents choice")
				}
				err = g.ResolveOwnPermanents(open.ID, open.Chooser, a.sacrifice[0])
				a.sacrifice = a.sacrifice[1:]
			case game.PendingChoiceConfirm:
				if len(a.confirm) == 0 {
					t.Fatalf("unexpected confirm")
				}
				err = g.ResolveConfirm(open.ID, open.Chooser, a.confirm[0])
				a.confirm = a.confirm[1:]
			case game.PendingChoiceDiscardFromHand:
				if !a.discard {
					t.Fatalf("unexpected discard prompt")
				}
				var pick []uuid.UUID
				for _, p := range g.Seats {
					if p.ID == open.Chooser && len(p.Hand.Cards) > 0 {
						pick = []uuid.UUID{p.Hand.Cards[0].InstanceID}
					}
				}
				err = g.ResolvePendingChoice(open.ID, open.Chooser, pick)
			default:
				t.Fatalf("unexpected %s", open.Kind)
			}
			if err != nil {
				t.Fatalf("answering %s: %v", open.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack did not settle")
}

// f145Cranked cranks `oracle` (a Contraption put on sprocket 1) as the
// precombat main phase begins, answering its target with `target`.
func f145Cranked(t *testing.T, g *game.Game, me *game.Player, name, oracle string, target game.TargetRef) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f145Settle(t, g, &f145Answers{cranks: [][]uuid.UUID{{id}}, targets: []game.TargetRef{target}})
	return id
}

func f145Player(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetPlayer, ID: id} }

func TestDivisionTableMakesAPlayerLoseTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	life := them.Life
	f145Cranked(t, g, me, "Division Table", f145DivisionTable, f145Player(them.ID))
	if them.Life != life-2 {
		t.Fatalf("life %d, want %d", them.Life, life-2)
	}
}

func TestBuzzBuggyPumpsAndGivesTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f145Cranked(t, g, me, "Buzz Buggy", f145BuzzBuggy, effectstest.FrCard(bear))
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 2 {
		t.Fatalf("Bear is %d/%d, want 4/2", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") {
		t.Error("no trample")
	}
}

func TestDispatchDispensaryMakesARogueWithMenace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := c2PushContraption(g, me.ID, "Dispatch Dispensary", f145Dispensary, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f145Settle(t, g, &f145Answers{cranks: [][]uuid.UUID{{id}}})
	var rogue *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "Rogue" && c.Controller == me.ID {
			rogue = c
		}
	}
	if rogue == nil {
		t.Fatal("no Rogue token")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, rogue.InstanceID); p != 2 || tough != 2 {
		t.Errorf("Rogue is %d/%d, want 2/2", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, rogue.InstanceID, "menace") {
		t.Error("no menace")
	}
}

// Boomflinger deals the difference of its two dice to the target; one die
// result is read off each announced roll.
func TestBoomflingerDealsTheDifferenceOfTwoDice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	life := them.Life
	before := len(g.Events)
	f145Cranked(t, g, me, "Boomflinger", f145Boomflinger, f145Player(them.ID))
	var rolls []int
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventRollDie {
			rolls = append(rolls, ev.Amount)
		}
	}
	if len(rolls) != 2 {
		t.Fatalf("rolled %v, want two dice", rolls)
	}
	want := max(rolls[0], rolls[1]) - min(rolls[0], rolls[1])
	if got := life - them.Life; got != want {
		t.Fatalf("dealt %d for rolls %v, want %d", got, rolls, want)
	}
}

func TestContraptionCannonDealsDamageForEachContraption(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f145Settle(t, g, &f145Answers{})
	cannon := effectstest.PushCatalogPermanent(g, me.ID, "Contraption Cannon", "Artifact", f145Cannon, false)
	c2PushContraption(g, me.ID, "One", "", 1)
	c2PushContraption(g, me.ID, "Two", "", 2)
	c2PushContraption(g, me.ID, "Three", "", 3)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{f145Player(them.ID)}}
	if err := g.ActivateCatalogAbility(me.ID, cannon, 0, params); err == nil {
		t.Fatal("activated without {2}")
	}
	effectstest.B06AddMana(me, "C", "C")
	life := them.Life
	if err := g.ActivateCatalogAbility(me.ID, cannon, 0, params); err != nil {
		t.Fatalf("activate: %v", err)
	}
	f145Settle(t, g, &f145Answers{})
	if them.Life != life-3 {
		t.Fatalf("life %d, want %d", them.Life, life-3)
	}
	if effectstest.FindBattlefieldCardForTest(g, cannon) != nil {
		t.Error("the Cannon was not sacrificed")
	}
}

func TestCogmentorReassemblesAContraptionOntoAnotherSprocket(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f145Settle(t, g, &f145Answers{})
	cog := effectstest.PushCatalogPermanent(g, me.ID, "Cogmentor", "Artifact Creature — Gnome Rigger", f145Cogmentor, false)
	mine := c2PushContraption(g, me.ID, "Mine", "", 1)
	theirs := c2PushContraption(g, g.Seats[1-g.Turn.ActiveSeat].ID, "Theirs", "", 1)
	if err := g.ActivateCatalogAbility(me.ID, cog, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(mine)}); err == nil {
		t.Fatal("activated without {4}")
	}
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, cog, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(theirs)}); err == nil {
		t.Fatal("targeted another player's Contraption")
	}
	if err := g.ActivateCatalogAbility(me.ID, cog, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(mine)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	// It is on sprocket 1, so the options are sprockets 2 and 3: index 1 is 3.
	f145Settle(t, g, &f145Answers{options: []int{1}})
	if c := effectstest.FindBattlefieldCardForTest(g, mine); c == nil || c.Sprocket != 3 {
		t.Fatalf("the Contraption is on %+v, want sprocket 3", c)
	}
}

// Clock of DOOOOOOOOOOOOM! moves the crank counter to the next sprocket
// and cranks the Contraptions picked there.
func TestClockOfDoomMovesTheCrankCounterAndCranks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f145Settle(t, g, &f145Answers{})
	if me.CrankSprocket != 0 {
		t.Fatalf("crank counter on %d before anything was cranked", me.CrankSprocket)
	}
	clock := effectstest.PushCatalogPermanent(g, me.ID, "Clock of DOOOOOOOOOOOOM!", "Artifact", f145Clock, false)
	depot := c2PushContraption(g, me.ID, "Arms Depot", c2ArmsDepot, 2)
	c2PushContraption(g, me.ID, "Arms Depot", c2ArmsDepot, 3)
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, clock, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	// The counter was on no sprocket: it moves to 1, which holds nothing.
	f145Settle(t, g, &f145Answers{})
	if me.CrankSprocket != 1 {
		t.Fatalf("crank counter on %d, want 1", me.CrankSprocket)
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == clock {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, clock, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate again: %v", err)
	}
	f145Settle(t, g, &f145Answers{cranks: [][]uuid.UUID{{depot}}, targets: []game.TargetRef{effectstest.FrCard(bear)}})
	if me.CrankSprocket != 2 {
		t.Fatalf("crank counter on %d, want 2", me.CrankSprocket)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("the cranked Arms Depot put no counters: %+v", c)
	}
}

// Chipper Chopper: sacrificing another artifact gives it two counters and
// an assemble; declining does neither.
func TestChipperChopperSacrificesAnArtifactToGrowAndAssemble(t *testing.T) {
	for _, sacrifice := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c2GiveDeck(g, me, 3)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		fodder := effectstest.PushCatalogPermanent(g, me.ID, "Ornament", "Artifact", "", false)
		before := len(g.Events)
		chop := effectstest.CastAndResolveCreature(t, g, "Chipper Chopper", "Artifact Creature — Cyborg Rigger", f145ChipperChop)
		if sacrifice {
			f145Settle(t, g, &f145Answers{sacrifice: [][]uuid.UUID{{fodder}}, options: []int{0}})
		} else {
			f145Settle(t, g, &f145Answers{sacrifice: [][]uuid.UUID{nil}})
		}
		c := effectstest.FindBattlefieldCardForTest(g, chop)
		ids, _ := c2Assembled(g, me.ID, before)
		if sacrifice {
			if c == nil || c.Counters[game.CounterPlusOne] != 2 || len(ids) != 1 {
				t.Fatalf("sacrificed: %+v, assembled %d", c, len(ids))
			}
			if effectstest.FindBattlefieldCardForTest(g, fodder) != nil {
				t.Error("the artifact was not sacrificed")
			}
		} else if c == nil || c.Counters[game.CounterPlusOne] != 0 || len(ids) != 0 || effectstest.FindBattlefieldCardForTest(g, fodder) == nil {
			t.Fatalf("declined: %+v, assembled %d", c, len(ids))
		}
	}
}

// Dictation Quillograph grants a loot on combat damage until end of turn.
func TestDictationQuillographGrantsALootOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f145Cranked(t, g, me, "Dictation Quillograph", f145Quillograph, effectstest.FrCard(bear))
	hand := len(me.Hand.Cards)
	effectstest.DealCombatDamageToPlayer(g, bear, them.ID, 2)
	f145Settle(t, g, &f145Answers{confirm: []bool{true}, discard: true})
	if len(me.Hand.Cards) != hand {
		t.Fatalf("hand %d, want %d (drew one, discarded one)", len(me.Hand.Cards), hand)
	}
	if len(me.Graveyard.Cards) != 1 {
		t.Fatalf("graveyard holds %d, want the discard", len(me.Graveyard.Cards))
	}
}

// Deadly Poison Sampler grants "destroy target creature that player
// controls" on combat damage to a player.
func TestDeadlyPoisonSamplerDestroysACreatureOfThePlayerHit(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 2, 2)
	f145Cranked(t, g, me, "Deadly Poison Sampler", f145PoisonSampler, effectstest.FrCard(bear))
	effectstest.DealCombatDamageToPlayer(g, bear, them.ID, 2)
	f145Settle(t, g, &f145Answers{targets: []game.TargetRef{effectstest.FrCard(foe)}})
	if effectstest.FindBattlefieldCardForTest(g, foe) != nil {
		t.Fatal("the foe survived")
	}
	if effectstest.FindBattlefieldCardForTest(g, mine) == nil {
		t.Fatal("the wrong creature died")
	}
}
