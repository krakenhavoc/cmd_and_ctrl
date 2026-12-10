package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f232_vanguard_test.go — the vanguards of GAP7 batch f232 (S82 #6479,
// seam S7-20, ADR 0232), each played from its real catalog entry while it
// sits in its owner's command zone.

const (
	f232Teysa     = "0c1892ca-ca9c-4c5a-9db1-c100a7b67ea4"
	f232Tradewind = "25973db8-2056-4fe8-9aba-e35c942786f1"
	f232TwoHeaded = "6b4e6e53-d998-480e-bd2b-e0b89a6a5711"
	f232Nocturnus = "9427c8eb-0312-49f3-b351-5396b4e0dc0c"
	f232Viridian  = "37cfa6a7-a695-42d0-b2b0-27c6d6790460"
	f232Ashnod    = "094f6b9c-a3f0-4bb4-9973-b234143f449d"
	f232Barrin    = "3ff4189b-e9c2-4139-b9ab-4cdbaa1ba886"
	f232Crovax    = "f9831319-0f61-4b10-b5fb-163e6d5b54c6"
	f232Eladamri  = "d66efdde-c3e1-4195-85cb-2facf58b33f7"
	f232Ertai     = "51bee98e-b321-48cb-b8a2-c4ac7077b572"
)

func TestF232VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f232Teysa: "Teysa, Orzhov Scion Avatar", f232Tradewind: "Tradewind Rider Avatar",
		f232TwoHeaded: "Two-Headed Giant of Foriys Avatar", f232Nocturnus: "Vampire Nocturnus Avatar",
		f232Viridian: "Viridian Zealot Avatar", f232Ashnod: "Ashnod", f232Barrin: "Barrin",
		f232Crovax: "Crovax", f232Eladamri: "Eladamri", f232Ertai: "Ertai",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "Whenever a nontoken creature dies, create a 1/1 white Spirit creature
// token with flying." — any player's nontoken creature, never a token.
func TestF232TeysaOrzhovScionAvatarMakesSpiritsWhenNontokenCreaturesDie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f232Teysa, 0, -2)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Goblin", TypeLine: "Token Creature — Goblin",
		Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.B27Kill(g, token)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Spirit"); n != 0 {
		t.Fatalf("a token dying made %d Spirits", n)
	}
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, mine)
	effectstest.B27Kill(g, theirs)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Spirit"); n != 2 {
		t.Errorf("two nontoken deaths made %d Spirits for me, want 2", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, opp.ID, "Spirit"); n != 0 {
		t.Errorf("the opponent got %d Spirits", n)
	}
}

// "{3}: Each player returns a permanent they control to its owner's hand
// unless they pay 2 life." — each player in turn order is asked; one who pays
// keeps everything, one who doesn't returns a permanent they pick (the only
// one without asking), one with nothing returns nothing; a player who can't
// pay 2 life returns one without being asked.
func TestF232TradewindRiderAvatarReturnsPermanentsUnlessPlayersPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, o1, o2, o3 := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	v := effectstest.GiveVanguard(t, g, me, f232Tradewind, 1, 4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	solo := effectstest.B12Creature(g, o1.ID, "Solo", "Creature — Bear", 2, 2)
	a := effectstest.B12Creature(g, o2.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, o2.ID, "B", "Creature — Bear", 2, 2)
	o3.Life = 1
	_ = o3
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "U", "U")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for {2}")
	}
	effectstest.B06AddMana(me, "U")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	// Me first (the active player): pay.
	life := me.Life
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if me.Life != life-2 {
		t.Errorf("my life %d → %d, want 2 paid", life, me.Life)
	}
	// The next player: don't pay; their one permanent returns without a pick.
	effectstest.AnswerPayUnless(t, g, o1.ID, false)
	// The third: don't pay; two permanents to pick between.
	effectstest.AnswerPayUnless(t, g, o2.ID, false)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, o2.ID)
	if p == nil {
		t.Fatal("no pick for the player with two permanents")
	}
	if err := g.ResolveOwnPermanents(p.ID, o2.ID, []uuid.UUID{b}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	// o3 has 1 life and nothing on the battlefield: nobody to ask.
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, o3.ID) {
		t.Error("a player who can't pay 2 life was asked to")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("I paid and still lost my permanent")
	}
	if g.Battlefield.Contains(solo) || !o1.Hand.Contains(solo) {
		t.Error("the single permanent did not return")
	}
	if !g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !o2.Hand.Contains(b) {
		t.Error("the picked permanent did not return, or the other one did")
	}
}

