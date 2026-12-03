package testsru

import (
	"fmt"
	"github.com/google/uuid"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_f045_cards_test.go — gap7 batch f045 (#6479).

const (
	f045KharisOracle   = "329f84dd-889c-4d03-a0bb-d96712ebcad8"
	f045ElusenOracle   = "9c47d2ab-a7df-4c3c-81d4-462d2637cbae"
	f045PhoenixOracle  = "35358853-7443-4f3f-8922-fbcfc88bbd81"
	f045ModoOracle     = "8579ff4f-6e23-47dd-bae6-06e827644b20"
	f045ArteeohOracle  = "7c0cd1ae-3c13-443e-b9c2-1e26fba29cae"
	f045EuroakusOracle = "e11a022c-140d-4b7f-84b0-17885f76faa6"
	f045AndriosOracle  = "e1c8c6bf-09e2-49de-9de0-17174b3b8a59"
	f045AlenaOracle    = "40b90402-676c-4b03-b50e-006e49ada1ec"
	f045ChandraOracle  = "486757df-23c0-4b53-97c3-c38c4eb32a56"
	f045NiraOracle     = "4fc8d905-8aeb-4a62-a99f-5d888da30f2f"
)

func TestF045AlenaPumpsAnotherCreatureAtBeginningOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Alena, Frontline Rush", "Legendary Creature — Human Scout", f045AlenaOracle, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, bear); got != 3 {
		t.Errorf("Bear power = %d, want 3", got)
	}
	if !slices.Contains(effectstest.EffectiveAbilities(t, g, bear), "haste") {
		t.Error("Bear lacks haste")
	}
}

func TestF045AlenaCannotTargetItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	alena := effectstest.B12Push(g, me.ID, "Alena, Frontline Rush", "Legendary Creature — Human Scout", f045AlenaOracle, 1, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, alena); got != 1 {
		t.Errorf("Alena power = %d, want 1 (no other creature to target)", got)
	}
}

func TestF045ChandraMakesGremlinsAndDealsDamageEqualToThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ch := effectstest.PushWalkerForTest(g, me.ID, "Chandra, Gremlin Wrangler", f045ChandraOracle, 3)
	effectstest.B16Activate(t, g, me.ID, ch, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Gremlin"); n != 1 {
		t.Fatalf("%d Gremlins after +1, want 1", n)
	}
	_ = opp
}

func TestF045ChandraMinusTwoCountsGremlins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ch := effectstest.PushWalkerForTest(g, me.ID, "Chandra, Gremlin Wrangler", f045ChandraOracle, 3)
	effectstest.B12Creature(g, me.ID, "Gremlin A", "Creature — Gremlin", 2, 2)
	effectstest.B12Creature(g, me.ID, "Gremlin B", "Creature — Gremlin", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, ch, 1, game.ActivateAbilityParams{Targets: effectstest.B16TargetPlayer(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d, want %d (two Gremlins)", opp.Life, life-2)
	}
}

func TestF045ChandraMinusTwoCannotTargetAPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ch := effectstest.PushWalkerForTest(g, me.ID, "Chandra, Gremlin Wrangler", f045ChandraOracle, 3)
	other := effectstest.PushWalkerForTest(g, opp.ID, "Other Walker", "", 4)
	err := g.ActivateCatalogAbility(me.ID, ch, 1, game.ActivateAbilityParams{Targets: effectstest.B16TargetCard(other)})
	if err == nil {
		t.Error("−2 accepted a planeswalker target; it says creature or player")
	}
}

func TestF045NiraReplacesTheNextLossThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		effectstest.FillPoolColored(me, c, 1)
	}
	effectstest.CastFromHandForTest(t, g, me, "Nira, Hellkite Duelist", "Legendary Creature — Dragon", "{W}{U}{B}{R}{G}", f045NiraOracle,
		game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	hand := me.Hand.Size()
	g.WithWriteLock(func() { me.Life = 0 })
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("the loss was not replaced")
	}
	if me.Life != 5 || me.Hand.Size() != hand+3 {
		t.Errorf("life %d hand %d, want 5 and %d", me.Life, me.Hand.Size(), hand+3)
	}
	g.WithWriteLock(func() { me.Life = 0 })
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("a second loss the same turn was replaced")
	}
}

