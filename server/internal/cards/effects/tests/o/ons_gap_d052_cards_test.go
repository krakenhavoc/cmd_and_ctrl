package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ons_gap_d052_cards_test.go — Onslaught, GAP5 batch d052 (#5610, S82).

const (
	d052StagBeetleOracle   = "75b2da25-e551-4add-a252-6d4789366b5f"
	d052StandardizeOracle  = "2d4e0e0f-7167-40a4-ad76-2d5b45223eaa"
	d052StrongarmOracle    = "04ec6f72-8b7e-487b-b075-84276cd6ecfd"
	d052SunfireBalmOracle  = "61d2f269-8674-4429-a07c-59972afd9ede"
	d052InquisitorOracle   = "4460962e-c9cd-4cfd-b227-4278ee636206"
	d052SymbioticElfOracle = "cfaa0d5d-d9f1-4586-a7b1-6576a58c0f1e"
	d052TemptingWurmOracle = "a2976426-108b-43a6-ab04-f71afac79893"
	d052TephradermOracle   = "57d411c6-68d8-441d-885f-17412f6503c2"
	d052PrimocOracle       = "abedc360-e1dc-46ca-9ea6-5bb154ece547"
	d052MudspawnOracle     = "7f67b8e0-fbbd-48ef-989d-690d44b70304"
)

func TestD052CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d052StagBeetleOracle:   "Stag Beetle",
		d052StandardizeOracle:  "Standardize",
		d052StrongarmOracle:    "Strongarm Tactics",
		d052SunfireBalmOracle:  "Sunfire Balm",
		d052InquisitorOracle:   "Supreme Inquisitor",
		d052SymbioticElfOracle: "Symbiotic Elf",
		d052TemptingWurmOracle: "Tempting Wurm",
		d052TephradermOracle:   "Tephraderm",
		d052PrimocOracle:       "Thoughtbound Primoc",
		d052MudspawnOracle:     "Thrashing Mudspawn",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok || def.Name != name || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
			t.Errorf("%s: %+v, %v", name, def, ok)
		}
	}
}

func TestD052ThrashingMudspawnMorphCost(t *testing.T) {
	ac := game.AlternativeCostByKey(d052MudspawnOracle, "morph")
	if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != "{1}{B}{B}" {
		t.Fatalf("morph = %+v", ac)
	}
}

func TestD052StagBeetleEntersWithACounterPerOtherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	beetle := effectstest.CastCatalogSpell(t, g, "Stag Beetle", "Creature — Insect", d052StagBeetleOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B12Counter(t, g, beetle, game.CounterPlusOne); n != 3 {
		t.Fatalf("Stag Beetle entered with %d counters, want 3", n)
	}
}

func TestD052StandardizeMakesEveryCreatureTheChosenTypeAndRefusesWall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Standardize", "Instant", d052StandardizeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceCreatureType)
	if c == nil {
		t.Fatal("no creature-type prompt")
	}
	if err := g.ResolveCreatureTypeChoice(c.ID, me.ID, "Wall"); err == nil {
		t.Fatal("Standardize accepted Wall")
	}
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	for _, id := range []uuid.UUID{bear, ogre} {
		if card := effectstest.LayeredCard(t, g, id); !card.HasSubtype("Elf") || card.HasSubtype("Bear") || card.HasSubtype("Ogre") {
			t.Errorf("%s is %v, want only an Elf", card.Name, card.Effective().Subtypes)
		}
	}
}