// "Creatures you control have menace. Each creature you control can block an
// additional creature each combat." — mine only.
func TestF232TwoHeadedGiantOfForiysAvatarGivesMenaceAndExtraBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f232TwoHeaded, 1, -4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "menace") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "menace") {
		t.Error("menace is not on exactly my creature")
	}
	if got := effectstest.MbCapacity(t, g, mine); got != 2 {
		t.Errorf("my creature can block %d, want 2", got)
	}
	if got := effectstest.MbCapacity(t, g, theirs); got != 1 {
		t.Errorf("an opponent's creature can block %d, want 1", got)
	}
}

// "Play with the top card of your library revealed. As long as the top card of
// your library is black, black creatures you control get +2/+1."
func TestF232VampireNocturnusAvatarRevealsTheTopCardAndPumpsBlackCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if effectstest.TopVisibleTo(g, me.ID, opp.ID) {
		t.Fatal("the top card was revealed with no vanguard")
	}
	effectstest.GiveVanguard(t, g, me, f232Nocturnus, -1, -2)
	if !effectstest.TopVisibleTo(g, me.ID, opp.ID) || !effectstest.TopVisibleTo(g, me.ID, me.ID) {
		t.Error("the top card of my library is not revealed")
	}
	if effectstest.TopVisibleTo(g, opp.ID, me.ID) {
		t.Error("an opponent's top card was revealed")
	}
	blackMine := effectstest.B12Creature(g, me.ID, "Black Bear", "Creature — Bear", 2, 2)
	greenMine := effectstest.B12Creature(g, me.ID, "Green Bear", "Creature — Bear", 2, 2)
	blackTheirs := effectstest.B12Creature(g, opp.ID, "Their Black Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, blackMine).Colors = []string{"B"}
		effectstest.FindBattlefieldCardForTest(g, greenMine).Colors = []string{"G"}
		effectstest.FindBattlefieldCardForTest(g, blackTheirs).Colors = []string{"B"}
	})
	effectstest.SeedLibraryTop(me, "Red Card", "Sorcery", "{R}")
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.PtOf(t, g, blackMine); p != 2 {
		t.Errorf("a black creature has power %d with a red top card, want 2", p)
	}
	effectstest.SeedLibraryTop(me, "Black Card", "Sorcery", "{1}{B}")
	g.BumpLayerVersionForTest()
	if p, tough := effectstest.PtOf(t, g, blackMine); p != 4 || tough != 3 {
		t.Errorf("a black creature is %d/%d with a black top card, want 4/3", p, tough)
	}
	if p, _ := effectstest.PtOf(t, g, greenMine); p != 2 {
		t.Errorf("a green creature has power %d, want 2", p)
	}
	if p, _ := effectstest.PtOf(t, g, blackTheirs); p != 2 {
		t.Errorf("an opponent's black creature has power %d, want 2", p)
	}
}

// "{2}, Sacrifice a creature: Destroy target artifact or enchantment. Search
// your library for a card with the same name as the sacrificed creature,
// reveal that card, put it into your hand, then shuffle."
func TestF232ViridianZealotAvatarDestroysAndFetchesTheSameName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f232Viridian, 0, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	rock := effectstest.PushPermanentForTest(g, opp.ID, "Rock", "", "Artifact")
	bear := effectstest.PushPermanentForTest(g, opp.ID, "Bear Statue", "", "Creature — Bear")
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1},
		game.Card{Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", Power: 1, Toughness: 1},
	)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "G", "G")
	params := game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(rock), SacrificeIDs: []uuid.UUID{fodder}}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear), SacrificeIDs: []uuid.UUID{fodder}}); err == nil {
		t.Fatal("a creature was a legal target")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not destroyed")
	}
	if g.Battlefield.Contains(fodder) {
		t.Error("the creature was not sacrificed")
	}
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Elvish Mystic") != uuid.Nil {
		t.Error("the search offered a card with another name")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Llanowar Elves")
	if _, ok := effectstest.HandCardNamed(me, "Llanowar Elves"); !ok {
		t.Error("the card with the same name did not reach my hand")
	}
	_ = ids
}