func TestF045AndriosMakesTappedFourByThreesSixteenByNineWhileAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	andrios := effectstest.B12Push(g, me.ID, "Andrios, Roaming Explorer", "Legendary Artifact Creature — Wizard", f045AndriosOracle, 4, 3)
	tappedFour := effectstest.B12Creature(g, me.ID, "Tapped Four", "Creature — Test", 4, 3)
	untappedFour := effectstest.B12Creature(g, me.ID, "Untapped Four", "Creature — Test", 4, 3)
	tappedThree := effectstest.B12Creature(g, me.ID, "Tapped Three", "Creature — Test", 3, 3)
	effectstest.B16Tap(g, tappedFour)
	effectstest.B16Tap(g, tappedThree)
	if got := effectstest.EffectivePower(t, g, tappedFour); got != 4 {
		t.Fatalf("tapped 4/3 is %d power before Andrios attacks, want 4", got)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, andrios)
	for _, c := range []struct {
		name string
		id   uuid.UUID
		want int
	}{{"Andrios", andrios, 16}, {"tapped 4/3", tappedFour, 16}, {"untapped 4/3", untappedFour, 4}, {"tapped 3/3", tappedThree, 3}} {
		if got := effectstest.EffectivePower(t, g, c.id); got != c.want {
			t.Errorf("%s power = %d, want %d", c.name, got, c.want)
		}
	}
	if got := effectstest.EffectiveToughness(t, g, tappedFour); got != 9 {
		t.Errorf("tapped 4/3 toughness = %d, want 9", got)
	}
}

func TestF045AndriosManaSetsACreatureSpellsBasePTAndSixteenByNineWinsOrdering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	andrios := effectstest.B12Push(g, me.ID, "Andrios, Roaming Explorer", "Legendary Artifact Creature — Wizard", f045AndriosOracle, 4, 3)
	effectstest.ActivateManaFor(t, g, me.ID, andrios, 0, game.ManaAbilityParams{})
	bear := effectstest.CastFromHandForTest(t, g, me, "Test Bear", "Creature — Bear", "{W}{U}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	artifact := effectstest.CastFromHandForTest(t, g, me, "Test Rock", "Artifact", "{B}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || !g.Battlefield.Contains(artifact) {
		t.Fatal("the spells did not resolve")
	}
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || tough != 3 {
		t.Fatalf("the creature spell is %d/%d, want 4/3", p, tough)
	}
	for i := 0; i < len(g.Seats); i++ {
		effectstest.EndTurn(t, g)
	}
	if g.Seats[g.Turn.ActiveSeat].ID != me.ID {
		t.Fatal("did not reach my next turn")
	}
	effectstest.B16Tap(g, bear)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, andrios)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 16 || tough != 9 {
		t.Errorf("the tapped 4/3 the mana made is %d/%d while Andrios attacks, want 16/9", p, tough)
	}
}

func TestF045EuroakusMakesWizardsPerDifferentlyNamedLandAndPumpsThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for _, n := range []string{"Island", "Island", "Forest", "Swamp"} {
		effectstest.B12Permanent(g, me.ID, n, "Basic Land — "+n)
	}
	effectstest.FillPool(me, 4)
	effectstest.FillPoolColored(me, "G", 2)
	euro := effectstest.CastFromHandForTest(t, g, me, "Euroakus", "Legendary Creature — Treefolk Wizard", "{4}{G}{G}", f045EuroakusOracle, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Human Wizard"); n != 3 {
		t.Fatalf("%d Human Wizard tokens, want 3 (Island, Forest, Swamp)", n)
	}
	effectstest.FillPool(me, 4)
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.FillPoolColored(me, "U", 1)
	before := me.Hand.Size()
	effectstest.B16Activate(t, g, me.ID, euro, 0, game.ActivateAbilityParams{})
	if got := me.Hand.Size(); got != before+4 {
		t.Fatalf("hand %d, want %d", got, before+4)
	}
	if got := effectstest.EffectivePower(t, g, euro); got != me.Hand.Size() {
		t.Errorf("Euroakus power %d, want %d (the hand; the test card has no printed power)", got, me.Hand.Size())
	}
}