func TestD052StrongarmTacticsCostsFourLifeUnlessYouDiscardedACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p := p
		g.WithWriteLock(func() { p.Hand.Cards = nil })
	}
	mine := effectstest.HandCardForTest(me, "My Bear", "Creature — Bear", "")
	theirs := effectstest.HandCardForTest(g.Seats[1], "Their Forest", "Basic Land — Forest", "")
	// Seat 2 has an empty hand and discards nothing.
	last := effectstest.HandCardForTest(g.Seats[3], "Their Ogre", "Creature — Ogre", "")
	before := [4]int{me.Life, g.Seats[1].Life, g.Seats[2].Life, g.Seats[3].Life}
	effectstest.CastCatalogSpell(t, g, "Strongarm Tactics", "Sorcery", d052StrongarmOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, mine)
	effectstest.AnswerDiscard(t, g, g.Seats[1].ID, theirs)
	effectstest.AnswerDiscard(t, g, g.Seats[3].ID, last)
	got := [4]int{me.Life, g.Seats[1].Life, g.Seats[2].Life, g.Seats[3].Life}
	want := [4]int{before[0], before[1] - 4, before[2] - 4, before[3]}
	if got != want {
		t.Errorf("life %v, want %v (the land discarder and the empty hand lose 4)", got, want)
	}
}

func d052DealToPlayer(g *game.Game, from uuid.UUID, p *game.Player, n int) {
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(from, p.ID, n) })
}

func TestD052SunfireBalmPreventsTheNextFourDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Sunfire Balm", "Instant", d052SunfireBalmOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	before := me.Life
	d052DealToPlayer(g, uuid.New(), me, 6)
	if me.Life != before-2 {
		t.Fatalf("life %d -> %d after 6 damage, want 2 lost (4 prevented)", before, me.Life)
	}
	d052DealToPlayer(g, uuid.New(), me, 3)
	if me.Life != before-5 {
		t.Fatalf("life %d after the shield was used up, want %d", me.Life, before-5)
	}
}

func TestD052SunfireBalmCyclingTriggerPreventsOneForAnyTarget(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		id, me := effectstest.CycleFromHand(t, g, "Sunfire Balm", "Instant", d052SunfireBalmOracle, "{C}{W}")
		if !me.Graveyard.Contains(id) {
			t.Fatal("the cycled card is not in the graveyard")
		}
		hand := me.Hand.Size()
		pick := effectstest.LatestPickTarget(g, me.ID)
		if pick == nil {
			t.Fatal("no target prompt for the cycling trigger")
		}
		if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size(); got != hand+1 {
			t.Errorf("hand %d -> %d, want the cycling draw", hand, got)
		}
		before := me.Life
		d052DealToPlayer(g, uuid.New(), me, 3)
		want := before - 3
		if yes {
			want = before - 2
		}
		if me.Life != want {
			t.Errorf("yes=%v: life %d -> %d, want %d", yes, before, me.Life, want)
		}
	}
}

func TestD052SupremeInquisitorTapsFiveWizardsToExileFiveCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	inq := effectstest.B12Push(g, me.ID, "Supreme Inquisitor", "Creature — Human Wizard", d052InquisitorOracle, 1, 3)
	wizards := []uuid.UUID{inq}
	for i := 0; i < 3; i++ {
		wizards = append(wizards, effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1))
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.SeedLibrary(opp, "A", "B", "C", "D", "E", "F", "G")
	before := opp.Library.Size()
	if err := g.ActivateCatalogAbility(me.ID, inq, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID), Strict: true, TapIDs: append(append([]uuid.UUID{}, wizards...), bear)}); err == nil {
		t.Fatal("paid with four Wizards and a Bear")
	}
	wizards = append(wizards, effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1))
	if err := g.ActivateCatalogAbility(me.ID, inq, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID), Strict: true, TapIDs: wizards}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.SearchChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("the controller was not asked to search the library")
	}
	var ids []uuid.UUID
	for _, id := range pick.SearchCards {
		if len(ids) < 5 {
			ids = append(ids, id)
		}
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ids...)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Library.Size(); got != before-5 {
		t.Errorf("the library has %d cards, want %d", got, before-5)
	}
	for _, id := range ids {
		if !g.Exile.Contains(id) {
			t.Errorf("%s was not exiled", id)
		}
	}
}

func TestD052SymbioticElfLeavesTwoInsects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elf := effectstest.B12Push(g, me.ID, "Symbiotic Elf", "Creature — Elf", d052SymbioticElfOracle, 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(elf) })
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	n, tok := effectstest.B14Tokens(g, me.ID, "Insect")
	if n != 2 || tok.Power != 1 || tok.Toughness != 1 || len(tok.Colors) != 1 || tok.Colors[0] != "G" {
		t.Fatalf("tokens: %d, %+v", n, tok)
	}
}