// "Whenever a creature deals damage to you, destroy it." — any creature's
// damage, mine or theirs; damage to someone else does nothing.
func TestF232AshnodDestroysCreaturesThatDamageYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f232Ashnod, 1, -8)
	theirs := effectstest.Pr7Creature(g, opp.ID, "Their Dragon", 3, "R")
	mine := effectstest.Pr7Creature(g, me.ID, "My Dragon", 3, "R")
	third := effectstest.Pr7Creature(g, g.Seats[2].ID, "Third Dragon", 3, "R")
	effectstest.Pr7Hit(t, g, third, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(third) {
		t.Fatal("damage to another player destroyed the creature")
	}
	effectstest.Pr7Hit(t, g, theirs, me.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the creature that damaged me survived")
	}
	effectstest.Pr7Hit(t, g, mine, me.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) {
		t.Error("my own creature that damaged me survived")
	}
}

// "Sacrifice a permanent: Return target creature to its owner's hand."
func TestF232BarrinBouncesForASacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f232Barrin, 0, 6)
	land := effectstest.PushPermanentForTest(g, me.ID, "Forest", "", "Basic Land — Forest")
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}); err == nil {
		t.Fatal("activated without sacrificing anything")
	}
	if err := g.ActivateCatalogAbility(opp.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs), SacrificeIDs: []uuid.UUID{land}}); err == nil {
		t.Fatal("an opponent activated my vanguard")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs), SacrificeIDs: []uuid.UUID{land}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the permanent was not sacrificed")
	}
	if g.Battlefield.Contains(theirs) || !opp.Hand.Contains(theirs) {
		t.Error("the creature did not return to its owner's hand")
	}
}

// "Whenever a creature you control deals damage to a creature or player, you
// gain 1 life." — each time, mine only.
func TestF232CrovaxGainsLifeForEachDamageDealtByMyCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f232Crovax, 2, 0)
	mine := effectstest.Pr7Creature(g, me.ID, "My Dragon", 3, "R")
	theirs := effectstest.Pr7Creature(g, opp.ID, "Their Dragon", 3, "R")
	life := me.Life
	effectstest.Pr7Hit(t, g, theirs, g.Seats[2].ID, 3)
	effectstest.B27Damage(g, theirs, mine, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Fatalf("an opponent's creature's damage changed my life %d → %d", life, me.Life)
	}
	effectstest.Pr7Hit(t, g, mine, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("damage to a player: life %d → %d, want +1", life, me.Life)
	}
	effectstest.B27Damage(g, mine, theirs, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("damage to a creature: life %d → %d, want +2", life, me.Life)
	}
}

// "{0}: The next 1 damage that would be dealt to target creature you control
// is dealt to you instead."
func TestF232EladamriRedirectsOneDamageToYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f232Eladamri, -1, 15)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Bear", 2, 5)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}); err == nil {
		t.Fatal("an opponent's creature was a legal target")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(mine)})
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	effectstest.Damage(t, g, src, mine, 3)
	if got := effectstest.DamageMarkedOn(g, mine); got != 2 {
		t.Errorf("%d damage marked on the creature, want 2", got)
	}
	if me.Life != life-1 {
		t.Errorf("my life %d → %d, want -1", life, me.Life)
	}
}

// "Creatures you control have hexproof." — mine only.
func TestF232ErtaiGivesHexproof(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f232Ertai, -1, 4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "hexproof") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "hexproof") {
		t.Error("hexproof is not on exactly my creature")
	}
}
