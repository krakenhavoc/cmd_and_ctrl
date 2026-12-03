package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f100_test.go — GAP7 batch f100 (#6479): Alchemy cards.

const (
	f100Lash      = "9b1048f8-0d56-424f-a7a1-40d91d681956"
	f100Teachings = "c3f27547-d1bf-4fdd-bafa-66abab071d92"
	f100Impose    = "36215513-1c21-415f-b3bd-fb2eac14895b"
	f100XhoCai    = "0988d2cd-4e1d-47c6-b0db-0ff0335b12e6"
	f100Stonehide = "3fb5fe93-f61a-46bc-85ef-419ed1ea3522"
	f100Cenote    = "2aad700b-12d4-4935-b455-2b6857c4cdca"
	f100Soovril   = "569ca952-f0a6-4cd9-9a00-9c00cb403000"
	f100Fealty    = "98604673-62a5-40e7-bbb6-c8ede6e8add5"
)

func TestF100CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f100Lash: "Illuminating Lash", f100Teachings: "Swiftspear's Teachings", f100Impose: "Impose Hierarchy",
		f100XhoCai: "Xho Cai, Flickering Talon", f100Stonehide: "Stonehide Ancient", f100Stonehide + "#1": "Warning Tremor",
		f100Cenote: "Desert Cenote", f100Soovril: "Soovril, Patient Antiquarian", f100Fealty: "Draconic Fealty",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f100Boons(p *game.Player) int {
	if p.Emblems == nil {
		return 0
	}
	return len(p.Emblems.Cards)
}

func f100Cast(t *testing.T, g *game.Game, name, typeLine string, power, toughness int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}", Power: power, Toughness: toughness,
		Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF100LashDamagesAndItsBoonDrawsForTheNextNoncreatureSpellOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Illuminating Lash", "Sorcery", f100Lash, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 || f100Boons(me) != 1 {
		t.Fatalf("life %d boons %d, want %d and 1", opp.Life, f100Boons(me), life-3)
	}
	hand := me.Hand.Size()
	f100Cast(t, g, "Bear", "Creature — Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if f100Boons(me) != 1 || me.Hand.Size() != hand {
		t.Errorf("a creature spell used the boon (boons %d, hand %d, was %d)", f100Boons(me), me.Hand.Size(), hand)
	}
	hand = me.Hand.Size()
	f100Cast(t, g, "Spell", "Instant", 0, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if f100Boons(me) != 0 || me.Hand.Size() != hand+1 {
		t.Errorf("the noncreature spell should have drawn one card (boons %d, hand %d, was %d)", f100Boons(me), me.Hand.Size(), hand)
	}
}

func TestF100TeachingsDrawsAndGivesTheNextCreatureSpellYourChoiceOfProwessOrHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Swiftspear's Teachings", "Sorcery", f100Teachings, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d (the cast card was added by the harness, one was drawn)", me.Hand.Size(), hand+1)
	}
	if f100Boons(me) != 1 {
		t.Fatalf("%d boons, want 1", f100Boons(me))
	}
	id := f100Cast(t, g, "Bear", "Creature — Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertKeywords(t, g, id, "haste")
	if f100Boons(me) != 0 {
		t.Error("the boon should be spent")
	}
}

func TestF100ImposeHierarchyDestroysAndGainsPerCreatureCardInItsControllersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Elf", 1, 1)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 5, 5)
	opp.Hand.Cards = nil
	for i := 0; i < 3; i++ {
		opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Hand Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	}
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Hand Spell", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	// B12Creature builds mana value 0 creatures; give Big a cost above 4.
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, big).ManaCost = "{5}{G}"
		g.RecomputeLayersIfStaleLocked()
	})
	if err := effectstest.CastCatalogSpellErr(t, g, "Impose Hierarchy", "Instant", f100Impose, []game.TargetRef{{Kind: game.TargetCard, ID: big}}); err == nil {
		t.Error("a creature of mana value 6 was a legal target")
	}
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Impose Hierarchy", "Instant", f100Impose, []game.TargetRef{{Kind: game.TargetCard, ID: small}})
	effectstest.PassPriorityAroundTable(t, g)
	if _, on := effectstest.BattlefieldCard(g, small); on {
		t.Error("the creature survived")
	}
	if me.Life != life+3 {
		t.Errorf("life %d, want %d: three creature cards in their hand", me.Life, life+3)
	}
}

func TestF100XhoCaiRelievesTheNextNoncreatureSpellAndFlurryFlickers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Xho Cai, Flickering Talon", "Legendary Creature — Bird Monk", f100XhoCai, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	// The second spell this turn: {2} costs {1} (relief on the next noncreature
	// spell), and flurry flickers the Bear.
	effectstest.B06AddMana(me, "C")
	if _, err := effectstest.CastFromHandErr(g, me, "Cheap Spell", "Instant", "{2}", "", game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("one mana should pay {2} less {1}: %v", err)
	}
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if _, on := effectstest.BattlefieldCard(g, bear); on {
		t.Error("the Bear is the same object: it was not flickered")
	}
	if id := effectstest.BattlefieldIDNamed(g, me.ID, "Bear"); id == uuid.Nil {
		t.Error("the Bear did not return to the battlefield")
	}
	// The relief was spent.
	effectstest.B06AddMana(me, "C")
	if _, err := effectstest.CastFromHandErr(g, me, "Another Spell", "Instant", "{2}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the one-use relief applied to a second spell")
	}
}

