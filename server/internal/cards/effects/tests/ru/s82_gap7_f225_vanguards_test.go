package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f225_vanguards_test.go — the MTGO Vanguard avatars and Ral's
// Vanguard of batch f225 (S82 GAP7 #6479, seam S7-20, ADR 0232), each
// played from its real catalog entry while it sits in its owner's
// command zone (CR 902.7).

const (
	f225Ral       = "2e48b3d1-0853-409d-b455-ef8f4ec492a8"
	f225Akroma    = "eaa10dee-89da-43eb-b339-1cf59e488344"
	f225Arcanis   = "bdbe0932-3152-414d-b378-a10e766788d1"
	f225Overseer  = "362b3052-8893-41ff-9c5f-d6602177691a"
	f225AshlingP  = "f6c3facb-84ac-4dd9-bce9-6d2779c7f14e"
	f225AshlingE  = "c9c4dc2a-6696-4349-837f-8d17f2d5cf84"
	f225Birds     = "3a51a1e3-bb9f-4464-8878-22c1698b8db3"
	f225Bosh      = "311ed4d8-1713-4a77-a9a7-b9dad7c10b1f"
	f225Braids    = "f8a02f35-7846-40bc-960e-11198b314fb8"
	f225Chronatog = "e106a9f6-8df7-429e-a1ae-e3f3ae1520a3"
)

func TestF225VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f225Ral: "Ral's Vanguard", f225Akroma: "Akroma, Angel of Wrath Avatar",
		f225Arcanis: "Arcanis, the Omnipotent Avatar", f225Overseer: "Arcbound Overseer Avatar",
		f225AshlingP: "Ashling the Pilgrim Avatar", f225AshlingE: "Ashling, the Extinguisher Avatar",
		f225Birds: "Birds of Paradise Avatar", f225Bosh: "Bosh, Iron Golem Avatar",
		f225Braids: "Braids, Conjurer Adept Avatar", f225Chronatog: "Chronatog Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "At the beginning of your upkeep, you may put a +1/+1 counter on target
// creature you control." and "... a charge counter on target permanent you
// control." — two separate triggers, each its own "you may".
func TestF225ArcboundOverseerAvatarPutsCountersAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f225Overseer, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	f225ToUpkeep(t, g, 0)
	f225Settle(t, g, me.ID, bear)
	if n := effectstest.CounterCountOf(t, g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("the Bear has %d +1/+1 counters, want 1", n)
	}
	if n := effectstest.CounterCountOf(t, g, bear, game.CounterCharge); n != 1 {
		t.Errorf("the Bear has %d charge counters, want 1", n)
	}
}

// "{2}: ... deals 1 damage to each creature and each player."
func TestF225AshlingThePilgrimAvatarPingsEveryone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f225AshlingP, -1, 6)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	myLife, oppLife := me.Life, opp.Life
	effectstest.B06AddMana(me, "R", "R")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife-1 || opp.Life != oppLife-1 {
		t.Errorf("life %d/%d, want %d/%d", me.Life, opp.Life, myLife-1, oppLife-1)
	}
	if g.Battlefield.Contains(theirs) {
		t.Errorf("the 1/1 survived")
	}
	if !g.Battlefield.Contains(mine) {
		t.Errorf("the 2/2 died")
	}
}

// "Lands you control have '{T}: Add one mana of any color.'"
func TestF225BirdsOfParadiseAvatarMakesYourLandsAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f225Birds, 0, -3)
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wastes", TypeLine: "Basic Land", Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wastes", TypeLine: "Basic Land", Owner: opp.ID, Controller: opp.ID})
	if effectstest.GrantedManaRowsOf(g, mine) == 0 {
		t.Errorf("my land has no granted mana ability")
	}
	if effectstest.GrantedManaRowsOf(g, theirs) != 0 {
		t.Errorf("an opponent's land has a granted mana ability")
	}
}