func TestD052TemptingWurmLetsEachOpponentPutAnyNumberOfPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p := p
		g.WithWriteLock(func() { p.Hand.Cards = nil })
	}
	bear := effectstest.RfdHandCard(opp, "Bear", "Creature — Bear", "{1}{G}", "", 2, 2)
	land := effectstest.RfdHandCard(opp, "Forest", "Basic Land — Forest", "", "", 0, 0)
	spell := effectstest.RfdHandCard(opp, "Bolt", "Instant", "{R}", "", 0, 0)
	mine := effectstest.RfdHandCard(me, "My Bear", "Creature — Bear", "{1}{G}", "", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Tempting Wurm", "Creature — Wurm", d052TemptingWurmOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, opp.ID)
	if pick == nil {
		t.Fatal("the opponent was not asked what to put onto the battlefield")
	}
	if effectstest.HasID(pick.ChooseCards, spell) || !effectstest.HasID(pick.ChooseCards, bear) || !effectstest.HasID(pick.ChooseCards, land) {
		t.Fatalf("offered %v: want the creature and the land, not the instant", pick.ChooseCards)
	}
	if err := g.ResolveChooseCards(pick.ID, opp.ID, []uuid.UUID{bear, land}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bear, land} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || c.Controller != opp.ID {
			t.Errorf("%v did not enter under the opponent's control", id)
		}
	}
	if !opp.Hand.Contains(spell) || !me.Hand.Contains(mine) {
		t.Error("a card that was not put left a hand")
	}
}

func TestD052TephradermDealsBackWhatACreatureOrASpellDealsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	teph := effectstest.B12Push(g, me.ID, "Tephraderm", "Creature — Beast", d052TephradermOracle, 4, 5)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.Cmdr2B08Damage(g, ogre, teph, 3)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(ogre) {
		t.Error("the Ogre survived 3 damage dealt back by Tephraderm")
	}
	if !g.Battlefield.Contains(teph) {
		t.Error("Tephraderm died to 3 damage")
	}
}

func TestD052TephradermReflectsSpellDamageToTheSpellsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	teph := effectstest.B12Push(g, opp.ID, "Tephraderm", "Creature — Beast", d052TephradermOracle, 4, 5)
	before := me.Life
	effectstest.CastCatalogSpell(t, g, "Slaying Fire", "Instant", effectstest.SlayingFireOracle, effectstest.CardTarget(teph))
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life >= before {
		t.Fatalf("the spell's controller took no damage back (life %d -> %d)", before, me.Life)
	}
}

func TestD052ThoughtboundPrimocGoesToThePlayerWithTheMostWizards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	primoc := effectstest.B12Push(g, me.ID, "Thoughtbound Primoc", "Creature — Bird Beast", d052PrimocOracle, 2, 3)
	effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Wizard A", "Creature — Human Wizard", 1, 1)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: me.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if c := effectstest.LayeredCard(t, g, primoc); c.Controller != me.ID {
		t.Fatal("a tie for the most Wizards moved the Primoc")
	}
	effectstest.B12Creature(g, opp.ID, "Wizard B", "Creature — Human Wizard", 1, 1)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: me.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if c := effectstest.LayeredCard(t, g, primoc); c.Controller != opp.ID {
		t.Fatalf("the Primoc is controlled by %v, want the player with the most Wizards", c.Controller)
	}
}

func TestD052ThrashingMudspawnMakesYouLoseThatMuchLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mud := effectstest.B12Push(g, me.ID, "Thrashing Mudspawn", "Creature — Beast", d052MudspawnOracle, 4, 4)
	pinger := effectstest.B12Creature(g, g.Seats[1].ID, "Pinger", "Creature — Ogre", 3, 3)
	before := me.Life
	effectstest.Cmdr2B08Damage(g, pinger, mud, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before-3 {
		t.Fatalf("life %d -> %d, want 3 lost", before, me.Life)
	}
}
