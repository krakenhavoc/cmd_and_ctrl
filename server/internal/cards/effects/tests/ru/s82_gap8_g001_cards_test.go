package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g001_cards_test.go — S82 GAP8 batch g001 (#6479): Xyru Specter,
// the eight Alchemy Horizons: Baldur's Gate specialize cards and Seatower
// Imprisonment.

const (
	g001Xyru       = "3b544e2b-a79b-4725-9f85-ccaa3702f371"
	g001Alora      = "85e2a2e7-2627-4634-a003-443268e000b3"
	g001Ambergris  = "eee56bb2-7b10-48a8-abeb-648fe3d0db8c"
	g001Gale       = "a12887b3-7932-40a4-8bae-0bf3fb32e117"
	g001Klement    = "0432a120-be1b-496b-b8cd-36f757e09425"
	g001Lulu       = "93f87009-58ab-4a7a-a7d6-0b8fdf4cdf49"
	g001Rasaad     = "5285b463-6031-4efb-929e-144e88cd64ac"
	g001Sarevok    = "e1a06ac0-cb7f-41e6-b035-361b7a7ef560"
	g001Seatower   = "7fb675e7-1fca-4b51-9629-ac2ed4dca217"
	g001Soldiers   = "84d5269b-6d5d-4d0d-bd12-207f359fe48c"
	g001TypeLegend = "Legendary Creature — Test"
)

func TestG001EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g001Xyru: "Xyru Specter", g001Alora: "Alora, Rogue Companion", g001Ambergris: "Ambergris, Citadel Agent",
		g001Gale: "Gale, Conduit of the Arcane", g001Klement: "Klement, Novice Acolyte",
		g001Lulu: "Lulu, Forgetful Hollyphant", g001Rasaad: "Rasaad, Monk of Selûne",
		g001Sarevok: "Sarevok the Usurper", g001Seatower: "Seatower Imprisonment",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func g001Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func g001Name(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Name
}

// Each specialize card's five specialized cards are filed under their colors:
// {N}, discard a card of a color, and the card becomes that color's card.
func TestG001EachSpecializeCardBecomesItsColoredForm(t *testing.T) {
	for _, f := range g001Families() {
		for color, want := range f.forms {
			g, me, _ := g001Table(t)
			id := effectstest.B12Push(g, me.ID, f.name, g001TypeLegend, f.oracle, 2, 2)
			discard := uuid.New()
			g.WithWriteLock(func() {
				me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Discard", TypeLine: "Instant", ManaCost: "{1}",
					Colors: []string{color}, Owner: me.ID, Controller: me.ID})
			})
			for i := 0; i < 6; i++ {
				me.ManaPool.AddMana(game.ManaToken{Color: "C"})
			}
			if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
				t.Fatalf("%s %s: %v", f.name, color, err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := g001Name(t, g, id); got != want {
				t.Errorf("%s by %s is %q, want %q", f.name, color, got, want)
			}
		}
	}
}

type g001Family struct {
	oracle, name string
	forms        map[string]string
}

func g001Families() []g001Family {
	return []g001Family{
		{g001Alora, "Alora, Rogue Companion", map[string]string{"W": "Alora, Cheerful Mastermind", "U": "Alora, Cheerful Thief",
			"B": "Alora, Cheerful Assassin", "R": "Alora, Cheerful Swashbuckler", "G": "Alora, Cheerful Scout"}},
		{g001Ambergris, "Ambergris, Citadel Agent", map[string]string{"W": "Ambergris, Agent of Law", "U": "Ambergris, Agent of Progress",
			"B": "Ambergris, Agent of Tyranny", "R": "Ambergris, Agent of Destruction", "G": "Ambergris, Agent of Balance"}},
		{g001Gale, "Gale, Conduit of the Arcane", map[string]string{"W": "Gale, Holy Conduit", "U": "Gale, Temporal Conduit",
			"B": "Gale, Abyssal Conduit", "R": "Gale, Storm Conduit", "G": "Gale, Primeval Conduit"}},
		{g001Klement, "Klement, Novice Acolyte", map[string]string{"W": "Klement, Life Acolyte", "U": "Klement, Knowledge Acolyte",
			"B": "Klement, Death Acolyte", "R": "Klement, Tempest Acolyte", "G": "Klement, Nature Acolyte"}},
		{g001Lulu, "Lulu, Forgetful Hollyphant", map[string]string{"W": "Lulu, Helpful Hollyphant", "U": "Lulu, Curious Hollyphant",
			"B": "Lulu, Vengeful Hollyphant", "R": "Lulu, Inspiring Hollyphant", "G": "Lulu, Wild Hollyphant"}},
		{g001Rasaad, "Rasaad, Monk of Selûne", map[string]string{"W": "Rasaad, Radiant Monk", "U": "Rasaad, Dragon Monk",
			"B": "Rasaad, Shadow Monk", "R": "Rasaad, Warrior Monk", "G": "Rasaad, Sylvan Monk"}},
		{g001Sarevok, "Sarevok the Usurper", map[string]string{"W": "Sarevok, Divine Usurper", "U": "Sarevok, Deceitful Usurper",
			"B": "Sarevok, Deadly Usurper", "R": "Sarevok, Ferocious Usurper", "G": "Sarevok, Mighty Usurper"}},
	}
}

