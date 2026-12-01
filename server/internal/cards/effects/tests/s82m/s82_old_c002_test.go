package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	oldC002Frenetic   = "b1af4207-e546-4bde-950b-3234dfffe278"
	oldC002Glowrider  = "aaf825b0-af0f-47a0-8b00-85f0614cef5d"
	oldC002Piledriver = "4d74d12b-1ffb-482f-8bac-635a8d4d32e9"
	oldC002Homing     = "34b4d137-780b-446c-8cdd-fd1673180971"
	oldC002Karona     = "9ea1f10c-5ceb-4ac0-84c6-29046dea649a"
	oldC002Leaf       = "9416fd24-15a2-46d0-8b5f-55f5e7b65465"
	oldC002Llawan     = "55f9a9a2-2842-4555-8b54-03aebc8d6fb8"
	oldC002Magma      = "008ac258-763c-4379-bfcd-b9cc4d7296dd"
	oldC002Memnarch   = "52d8e70b-7e94-4e17-811f-70afe39ff9bd"
	oldC002Mesmeric   = "21c82044-6e16-4e41-a6d0-e4d7cb42f37c"
)

func TestOldC002CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC002Frenetic: "Frenetic Sliver", oldC002Glowrider: "Glowrider", oldC002Piledriver: "Goblin Piledriver",
		oldC002Homing: "Homing Sliver", oldC002Karona: "Karona, False God", oldC002Leaf: "Leaf-Crowned Elder",
		oldC002Llawan: "Llawan, Cephalid Empress", oldC002Magma: "Magma Sliver", oldC002Memnarch: "Memnarch",
		oldC002Mesmeric: "Mesmeric Sliver",
	} {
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

func TestOldC002GlowriderTaxesEveryNoncreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, opp.ID, "Glowrider", "Creature — Human Cleric", oldC002Glowrider, 2, 1)
	bolt := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle,
		ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{R}")
	targets := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Targets: targets, Strict: true}); err == nil {
		t.Fatal("a noncreature spell was cast for its printed cost under Glowrider")
	}
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Targets: targets, Strict: true}); err != nil {
		t.Fatalf("with the extra {1} paid: %v", err)
	}
}

func TestOldC002PiledriverGrowsForEveryOtherAttackingGoblin(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	p := effectstest.B12Push(g, me.ID, "Goblin Piledriver", "Creature — Goblin Warrior", oldC002Piledriver, 1, 2)
	g1 := effectstest.B12Creature(g, me.ID, "Goblin A", "Creature — Goblin", 1, 1)
	g2 := effectstest.B12Creature(g, me.ID, "Goblin B", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, p, "protection from blue") {
		t.Error("Piledriver has no protection from blue")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{p, g1, g2, bear} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, p); got != 5 {
		t.Fatalf("Piledriver has power %d attacking with two other Goblins and a Bear, want 1+2*2 = 5", got)
	}
}

func TestOldC002LlawanBouncesOpposingBlueCreaturesAndBansTheirBlueCreatureSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	blueTheirs := effectstest.B31Push(g, opp.ID, "Their Merfolk", "Creature — Merfolk", "", "{U}", 1, 1, "U")
	redTheirs := effectstest.B31Push(g, opp.ID, "Their Goblin", "Creature — Goblin", "", "{R}", 1, 1, "R")
	blueMine := effectstest.B31Push(g, me.ID, "My Merfolk", "Creature — Merfolk", "", "{U}", 1, 1, "U")
	llawan := effectstest.CastAndResolveCreature(t, g, "Llawan, Cephalid Empress", "Legendary Creature — Octopus Noble", oldC002Llawan)
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(blueTheirs); z == nil || z.Kind != game.ZoneHand {
		t.Errorf("the opponent's blue creature is in %v, want their hand", z)
	}
	if !g.Battlefield.Contains(redTheirs) || !g.Battlefield.Contains(blueMine) {
		t.Error("a creature that is not an opponent's blue creature was bounced")
	}
	spec, _ := effects.Lookup(oldC002Llawan)
	src := effectstest.B12Card(t, g, llawan)
	blue := game.Card{Name: "Blue Bear", TypeLine: "Creature — Bear", Colors: []string{"U"}}
	red := game.Card{Name: "Red Bear", TypeLine: "Creature — Bear", Colors: []string{"R"}}
	blueSpell := game.Card{Name: "Blue Sorcery", TypeLine: "Sorcery", Colors: []string{"U"}}
	forbids := func(who uuid.UUID, c game.Card) bool {
		var out bool
		g.WithWriteLock(func() {
			out = spec.CastRestrictions[0].Forbids(game.CastQuery{Game: g, Card: c, Controller: who, Source: src})
		})
		return out
	}
	if !forbids(opp.ID, blue) {
		t.Error("an opponent may cast a blue creature spell")
	}
	if forbids(opp.ID, red) || forbids(opp.ID, blueSpell) {
		t.Error("an opponent is stopped from a spell that is not a blue creature spell")
	}
	if forbids(me.ID, blue) {
		t.Error("Llawan's controller is stopped from casting a blue creature spell")
	}
}