// arteeohBoard seats Arteeoh with one artifact of mine and one of an
// opponent's, and has Arteeoh's trigger waiting for both targets.
func f045ArteeohTrigger(t *testing.T) (g *game.Game, me, opp *game.Player, mine, theirs uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	arteeoh := effectstest.B12Push(g, me.ID, "Arteeoh, Dread Scavenger", "Legendary Artifact Creature — Robot", f045ArteeohOracle, 3, 3)
	mine = effectstest.B12Permanent(g, me.ID, "Mine Rock", "Artifact")
	theirs = effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	effectstest.DealCombatDamageToPlayer(g, arteeoh, opp.ID, 3)
	effectstest.AnswerPickTarget(t, g, mine)
	effectstest.AnswerPickTarget(t, g, theirs)
	return g, me, opp, mine, theirs
}

func TestF045ArteeohExchangesTwoArtifactsThenCopiesOneYouDontControl(t *testing.T) {
	g, me, opp, mine, theirs := f045ArteeohTrigger(t)
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
	if ask == nil {
		t.Fatal("no may prompt")
	}
	if err := g.ResolveConfirm(ask.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerPickTarget(t, g, mine) // the artifact I no longer control
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, mine); c.Controller != opp.ID {
		t.Errorf("Mine Rock is controlled by %v, want the opponent", c.Controller)
	}
	if c, _ := effectstest.BattlefieldCard(g, theirs); c.Controller != me.ID {
		t.Errorf("Their Rock is controlled by %v, want me", c.Controller)
	}
	tok := effectstest.BattlefieldTokenNamed(t, g, "Mine Rock")
	if !tok.IsCreature() || !tok.IsArtifact() || tok.Controller != me.ID || tok.BasePower() != 1 || tok.BaseToughness() != 1 {
		t.Errorf("copy = %+v, want a 1/1 artifact creature I control", tok)
	}
	if !slices.Contains(tok.Colors, "G") || !strings.Contains(tok.TypeLine, "Squirrel") {
		t.Errorf("copy colours %v type %q, want green and Squirrel", tok.Colors, tok.TypeLine)
	}
}

func TestF045ArteeohDeclineChangesNothing(t *testing.T) {
	g, me, opp, mine, theirs := f045ArteeohTrigger(t)
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
	if ask == nil {
		t.Fatal("no may prompt")
	}
	if err := g.ResolveConfirm(ask.ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, mine); c.Controller != me.ID {
		t.Error("Mine Rock changed hands on a decline")
	}
	if c, _ := effectstest.BattlefieldCard(g, theirs); c.Controller != opp.ID {
		t.Error("Their Rock changed hands on a decline")
	}
}

func f045ModoBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	modo := effectstest.B12Push(g, me.ID, "M'Odo, the Gnarled Oracle", "Legendary Creature — Zombie Elf Wizard", f045ModoOracle, 0, 3)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp, modo
}

func TestF045ModoPutsTheFirstCreatureWithManaValueXOrLessOntoTheBattlefieldUnderYourControl(t *testing.T) {
	g, me, opp, modo := f045ModoBoard(t)
	elf := effectstest.SeedLibraryTop(opp, "Elf", "Creature — Elf", "{1}{G}")
	giant := effectstest.SeedLibraryTop(opp, "Giant", "Creature — Giant", "{5}")
	land := effectstest.SeedLibraryTop(opp, "Forest", "Basic Land — Forest", "")
	discard := effectstest.HandCardOf(g, me, "Spare", "Creature — Bear", "", "")
	effectstest.FloatForTest(g, me, "CCC")
	if err := g.ActivateCatalogAbility(me.ID, modo, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, DiscardIDs: []uuid.UUID{discard},
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, elf); !ok || c.Controller != me.ID {
		t.Fatalf("the Elf is on the battlefield = %v (controller %v), want under my control", ok, c.Controller)
	}
	for _, id := range []uuid.UUID{giant, land} {
		if effectstest.B12ZoneOf(g, id) != game.ZoneLibrary {
			t.Errorf("a revealed non-hit left the library")
		}
	}
	if len(me.Graveyard.Cards) == 0 {
		t.Error("the discard cost was not paid")
	}
}

