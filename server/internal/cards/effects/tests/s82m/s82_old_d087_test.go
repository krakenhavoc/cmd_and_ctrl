package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d087_test.go — Future Sight gap batch d087 (#5594): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	d087Edge       = "42d86827-6459-42fc-86b6-6eb055604c36"
	d087Attraction = "e5d896f0-78ed-4374-bca0-9b1a70cab86c"
	d087March      = "5a1d5b0d-335f-4ae4-94d8-60494fedb570"
	d087Fleshwrith = "49815e6d-b9c5-4e45-949e-34d34b3543e8"
	d087Embrace    = "18a45b81-1946-4be6-8f2c-8c21d11c86f8"
	d087Frenzy     = "d512d4ae-5db3-4fe5-8017-6a942004712d"
	d087Descent    = "fbf6f677-d96b-406a-bc6f-4b244df72c7b"
	d087Lookout    = "28b2d31f-1ff7-4374-8ea3-0dd4a96c4a32"
	d087Haze       = "f17d0fb8-c157-43b8-be26-f5ba4c6aed14"
)

func TestD087CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d087Edge: "Edge of Autumn", d087Attraction: "Fatal Attraction", d087March: "Festering March",
		d087Fleshwrith: "Fleshwrither", d087Embrace: "Flowstone Embrace", d087Frenzy: "Frenzy Sliver",
		d087Descent: "Gibbering Descent", d087Lookout: "Goldmeadow Lookout", d087Haze: "Haze of Rage",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d087PT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	gp, gt := effectstest.EffectivePTOf(t, g, id)
	if gp != p || gt != tough {
		t.Errorf("P/T = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

// --- Edge of Autumn ---

func d087Edge4(t *testing.T, lands int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < lands; i++ {
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	}
	forest := effectstest.PushLibraryCard(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.FillPoolColored(me, "G", 2)
	id := effectstest.HandCardForTest(me, "Edge of Autumn", "Sorcery", d087Edge)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, forest
}

func TestD087EdgeOfAutumnFetchesATappedBasicWithFourOrFewerLands(t *testing.T) {
	g, me, forest := d087Edge4(t, 4)
	effectstest.AnswerSearchByID(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, forest)
	if !ok || !c.Tapped {
		t.Fatalf("the Forest is not on the battlefield tapped: %+v %v", c, ok)
	}
}

func TestD087EdgeOfAutumnDoesNothingWithFiveLands(t *testing.T) {
	g, me, forest := d087Edge4(t, 5)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSearchLibrary, me.ID) != nil {
		t.Error("a search was offered with five lands")
	}
	if _, ok := effectstest.BattlefieldCard(g, forest); ok {
		t.Error("the Forest was put onto the battlefield")
	}
}

func TestD087EdgeOfAutumnCyclesBySacrificingALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	effectstest.PushLibraryTopForTest(me, "Drawn")
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	id := effectstest.HandCardForTest(me, "Edge of Autumn", "Sorcery", d087Edge)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("cycled with no land chosen to sacrifice")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
	if effectstest.ZoneOfCard(g, id) != game.ZoneGraveyard {
		t.Errorf("Edge of Autumn is in %q, want the graveyard", effectstest.ZoneOfCard(g, id))
	}
	if me.Hand.Size() != 1 {
		t.Errorf("hand size %d, want the one drawn card", me.Hand.Size())
	}
}

// --- Fatal Attraction ---

func TestD087FatalAttractionDamagesTwoThenFourEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMain(t, g)
	ox := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 2, 4)
	effectstest.FillPoolColored(me, "R", 3)
	id := effectstest.HandCardForTest(me, "Fatal Attraction", "Enchantment — Aura", d087Attraction)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{2}{R}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(ox)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, ox); got != 2 {
		t.Fatalf("the Ox has %d damage after the Aura entered, want 2", got)
	}
	if _, ok := effectstest.BattlefieldCard(g, ox); !ok {
		t.Fatal("the Ox died to 2 damage")
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, ox); ok {
		t.Error("the Ox (4 toughness) survived the upkeep's 4 damage")
	}
}

// --- Festering March ---

func TestD087FesteringMarchShrinksOpposingCreaturesThenSuspends(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ox", "Creature — Ox", 3, 3)
	effectstest.FillPoolColored(me, "B", 5)
	id := effectstest.HandCardForTest(me, "Festering March", "Sorcery", d087March)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{3}{B}{B}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	d087PT(t, g, theirs, 2, 2)
	d087PT(t, g, mine, 2, 2)
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 3 {
		t.Errorf("Festering March has %d time counters in exile, want 3", got)
	}
}

// --- Fleshwrither ---

func TestD087FleshwritherTransfiguresIntoACreatureOfTheSameManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Fleshwrither", OracleID: d087Fleshwrith, TypeLine: "Creature — Horror", ManaCost: "{2}{B}{B}", Power: 3, Toughness: 3})
	four := effectstest.PushLibraryCard(me, game.Card{Name: "Four", TypeLine: "Creature — Ox", ManaCost: "{3}{G}", Power: 4, Toughness: 4})
	three := effectstest.PushLibraryCard(me, game.Card{Name: "Three", TypeLine: "Creature — Ox", ManaCost: "{2}{G}", Power: 3, Toughness: 3})
	if err := effectstest.RavB2Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{}, "B"); err == nil {
		t.Fatal("transfigured with {B} only")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, id, 0, game.ActivateAbilityParams{}, "C", "B", "B")
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSearchLibrary, me.ID); p == nil {
		t.Fatal("no search prompt")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, four)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("Fleshwrither is still on the battlefield")
	}
	if _, ok := effectstest.BattlefieldCard(g, four); !ok {
		t.Error("the mana value 4 creature did not arrive")
	}
	if _, ok := effectstest.BattlefieldCard(g, three); ok {
		t.Error("the mana value 3 creature arrived")
	}
}