// "{X}, Sacrifice an artifact with mana value X: ... deals X damage to any
// target."
func TestF225BoshIronGolemAvatarSacrificesAnArtifactForDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f225Bosh, 0, -2)
	three := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	two := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Pebble", TypeLine: "Artifact", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	tgt := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: tgt, SacrificeIDs: []uuid.UUID{two}}); err == nil {
		t.Fatal("sacrificed a mana value 2 artifact for X=3")
	}
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: tgt, SacrificeIDs: []uuid.UUID{three}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
	if g.Battlefield.Contains(three) {
		t.Errorf("the artifact was not sacrificed")
	}
}

// "You have no maximum hand size. {0}: Draw three cards. You skip your next
// turn. Activate only once each turn."
func TestF225ChronatogAvatarDrawsThreeAndSkipsATurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f225Chronatog, -1, 1)
	effectstest.CeSeedLibrary(g, me.ID, 6)
	before := me.Hand.Size()
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 3 {
		t.Fatalf("drew %d, want 3", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Errorf("activated twice in one turn")
	}
}

// f225Settle answers every target pick with the Bear, says yes to every
// "you may", and passes priority until nothing is left waiting.
func f225Settle(t *testing.T, g *game.Game, who, pick uuid.UUID) {
	t.Helper()
	for i := 0; i < 24; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == who {
				if err := g.ResolveConfirm(c.ID, who, true); err != nil {
					t.Fatalf("ResolveConfirm: %v", err)
				}
				answered = true
				break
			}
			if c != nil && c.Kind == game.PendingChoiceTriggerOrder && c.Chooser == who {
				if err := g.ResolveTriggerOrder(c.ID, who, append([]uuid.UUID(nil), c.TriggerOrderIDs...)); err != nil {
					t.Fatalf("ResolveTriggerOrder: %v", err)
				}
				answered = true
				break
			}
		}
		if answered {
			continue
		}
		if p := effectstest.LatestPickTarget(g, who); p != nil {
			if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: pick}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			continue
		}
		if c := effectstest.AssistCardTriggerPrompt(g, who); c != nil {
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		for _, c := range g.PendingChoices {
			t.Logf("before pass: %v chooser %v who %v", c.Kind, c.Chooser, who)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, c := range g.PendingChoices {
		t.Logf("pending %v chooser %v", c.Kind, c.Chooser)
	}
	t.Fatalf("the stack did not settle (stack %d)", g.Stack.Size())
}

// f225ToUpkeep walks to the named seat's next upkeep. An upkeep trigger that
// is waiting on its target makes the last step report an unanswered prompt;
// that is the moment this stops, with the prompt open.
func f225ToUpkeep(t *testing.T, g *game.Game, seat int) {
	t.Helper()
	for i := 0; i < 300; i++ {
		_, err := g.AdvanceStep()
		if g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == seat {
			return
		}
		if err != nil && g.Turn.ActiveSeat == seat && len(g.PendingChoices) > 0 {
			return
		}
		if err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	t.Fatalf("never reached upkeep of seat %d", seat)
}

const (
	f225Bolt       = "4457ed35-7c10-48c8-9776-456485fdf070"
	f225Divination = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
	f225Bear       = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
)

// "If an instant or sorcery spell you cast would cause you to draw one or
// more cards, draw an additional card." — Divination draws three, not two.
func TestF225RalsVanguardDrawsOneMoreForYourInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f225Ral, 1, -5)
	effectstest.CeSeedLibrary(g, me.ID, 10)
	effectstest.CeSeedLibrary(g, opp.ID, 10)
	effectstest.AdvanceToMain(t, g)
	before := me.Hand.Size()
	effectstest.CastFromSeat(t, g, me, "Divination", "Sorcery", f225Divination, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 3 {
		t.Errorf("Divination drew %d cards, want 3", got)
	}
}

// "... it deals 1 additional damage to that permanent or player."
func TestF225RalsVanguardAddsOneDamageToYourInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f225Ral, 1, -5)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	effectstest.CastFromSeat(t, g, me, "Lightning Bolt", "Instant", f225Bolt, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-4 {
		t.Errorf("Lightning Bolt left the opponent at %d, want %d", opp.Life, life-4)
	}
	// An opponent's Bolt at me is not boosted.
	myLife := me.Life
	effectstest.CastFromSeat(t, g, opp, "Lightning Bolt", "Instant", f225Bolt, []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife-3 {
		t.Errorf("an opponent's Bolt left me at %d, want %d", me.Life, myLife-3)
	}
}

// "{5}: Destroy all nonland permanents. Activate only once and only during
// your turn."
func TestF225AshlingTheExtinguisherAvatarWipesTheNonlandsOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f225AshlingE, 1, -3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wastes", TypeLine: "Basic Land", Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "R", "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for {4}")
	}
	effectstest.B06AddMana(me, "R")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Errorf("a nonland permanent survived")
	}
	if !g.Battlefield.Contains(land) {
		t.Errorf("a land was destroyed")
	}
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Errorf("activated a second time")
	}
}