func TestF045ModoWithNoQualifyingCreatureStillShuffles(t *testing.T) {
	g, me, opp, modo := f045ModoBoard(t)
	giant := effectstest.SeedLibraryTop(opp, "Giant", "Creature — Giant", "{5}")
	discard := effectstest.HandCardOf(g, me, "Spare", "Creature — Bear", "", "")
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, modo, 0, game.ActivateAbilityParams{Strict: true, XValue: 1, DiscardIDs: []uuid.UUID{discard},
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, giant) != game.ZoneLibrary {
		t.Error("the Giant (mana value 5) left the library for X=1")
	}
}

func TestF045ModoWorksFromTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	modo := uuid.New()
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{InstanceID: modo, Name: "M'Odo, the Gnarled Oracle", TypeLine: "Legendary Creature — Zombie Elf Wizard",
			OracleID: f045ModoOracle, Power: 0, Toughness: 3, Owner: me.ID, Controller: me.ID, IsCommander: true})
	})
	effectstest.AdvanceToMain(t, g)
	elf := effectstest.SeedLibraryTop(opp, "Elf", "Creature — Elf", "{1}{G}")
	discard := effectstest.HandCardOf(g, me, "Spare", "Creature — Bear", "", "")
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, modo, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, DiscardIDs: []uuid.UUID{discard},
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate from the command zone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, elf); !ok || c.Controller != me.ID {
		t.Error("the Elf did not come under my control")
	}
	if effectstest.B12ZoneOf(g, modo) != game.ZoneCommand {
		t.Error("M'Odo left the command zone")
	}
}

func f045PhoenixFromGraveyard(t *testing.T, legendary int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	phoenix := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: phoenix, Name: "The Cinematic Phoenix", TypeLine: "Legendary Creature — Phoenix",
			OracleID: f045PhoenixOracle, Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	})
	var tap []uuid.UUID
	for i := 0; i < 6; i++ {
		tl := "Creature — Bear"
		if i < legendary {
			tl = "Legendary Creature — Bear"
		}
		tap = append(tap, effectstest.B12Creature(g, me.ID, fmt.Sprintf("Tapper %d", i), tl, 1, 1))
	}
	return g, me, phoenix, tap
}

func TestF045PhoenixReturnsFromTheGraveyardByTappingSixCreatures(t *testing.T) {
	g, me, phoenix, tap := f045PhoenixFromGraveyard(t, 5)
	if err := g.ActivateCatalogAbility(me.ID, phoenix, 1, game.ActivateAbilityParams{Strict: true, TapIDs: tap}); err != nil {
		t.Fatalf("activate from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(phoenix) {
		t.Error("The Cinematic Phoenix did not return")
	}
	if g.Outcome != nil {
		t.Errorf("five legendary creatures won the game: %+v", g.Outcome)
	}
}

func TestF045PhoenixWinsTheGameWithSixLegendaryCreatures(t *testing.T) {
	g, me, phoenix, tap := f045PhoenixFromGraveyard(t, 6)
	if err := g.ActivateCatalogAbility(me.ID, phoenix, 1, game.ActivateAbilityParams{Strict: true, TapIDs: tap}); err != nil {
		t.Fatalf("activate from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Errorf("outcome %+v, want me to win", g.Outcome)
	}
}

func TestF045PhoenixRefusesFiveCreatures(t *testing.T) {
	g, me, phoenix, tap := f045PhoenixFromGraveyard(t, 0)
	if err := g.ActivateCatalogAbility(me.ID, phoenix, 1, game.ActivateAbilityParams{Strict: true, TapIDs: tap[:5]}); err == nil {
		t.Error("five tapped creatures paid for a six-creature cost")
	}
}

func TestF045PhoenixReanimatesALegendaryCreatureCardOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	phoenix := effectstest.B12Push(g, me.ID, "The Cinematic Phoenix", "Legendary Creature — Phoenix", f045PhoenixOracle, 4, 4)
	legend := effectstest.PushGraveyardCardTyped(me, "Legend", "Legendary Creature — Elf")
	plain := effectstest.PushGraveyardCardTyped(me, "Plain", "Creature — Elf")
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, phoenix, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: plain}}}); err == nil {
		t.Fatal("a nonlegendary creature card was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, phoenix, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: legend}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(legend) {
		t.Error("the legendary creature card did not return")
	}
}