func TestF100StonehideBouncesNonDragonsAndWarningTremorMakesADragonCheaper(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	dragon := effectstest.B12Creature(g, opp.ID, "Dragon", "Creature — Dragon", 4, 4)
	effectstest.CastCatalogSpell(t, g, "Stonehide Ancient", "Creature — Dragon", f100Stonehide, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, on := effectstest.BattlefieldCard(g, bear); on {
		t.Error("a non-Dragon creature stayed")
	}
	if _, on := effectstest.BattlefieldCard(g, dragon); !on {
		t.Error("a Dragon was bounced")
	}
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Warning Tremor", "Sorcery — Omen", f100Stonehide+"#1", []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d, want %d", opp.Life, life-2)
	}
	effectstest.B06AddMana(me, "R", "R")
	if _, err := effectstest.CastFromHandErr(g, me, "Test Dragon", "Creature — Dragon", "{2}{R}{R}", "", game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("{R}{R} should pay {2}{R}{R} less {2}: %v", err)
	}
}

func TestF100CenoteEntersTappedForTheStartingPlayerAndChoosesColorsFromHand(t *testing.T) {
	for _, starting := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		if starting {
			g.StartingSeat = g.Turn.ActiveSeat
		} else {
			g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats)
		}
		me.Hand.Cards = nil
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Red Card", TypeLine: "Sorcery", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Blue Card", TypeLine: "Sorcery", Colors: []string{"U"}, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Green Card", TypeLine: "Sorcery", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
		land := effectstest.B31PlayLand(t, g, "Desert Cenote", "Land — Desert", f100Cenote)
		if got := effectstest.B31Tapped(t, g, land); got != starting {
			t.Errorf("starting=%v: tapped = %v", starting, got)
		}
		// Offered: U, R, G in WUBRG order, then none. Pick blue, then red.
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
		c, _ := effectstest.BattlefieldCard(g, land)
		if c.ChosenColor != "UR" && c.ChosenColor != "UG" && c.ChosenColor != "RG" {
			t.Errorf("chosen colors %q, want two of the hand's colors", c.ChosenColor)
		}
	}
}

func TestF100SoovrilGivesSuspendOnlyToACardExiledFromYourGraveyardThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	soovril := effectstest.B12Push(g, me.ID, "Soovril, Patient Antiquarian", "Legendary Creature — Orc Cleric", f100Soovril, 2, 3)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, soovril).SummonedThisTurn = false })
	fromGrave := effectstest.GraveyardCardOf(g, me, "Bolt", "Instant", "{R}", "")
	elsewhere := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: elsewhere, Name: "Hand Exiled", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		g.EmitEvent(game.Event{Kind: game.EventZoneMove, CardID: elsewhere, OldZone: game.ZoneHand, NewZone: game.ZoneExile, Actor: me.ID})
		if card, err := me.Graveyard.Remove(fromGrave); err == nil {
			g.Exile.PushTop(card)
			g.EmitEvent(game.Event{Kind: game.EventZoneMove, CardID: fromGrave, OldZone: game.ZoneGraveyard, NewZone: game.ZoneExile, Actor: me.ID})
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, soovril, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elsewhere}}}); err == nil {
		t.Fatal("a card exiled from your hand was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, soovril, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: fromGrave}}}); err != nil {
		t.Fatalf("a card exiled from your graveyard this turn should be targetable: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.CardInZone(g.Exile, fromGrave)
	if c.Counters[game.CounterTime] != 2 || !c.SuspendGranted {
		t.Errorf("time counters %d suspend granted %v, want 2 and true", c.Counters[game.CounterTime], c.SuspendGranted)
	}
}

func TestF100FealtyDiscardsTheGreatestAndExilesTheGraveyardOnlyWhenADragonWasBeheld(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	opp.Hand.Cards = nil
	small := uuid.New()
	big := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: small, Name: "Small", TypeLine: "Sorcery", ManaCost: "{1}", Owner: opp.ID, Controller: opp.ID})
	opp.Hand.PushTop(game.Card{InstanceID: big, Name: "Big", TypeLine: "Sorcery", ManaCost: "{5}", Owner: opp.ID, Controller: opp.ID})
	old := effectstest.GraveyardCardOf(g, opp, "Old", "Instant", "{R}", "")
	effectstest.CastCatalogSpell(t, g, "Draconic Fealty", "Sorcery", f100Fealty, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(big) || !opp.Hand.Contains(small) {
		t.Error("the card with the greatest mana value should be the one discarded")
	}
	if !opp.Graveyard.Contains(old) || !opp.Graveyard.Contains(big) {
		t.Error("the graveyard was exiled although no Dragon was beheld")
	}
	_ = me
}