func g001Attack(t *testing.T, g *game.Game, attacker, defender uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, defender); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

func g001AnswerMay(t *testing.T, g *game.Game, chooser uuid.UUID, yes bool) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerPrompt && c.Chooser == chooser {
			if err := g.ResolveTriggerPrompt(c.ID, chooser, yes); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			return
		}
	}
	t.Fatalf("no optional-trigger prompt for %s: %+v", chooser, g.PendingChoices)
}

// Alora: the attacker can't be blocked and returns to its owner's hand at the
// beginning of the next end step.
func TestG001AloraBouncesTheAttackerAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Alora, Rogue Companion", g001TypeLegend, g001Alora, 3, 3)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g001Attack(t, g, bear, opp.ID)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to its owner's hand")
	}
}

// Ambergris: attacking, you may discard your hand and draw two cards.
func TestG001AmbergrisDiscardsTheHandAndDrawsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := effectstest.B12Push(g, me.ID, "Ambergris, Citadel Agent", g001TypeLegend, g001Ambergris, 3, 2)
	effectstest.GiveHandCards(me, 3)
	effectstest.SeedLibrary(me, "A", "B", "C")
	g001Attack(t, g, amb, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g001AnswerMay(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 {
		t.Errorf("hand %d after discarding three and drawing two, want 2", me.Hand.Size())
	}
}

func TestG001AmbergrisDecliningDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := effectstest.B12Push(g, me.ID, "Ambergris, Citadel Agent", g001TypeLegend, g001Ambergris, 3, 2)
	effectstest.GiveHandCards(me, 3)
	before := me.Hand.Size()
	g001Attack(t, g, amb, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g001AnswerMay(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before {
		t.Errorf("declined: hand %d -> %d", before, me.Hand.Size())
	}
}

// Gale: returns an instant or sorcery card only when it was cast.
func TestG001GaleReturnsAnInstantOrSorceryWhenCast(t *testing.T) {
	g, me, _ := g001Table(t)
	bolt := uuid.New()
	bear := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: bolt, Name: "Old Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Old Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	effectstest.Msc17Play(t, g, me, game.Card{Name: "Gale, Conduit of the Arcane", TypeLine: "Legendary Creature — Human Wizard",
		ManaCost: "{3}{U}", OracleID: g001Gale, Power: 2, Toughness: 3})
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the enters trigger")
	}
	if !effectstest.HasID(p.PickTargetCards, bolt) || effectstest.HasID(p.PickTargetCards, bear) {
		t.Fatalf("an instant or sorcery card only: %v", p.PickTargetCards)
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bolt}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bolt) {
		t.Error("the instant did not return to hand")
	}
}

func TestG001GaleDoesNothingWhenItWasNotCast(t *testing.T) {
	g, me, _ := g001Table(t)
	bolt := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: bolt, Name: "Old Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	})
	effectstest.B12Push(g, me.ID, "Gale, Conduit of the Arcane", g001TypeLegend, g001Gale, 2, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(bolt) {
		t.Error("returned although it was not cast")
	}
}

// Klement: creature cards in your hand perpetually get +1/+1.
func TestG001KlementGrowsCreatureCardsInHand(t *testing.T) {
	g, me, _ := g001Table(t)
	creature := effectstest.PushCatalogHandCard(me, "Hand Bear", "Creature — Bear", "")
	spell := effectstest.PushCatalogHandCard(me, "Hand Bolt", "Instant", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == creature {
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 2, 2
			}
		}
	})
	effectstest.Msc17Play(t, g, me, game.Card{Name: "Klement, Novice Acolyte", TypeLine: "Legendary Creature — Tiefling Cleric",
		ManaCost: "{1}{W}", OracleID: g001Klement, Power: 2, Toughness: 2})
	var c, s game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(creature)
		s, _ = g.LookupCardForEffect(spell)
	})
	if c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the creature card in hand is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	if s.CurrentPower() != 0 {
		t.Errorf("the instant changed: %d", s.CurrentPower())
	}
}