func TestOldC002MagmaSliverCountsEverySliverOnTheTable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	m := effectstest.B12Push(g, me.ID, "Magma Sliver", "Creature — Sliver", oldC002Magma, 3, 3)
	other := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(other)}); err != nil {
		t.Fatalf("activate the granted ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, other); got != 3 {
		t.Fatalf("their Sliver has power %d, want 1 + 2 Slivers", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(other)}); err == nil {
		t.Fatal("the tap ability was activated twice")
	}
}

func TestOldC002MemnarchMakesArtifactsAndTakesThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	m := effectstest.B12Push(g, me.ID, "Memnarch", "Legendary Artifact Creature — Wizard", oldC002Memnarch, 4, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, m, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("took a non-artifact")
	}
	if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("first ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.B12Card(t, g, bear); !c.IsArtifact() || !c.IsCreature() {
		t.Fatalf("the Bear is %q, want an artifact creature", c.TypeLine)
	}
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, m, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("second ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.B12Card(t, g, bear); c.Controller != me.ID {
		t.Fatalf("the artifact Bear is controlled by %s, want its taker", c.Controller)
	}
}

func TestOldC002KaronaChangesHandsAtEveryUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	first := g.Turn.ActiveSeat
	me := g.Seats[first]
	next := g.Seats[(first+1)%4]
	k := effectstest.B12Push(g, me.ID, "Karona, False God", "Legendary Creature — Avatar", oldC002Karona, 5, 5)
	effectstest.TapForTest(t, g, k)
	for i := 0; i < 80 && !(g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat != first); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.B12Card(t, g, k)
	if c.Controller != g.Seats[g.Turn.ActiveSeat].ID {
		t.Fatalf("Karona is controlled by %s at seat %d's upkeep, want that player", c.Controller, g.Turn.ActiveSeat)
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, k); tapped {
		t.Error("Karona is still tapped after its upkeep trigger")
	}
	_ = next
}

func TestOldC002KaronaPumpsTheChosenTribeWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	k := effectstest.B12Push(g, me.ID, "Karona, False God", "Legendary Creature — Avatar", oldC002Karona, 5, 5)
	elf := effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf", 1, 1)
	theirElf := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(k, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	for name, tc := range map[string]struct {
		id   uuid.UUID
		want int
	}{"my Elf": {elf, 4}, "their Elf": {theirElf, 4}, "my Goblin": {goblin, 1}, "Karona": {k, 5}} {
		if got := effectstest.EffectivePower(t, g, tc.id); got != tc.want {
			t.Errorf("%s has power %d, want %d", name, got, tc.want)
		}
	}
}

func oldC002Frenetic1(t *testing.T) (won bool, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[g.Turn.ActiveSeat]
	id = effectstest.B12Push(g, me.ID, "Frenetic Sliver", "Creature — Sliver", oldC002Frenetic, 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if ask == nil {
		t.Fatal("no coin call was asked")
	}
	if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
		t.Fatalf("ResolveCoinCall: %v", err)
	}
	evs := effectstest.RandomEvents(g, game.EventFlipCoin)
	if len(evs) == 0 {
		t.Fatal("no coin was flipped")
	}
	return evs[len(evs)-1].Won, g, me, id
}