func TestD087FleshwritherIsSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Fleshwrither", OracleID: d087Fleshwrith, TypeLine: "Creature — Horror", ManaCost: "{2}{B}{B}", Power: 3, Toughness: 3})
	_ = me
	if err := effectstest.RavB2Activate(t, g, opp.ID, id, 0, game.ActivateAbilityParams{}, "C", "B", "B"); err == nil {
		t.Error("transfigured on another player's turn")
	}
}

// --- Flowstone Embrace ---

func TestD087FlowstoneEmbracePumpsTheEnchantedCreatureWhenTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 4)
	effectstest.FillPoolColored(me, "R", 2)
	id := effectstest.HandCardForTest(me, "Flowstone Embrace", "Enchantment — Aura", d087Embrace)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{1}{R}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
	d087PT(t, g, bear, 4, 2)
	if !effectstest.ApaLive(g, id).Tapped {
		t.Error("the {T} cost left the Aura untapped")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a tapped Aura activated again")
	}
}

// --- Frenzy Sliver ---

func TestD087FrenzySliverGivesEverySliverFrenzyOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Frenzy Sliver", OracleID: d087Frenzy, TypeLine: "Creature — Sliver", Power: 1, Toughness: 1})
	other := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Other Sliver", TypeLine: "Creature — Sliver", Power: 2, Toughness: 2})
	bear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AttackWith(t, g, g.Seats[1].ID, other, bear)
	effectstest.PassPriorityAroundTable(t, g)
	d087PT(t, g, other, 3, 2)
	d087PT(t, g, bear, 2, 2)
}

// --- Gibbering Descent ---

func TestD087GibberingDescentDrainsAndDiscardsEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gibbering Descent", OracleID: d087Descent, TypeLine: "Enchantment"})
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards = nil
		}
	})
	fodder := effectstest.HandSpell(me, "Fodder", "Sorcery", "{1}")
	effectstest.HandSpell(me, "Keeper", "Sorcery", "{1}")
	life := me.Life
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d, want %d", me.Life, life-1)
	}
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("no discard prompt")
	}
	effectstest.AnswerDiscard(t, g, me.ID, fodder)
	if effectstest.ZoneOfCard(g, fodder) != game.ZoneGraveyard {
		t.Error("the chosen card was not discarded")
	}
}

func TestD087GibberingDescentSkipsItsControllersUpkeepWhenHellbent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gibbering Descent", OracleID: d087Descent, TypeLine: "Enchantment"})
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards = nil
		}
	})
	life := me.Life
	// Walk the table round to this seat's next turn: its upkeep step never
	// begins (CR 500.11) and so nothing triggers.
	sawOtherTurn := false
	for i := 0; i < 80; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn.ActiveSeat != seat {
			sawOtherTurn = true
			continue
		}
		if !sawOtherTurn {
			continue
		}
		if g.Turn.Step == game.StepUpkeep {
			t.Fatal("the upkeep step began though the hand was empty")
		}
		if g.Turn.Step == game.StepDraw {
			break
		}
	}
	if me.Life != life {
		t.Errorf("life %d, want %d: the upkeep was not skipped", me.Life, life)
	}
}

// --- Goldmeadow Lookout ---

func TestD087GoldmeadowLookoutMakesAHarrierThatTapsCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	lookout := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Goldmeadow Lookout", OracleID: d087Lookout, TypeLine: "Creature — Kithkin Spellshaper", Power: 2, Toughness: 2})
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	fodder := effectstest.HandSpell(me, "Fodder", "Sorcery", "{1}")
	effectstest.RavB2MustActivate(t, g, me.ID, lookout, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{fodder}}, "W")
	var harrier uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsToken() && c.Name == "Goldmeadow Harrier" {
				harrier = c.InstanceID
			}
		}
	})
	if harrier == uuid.Nil {
		t.Fatal("no Goldmeadow Harrier token")
	}
	d087PT(t, g, harrier, 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, harrier).SummonedThisTurn = false })
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, harrier, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "W")
	if !effectstest.ApaLive(g, bear).Tapped {
		t.Error("the Harrier did not tap the Bear")
	}
}

// --- Haze of Rage ---

func TestD087HazeOfRagePumpsTeamAndBuysBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 3, 3)
	foe := effectstest.B12Creature(g, g.Seats[1].ID, "Foe", "Creature — Ox", 1, 1)
	effectstest.FillPoolColored(me, "R", 4)
	id := effectstest.HandCardForTest(me, "Haze of Rage", "Sorcery", d087Haze)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{1}{R}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast with buyback: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	d087PT(t, g, a, 3, 2)
	d087PT(t, g, b, 4, 3)
	d087PT(t, g, foe, 1, 1)
	if got := effectstest.ZoneOfCard(g, id); got != game.ZoneHand {
		t.Errorf("Haze of Rage is in %q, want the hand (buyback)", got)
	}
}

func TestD087HazeOfRageStormCopiesPerSpellCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "R", 5)
	effectstest.StormFiller(t, g)
	id := effectstest.HandCardForTest(me, "Haze of Rage", "Sorcery", d087Haze)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost = "{1}{R}"
			}
		}
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	d087PT(t, g, a, 4, 2)
}