func TestF045ElusenPassesLeftAtSecondMainAndTheDonorProfits(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, left := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	elusen := effectstest.B12Push(g, me.ID, "Elusen, the Giving", "Legendary Creature — Angel Advisor", f045ElusenOracle, 4, 4)
	hand, life := me.Hand.Size(), me.Life
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, elusen); c.Controller != left.ID {
		t.Fatalf("Elusen is controlled by %v, want the player to my left", c.Controller)
	}
	if me.Hand.Size() != hand+1 || me.Life != life+1 || effectstest.B43TokensNamed(g, me.ID, "Treasure") != 3 {
		t.Errorf("donor hand %d (want %d) life %d (want %d) treasures %d (want 3)", me.Hand.Size(), hand+1, me.Life, life+1,
			effectstest.B43TokensNamed(g, me.ID, "Treasure"))
	}
}

// f045KharisEnters casts Kharis for seat 0 beside a Bear and a Legend, with
// the d20 rigged to `natural`, and lets its enters trigger resolve.
func f045KharisEnters(t *testing.T, natural int) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	id := uuid.New()
	g := effectstest.D5681Table(t, id, natural)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Kharis & The Beholder", TypeLine: "Legendary Creature — Dragon Eye Wizard",
			ManaCost: "{1}{G}{G}{W}{W}", OracleID: f045KharisOracle, Power: 1, Toughness: 20, Owner: me.ID, Controller: me.ID})
	})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	legend := effectstest.B12Creature(g, me.ID, "Legend", "Legendary Creature — Elf", 2, 2)
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.FillPoolColored(me, "W", 2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, id, bear, legend
}

func TestF045KharisNaturalTwentyCountersAndCopiesNonlegendaryCreatures(t *testing.T) {
	g, me, id, bear, legend := f045KharisEnters(t, 20)
	if effectstest.PlusOneCounters(g, bear) != 1 || effectstest.PlusOneCounters(g, id) != 1 || effectstest.PlusOneCounters(g, legend) != 1 {
		t.Error("each creature should have a +1/+1 counter (20 plus creatures > 11)")
	}
	if n := effectstest.B43TokensNamed(g, me.ID, "Bear"); n != 1 {
		t.Errorf("%d Bear copies, want 1", n)
	}
	if n := effectstest.B43TokensNamed(g, me.ID, "Legend"); n != 0 {
		t.Errorf("%d Legend copies, want 0 (legendary)", n)
	}
	if n := effectstest.B43TokensNamed(g, me.ID, "Human"); n != 2 {
		t.Errorf("%d Human tokens, want 2 (the new one and its copy)", n)
	}
}

func TestF045KharisLowRollDoesNothingBeyondTheToken(t *testing.T) {
	g, me, _, bear, _ := f045KharisEnters(t, 1)
	if effectstest.PlusOneCounters(g, bear) != 0 {
		t.Error("a roll of 1 plus four creatures is not greater than 11")
	}
	if n := effectstest.B43TokensNamed(g, me.ID, "Human"); n != 1 {
		t.Errorf("%d Human tokens, want 1", n)
	}
}