// Lulu: the boon gives the next creature spell without flying flying, once.
func TestG001LuluBoonGivesFlyingToTheNextCreatureWithoutIt(t *testing.T) {
	g, me, _ := g001Table(t)
	effectstest.Msc17Play(t, g, me, game.Card{Name: "Lulu, Forgetful Hollyphant", TypeLine: "Legendary Creature — Elephant Angel",
		ManaCost: "{2}{W}", OracleID: g001Lulu, Power: 1, Toughness: 3, Keywords: []string{"flying"}})
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("boons: %v", me.Emblems)
	}
	flyer := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: flyer, Name: "Test Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, flyer, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatal("a creature spell that already has flying must not use the boon up")
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, id)
	if !game.HasKeyword(&c, "flying") {
		t.Error("the Bear did not perpetually gain flying")
	}
	if me.Emblems != nil && len(me.Emblems.Cards) != 0 {
		t.Errorf("the one-time boon is still there: %d", len(me.Emblems.Cards))
	}
}

// Rasaad: exiles an opposing creature until it leaves the battlefield.
func TestG001RasaadExilesUntilItLeaves(t *testing.T) {
	g, me, opp := g001Table(t)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	rasaad := effectstest.Msc17Play(t, g, me, game.Card{Name: "Rasaad, Monk of Selûne", TypeLine: "Legendary Creature — Human Monk",
		ManaCost: "{2}{W}", OracleID: g001Rasaad, Power: 2, Toughness: 2})
	effectstest.AnswerTriggerTargets(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Fatal("the Ogre was not exiled")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(rasaad) })
	g.RunStateChecksForTest()
	if n := effectstest.NamedOnBattlefield(g, "Ogre", opp.ID); n != 1 {
		t.Errorf("after Rasaad left, %d Ogres under its owner's control, want 1", n)
	}
}

// Sarevok: +X/+0 at the beginning of combat, X = creature cards in the graveyard.
func TestG001SarevokPumpsByCreatureCardsInTheGraveyard(t *testing.T) {
	g, me, _ := g001Table(t)
	effectstest.B12Push(g, me.ID, "Sarevok the Usurper", g001TypeLegend, g001Sarevok, 3, 3)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dead A", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dead B", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spell", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.CurrentPower() != 4 {
		t.Errorf("the Bear's power is %d, want 4 (2 + two creature cards)", c.CurrentPower())
	}
}

// Seatower Imprisonment: the lock, and the conjured Soldiers of the Watch.
func TestG001SeatowerImprisonmentLocksTheCreatureAndConjuresSoldiers(t *testing.T) {
	g, me, opp := g001Table(t)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Seatower Imprisonment", "Enchantment — Aura", g001Seatower, effectstest.S82TargetCard(ogre))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Soldiers of the Watch"); n != 1 {
		t.Errorf("Soldiers of the Watch on the battlefield: %d, want 1", n)
	}
	if r := effectstest.RestrictionsOf(t, g, ogre); r&(game.CantAttackOrBlock|game.CantActivate) != game.CantAttackOrBlock|game.CantActivate {
		t.Errorf("the Ogre's restrictions %v lack can't attack or block and can't activate", r)
	}
}

// Xyru Specter: no challenge, the opponent discards a card.
func TestG001XyruNoChallengeDiscardsACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	xyru := effectstest.B12Push(g, me.ID, "Xyru Specter", "Creature — Specter", g001Xyru, 2, 2)
	effectstest.GiveHandCards(opp, 3)
	before := opp.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, xyru, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, opp, false)
	effectstest.DiscardFromHand(t, g, opp.ID)
	if opp.Hand.Size() != before-1 {
		t.Errorf("opponent hand %d, want %d", opp.Hand.Size(), before-1)
	}
}

// A challenge met with two black cards shown: two discards.
func TestG001XyruChallengeMetWithTwoBlackCardsDiscardsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	xyru := effectstest.B12Push(g, me.ID, "Xyru Specter", "Creature — Specter", g001Xyru, 2, 2)
	me.Hand.Cards = nil
	var black []uuid.UUID
	g.WithWriteLock(func() {
		for _, n := range []string{"Black A", "Black B", "Black C"} {
			id := uuid.New()
			black = append(black, id)
			me.Hand.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Creature — Zombie", Colors: []string{"B"}, Owner: me.ID, Controller: me.ID})
		}
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "White", TypeLine: "Creature — Cleric", Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	})
	effectstest.GiveHandCards(opp, 4)
	before := opp.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, xyru, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, opp, true)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 3 {
		t.Fatalf("the show prompt offers the three black cards only: %+v", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, black[:2]...)
	effectstest.DiscardFromHand(t, g, opp.ID)
	if opp.Hand.Size() != before-2 {
		t.Errorf("opponent hand %d, want %d", opp.Hand.Size(), before-2)
	}
}

// A challenge with fewer than two black cards in hand costs the challenger nothing.
func TestG001XyruChallengeWithoutTwoBlackCardsDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	xyru := effectstest.B12Push(g, me.ID, "Xyru Specter", "Creature — Specter", g001Xyru, 2, 2)
	me.Hand.Cards = nil
	effectstest.GiveHandCards(opp, 3)
	before := opp.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, xyru, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, opp, true)
	if opp.Hand.Size() != before {
		t.Errorf("opponent hand %d, want %d", opp.Hand.Size(), before)
	}
}