func TestF225AshlingTheExtinguisherAvatarOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f225AshlingE, 1, -3)
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Errorf("activated during an opponent's turn")
	}
}

// "{X}, Return a creature you control with mana value X to its owner's
// hand: Draw a number of cards chosen at random between 0 and X. X can't be
// 0."
func TestF225ArcanisAvatarReturnsAMatchingCreatureAndDrawsZeroToX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f225Arcanis, 1, -3)
	effectstest.CeSeedLibrary(g, me.ID, 20)
	two := effectstest.ApcB1Push(g, me.ID, "Two Drop", "Creature — Bear", "", "{1}{G}", 2, 2)
	three := effectstest.ApcB1Push(g, me.ID, "Three Drop", "Creature — Bear", "", "{2}{G}", 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "U", "U", "U", "U")
	ret := func(id uuid.UUID, x int) game.ActivateAbilityParams {
		return game.ActivateAbilityParams{Strict: true, XValue: x, ReturnIDs: []uuid.UUID{id}}
	}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, ret(three, 2)); err == nil {
		t.Fatal("returned a mana value 3 creature for X=2")
	}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, ret(two, 0)); err == nil {
		t.Fatal("activated with X=0")
	}
	before := me.Hand.Size()
	effectstest.B16Activate(t, g, me.ID, v, 0, ret(two, 2))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(two) {
		t.Error("the creature was not returned")
	}
	// The returned creature is in hand, plus 0, 1 or 2 drawn.
	if got := me.Hand.Size() - before; got < 1 || got > 3 {
		t.Errorf("hand grew by %d, want 1 to 3", got)
	}
}

// "Whenever a creature you control enters, it gains two abilities chosen at
// random from among flying, first strike, trample, haste, protection from
// black, protection from red, and vigilance."
func TestF225AkromaAvatarGivesAnEnteringCreatureTwoAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f225Akroma, 1, 7)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastFromSeat(t, g, me, "Grizzly Bears", "Creature — Bear", f225Bear, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("the creature did not enter")
	}
	n := 0
	for _, kw := range []string{"flying", "first strike", "trample", "haste", "protection from black", "protection from red", "vigilance"} {
		if effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
			n++
		}
	}
	if n != 2 {
		t.Errorf("the creature has %d of the seven abilities, want exactly 2", n)
	}
}

// "{2}: Each player may put a land card from their hand onto the battlefield
// tapped." and the creature one, sorcery speed.
func TestF225BraidsAvatarLetsEachPlayerPutCardsOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f225Braids, 0, 3)
	myLand := effectstest.PushHandCardOfType(me, "My Land", "Basic Land")
	oppLand := effectstest.PushHandCardOfType(opp, "Their Land", "Basic Land")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "G", "G")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, me.ID, myLand)
	effectstest.SlChoose(t, g, opp.ID, oppLand)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{myLand, oppLand} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("a land stayed in hand")
			continue
		}
		if c := effectstest.FindCardAnywhere(t, g, id); !c.Tapped {
			t.Errorf("%s entered untapped", c.Name)
		}
	}
}