func TestOldC002FreneticSliverExilesAndReturnsOnAWinAndSacrificesOnALoss(t *testing.T) {
	var sawWin, sawLoss bool
	for i := 0; i < 40 && !(sawWin && sawLoss); i++ {
		won, g, me, id := oldC002Frenetic1(t)
		effectstest.PassPriorityAroundTable(t, g)
		if won {
			sawWin = true
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
				t.Fatalf("after a won flip the Sliver is in %v, want exile", z)
			}
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if n := effectstest.CountBattlefieldNamed(g, me.ID, "Frenetic Sliver"); n != 1 {
				t.Fatalf("%d Frenetic Slivers on the battlefield at the end step, want 1 (returned)", n)
			}
		} else {
			sawLoss = true
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
				t.Fatalf("after a lost flip the Sliver is in %v, want the graveyard", z)
			}
		}
	}
	if !sawWin || !sawLoss {
		t.Fatalf("never saw both outcomes: win %v loss %v", sawWin, sawLoss)
	}
}

func TestOldC002HomingSliverGivesEverySliverCardInHandSlivercycling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	mine := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: mine, Name: "Hand Sliver", TypeLine: "Creature — Sliver", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	theirs := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: theirs, Name: "Their Sliver", TypeLine: "Creature — Sliver", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Hand Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	hasCycling := func(id uuid.UUID) bool {
		var c game.Card
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			c, _ = g.LookupCardForEffect(id)
		})
		rows, _ := game.ActivatedAbilitiesWithOrigins(c)
		return len(rows) > 0
	}
	if hasCycling(mine) {
		t.Fatal("a Sliver card in hand has an ability before Homing Sliver is out")
	}
	effectstest.B12Push(g, opp.ID, "Homing Sliver", "Creature — Sliver", oldC002Homing, 2, 2)
	if !hasCycling(mine) || !hasCycling(theirs) {
		t.Error("a Sliver card in a player's hand did not get slivercycling")
	}
	if hasCycling(bear) {
		t.Error("a non-Sliver card got slivercycling")
	}
}

func TestOldC002MesmericSliverFatesealsOneOnEnteringAnySliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Mesmeric Sliver", "Creature — Sliver", oldC002Mesmeric, 2, 2)
	ids := effectstest.SeedLibrary(opp, "First", "Second")
	effectstest.CastAndResolveCreature(t, g, "Plain Sliver", "Creature — Sliver", "")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if top, err := opp.Library.Top(); err != nil || top.InstanceID == ids[0] {
		t.Fatalf("the looked-at card is still on top of an opponent's library")
	}
}

func oldC002ElderUpkeep(t *testing.T, topType string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Leaf-Crowned Elder", "Creature — Treefolk Shaman", oldC002Leaf, 3, 5)
	top := effectstest.SeedLibraryTop(me, "Top Card", topType, "{3}{G}")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, top
}

func TestOldC002LeafCrownedElderCastsASharedTypeTopCardFree(t *testing.T) {
	g, me, top := oldC002ElderUpkeep(t, "Creature — Shaman Wizard")
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, top)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, top, game.CastSpellParams{}); err != nil {
		t.Fatalf("casting the revealed card: %v", err)
	}
	if !g.Stack.Contains(top) {
		t.Error("the card is not on the stack")
	}
}

func TestOldC002LeafCrownedElderLeavesAnUnrevealedOrUnsharedCardOnTop(t *testing.T) {
	// Shares a type, but the player declines to reveal it.
	g, me, top := oldC002ElderUpkeep(t, "Creature — Treefolk")
	effectstest.AnswerConfirmFor(t, g, me, false)
	if c, err := me.Library.Top(); err != nil || c.InstanceID != top {
		t.Error("a card that was not revealed left the top of the library")
	}
	// Shares no type: nothing is asked.
	g2, me2, top2 := oldC002ElderUpkeep(t, "Creature — Bear")
	if c := effectstest.LatestChoiceOfKindFor(g2, game.PendingChoiceConfirm, me2.ID); c != nil {
		t.Error("a yes/no was asked about a card that shares no creature type")
	}
	if c, err := me2.Library.Top(); err != nil || c.InstanceID != top2 {
		t.Error("an unshared card left the top of the library")
	}
}
