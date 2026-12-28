package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A creature card's * power or toughness counts in a graveyard, in exile and
// in a hand as it does on the battlefield (CR 208.2a). Serra Avatar is as big
// as its owner's life total.

const (
	starCarrionGrub     = "c54b375d-a456-4886-96f2-8dc7a0024a5b"
	starCoram           = "51c511c0-783a-456d-a7e2-959f6e8ddfc8"
	starSuturedGhoul    = "8b4715b0-63d9-4ff8-a667-21a762518687"
	starBioplasm        = "f39777be-39af-4a97-a70d-824d713bf145"
	starSkanos          = "250052a7-1ba5-45d2-aa32-b787fd637fa5"
	starDrachNyen       = "aaf4a72b-9606-4d8c-a286-fbce4aa08f97"
	starBishop          = "c2dd6c78-e482-4a3c-ad9c-7dd71b3e34d2"
	starFoulRenewal     = "6beaf310-c623-4ab6-a0d3-f4c8221f255b"
	starLhurgoyf        = "0fe76004-b2f4-4b11-abce-75fd76f68b4d"
	starPsychosis       = "2876e74f-a242-4995-9702-0b737a1ab67a"
	starOldStickfingers = "1d85eec2-80db-466c-bd48-d2a12866e8bd"
	starTarmogoyf       = "45900b2f-f6a9-4c42-9642-008f3c1cf6dd"
	starLine            = "Creature — Zombie Insect"
)

func starCard(owner uuid.UUID, name, typeLine, oracle string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		VariableToughness: true, Owner: owner, Controller: owner}
}

func starPT(t *testing.T, g *game.Game, id uuid.UUID, who string, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("%s is %d/%d, want %d/%d", who, gp, gt, p, tough)
	}
}

// starLife changes a life total as the game does.
func starLife(t *testing.T, g *game.Game, player uuid.UUID, by int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, player, by); err != nil {
			t.Fatal(err)
		}
	})
}

// Carrion Grub and Coram get the greatest power among creature cards in a
// graveyard, and keep up as that power changes where the card lies.
func TestGraveyardPowerPumpsFollowAStarPower(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Carrion Grub", starCarrionGrub}, {"Coram, the Undertaker", starCoram},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			me.Life = 40
			effectstest.E7Main(t, g)
			it := effectstest.B12Push(g, me.ID, tc.name, starLine, tc.oracle, 0, 5)
			starPT(t, g, it, tc.name, 0, 5)
			avatar := starCard(me.ID, "Serra Avatar", "Creature — Avatar", "c363725f-15cf-4955-aaf1-536b1f8daaed")
			me.Library.PushTop(avatar)
			g.WithWriteLock(func() { g.MillNForEffect(me.ID, 1) })
			starPT(t, g, it, tc.name+" with Serra Avatar in the graveyard at 40 life", 40, 5)
			starLife(t, g, me.ID, -7)
			starPT(t, g, it, tc.name+" at 33 life", 33, 5)
		})
	}
}

// Psychosis Crawler counts the cards in its owner's hand from the graveyard.
func TestCarrionGrubFollowsAHandSizeInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.E7Main(t, g)
	grub := effectstest.B12Push(g, me.ID, "Carrion Grub", starLine, starCarrionGrub, 0, 5)
	me.Graveyard.PushTop(starCard(me.ID, "Psychosis Crawler", "Artifact Creature — Phyrexian Horror", starPsychosis))
	hand := me.Hand.Size()
	g.WithWriteLock(func() { g.BumpLayerVersionForTest() })
	starPT(t, g, grub, "Carrion Grub", hand, 5)
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	starPT(t, g, grub, "Carrion Grub after drawing two", hand+2, 5)
}

// The pumps read cards whose own size counts graveyards, and cards with the
// same pump, without going round in a circle: those pumps work only on the
// battlefield (Carrion Grub's 2024 ruling), so the card there has power 0.
func TestGraveyardPowerPumpsReadGraveyardCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.E7Main(t, g)
	grub := effectstest.B12Push(g, me.ID, "Carrion Grub", starLine, starCarrionGrub, 0, 5)
	grub2 := effectstest.B12Push(g, me.ID, "Carrion Grub", starLine, starCarrionGrub, 0, 5)
	coram := effectstest.B12Push(g, me.ID, "Coram, the Undertaker", starLine, starCoram, 0, 5)
	all := func(who string, p int) {
		t.Helper()
		for _, id := range []uuid.UUID{grub, grub2, coram} {
			starPT(t, g, id, who, p, 5)
		}
	}
	mill := func(cards ...game.Card) {
		for _, c := range cards {
			me.Library.PushTop(c)
		}
		g.WithWriteLock(func() { g.MillNForEffect(me.ID, len(cards)) })
	}
	mill(starCard(me.ID, "Carrion Grub", starLine, starCarrionGrub),
		starCard(me.ID, "Carrion Grub", starLine, starCarrionGrub),
		starCard(me.ID, "Sutured Ghoul", starLine, starSuturedGhoul))
	all("with Grubs and a Ghoul in the graveyard", 0)
	mill(starCard(me.ID, "Tarmogoyf", "Creature — Lhurgoyf", starTarmogoyf))
	all("with Tarmogoyf (one card type)", 1)
	mill(starCard(me.ID, "Lhurgoyf", "Creature — Lhurgoyf", starLhurgoyf))
	all("with Lhurgoyf (five creature cards)", 5)
}

// Old Stickfingers counts the creature cards in his owner's graveyard, himself
// among them when he is there. Reading that power must not read his power
// again (#9603), nor go round between two of him.
func TestCarrionGrubReadsOldStickfingersInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.E7Main(t, g)
	grub := effectstest.B12Push(g, me.ID, "Carrion Grub", starLine, starCarrionGrub, 0, 5)
	mill := func(cards ...game.Card) {
		for _, c := range cards {
			me.Library.PushTop(c)
		}
		g.WithWriteLock(func() { g.MillNForEffect(me.ID, len(cards)) })
	}
	stickfingers := func() game.Card {
		return starCard(me.ID, "Old Stickfingers", "Legendary Creature — Horror", starOldStickfingers)
	}
	mill(stickfingers())
	starPT(t, g, grub, "Carrion Grub with Old Stickfingers in the graveyard", 1, 5)
	mill(starCard(me.ID, "Tarmogoyf", "Creature — Lhurgoyf", starTarmogoyf), starCard(me.ID, "Forest", "Basic Land — Forest", ""))
	starPT(t, g, grub, "Carrion Grub with two creature cards and a land", 2, 5)
	mill(stickfingers())
	starPT(t, g, grub, "Carrion Grub with two Old Stickfingers and a Tarmogoyf", 3, 5)
	g.WithWriteLock(func() {
		for _, c := range me.Graveyard.Cards {
			if c.Name != "Old Stickfingers" {
				continue
			}
			if p, tough := g.PowerAnywhereForEffect(c), g.ToughnessAnywhereForEffect(c); p != 3 || tough != 3 {
				t.Errorf("Old Stickfingers in the graveyard is %d/%d, want 3/3", p, tough)
			}
		}
	})
}

// Sutured Ghoul's rulings name Dungrove Elder: a card's own size applies in
// exile and changes there; another Ghoul counts 0.
func TestSuturedGhoulFollowsAStarCardItExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Life = 40
	effectstest.E7Main(t, g)
	avatar := starCard(me.ID, "Serra Avatar", "Creature — Avatar", "c363725f-15cf-4955-aaf1-536b1f8daaed")
	other := starCard(me.ID, "Sutured Ghoul", "Creature — Zombie", starSuturedGhoul)
	me.Graveyard.PushTop(avatar)
	me.Graveyard.PushTop(other)
	ghoul := effectstest.CastFromHandForTest(t, g, me, "Sutured Ghoul", "Creature — Zombie", "{4}{B}{B}{B}", starSuturedGhoul, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, avatar.InstanceID, other.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	starPT(t, g, ghoul, "Sutured Ghoul at 40 life", 40, 40)
	starLife(t, g, me.ID, -7)
	starPT(t, g, ghoul, "Sutured Ghoul at 33 life", 33, 33)
}

func TestDrachNyenFollowsAStarCardItExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Life = 40
	effectstest.E7Main(t, g)
	avatar := effectstest.PushBattlefieldCardWithTimestamp(g, serraAvatarCard(opp.ID))
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sword := effectstest.CastFromHandForTest(t, g, me, "Drach'Nyen", "Legendary Artifact — Equipment", "{0}", starDrachNyen, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, avatar)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AttachForTest(t, g, sword, bear)
	starPT(t, g, bear, "the equipped Bear, its owner at 40", 42, 2)
	starLife(t, g, opp.ID, -7)
	starPT(t, g, bear, "the equipped Bear, its owner at 33", 35, 2)
}

func TestBishopOfBindingReadsAStarPowerInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Life = 40
	effectstest.E7Main(t, g)
	avatar := effectstest.PushBattlefieldCardWithTimestamp(g, serraAvatarCard(opp.ID))
	bishop := effectstest.CastFromHandForTest(t, g, me, "Bishop of Binding", "Creature — Vampire Cleric", "{3}{W}", starBishop, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, avatar)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].SummonedThisTurn = false
		}
	})
	p, tough := effectstest.PtOf(t, g, bishop)
	effectstest.DeclareAttack(t, g, opp.ID, bishop)
	effectstest.AnswerPickTarget(t, g, bishop)
	effectstest.PassPriorityAroundTable(t, g)
	starPT(t, g, bishop, "Bishop of Binding", p+40, tough+40)
}

func TestBioplasmReadsAStarCardInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Life = 40
	bio := effectstest.B12Push(g, me.ID, "Bioplasm", "Creature — Ooze", starBioplasm, 4, 4)
	me.Library.PushTop(serraAvatarCard(me.ID))
	effectstest.Pr7bAttack(t, g, opp.ID, bio)
	starPT(t, g, bio, "Bioplasm", 44, 44)
}

func TestSkanosDragonheartReadsAStarPowerInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Life = 40
	skanos := effectstest.B12Push(g, me.ID, "Skanos Dragonheart", "Legendary Creature — Dragon Ranger", starSkanos, 4, 4)
	dragon := serraAvatarCard(me.ID)
	dragon.TypeLine = "Creature — Dragon Avatar"
	me.Graveyard.PushTop(dragon)
	effectstest.DeclareAttack(t, g, opp.ID, skanos)
	effectstest.PassPriorityAroundTable(t, g)
	starPT(t, g, skanos, "Skanos Dragonheart", 44, 44)
}

func TestFoulRenewalReadsAStarToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Life = 40
	avatar := serraAvatarCard(me.ID)
	me.Graveyard.PushTop(avatar)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 50, 50)
	effectstest.CastCatalogSpell(t, g, "Foul Renewal", "Instant", starFoulRenewal, []game.TargetRef{
		{Kind: game.TargetCard, ID: avatar.InstanceID, Slot: 0}, {Kind: game.TargetCard, ID: victim, Slot: 1},
	})
	effectstest.PassPriorityAroundTable(t, g)
	starPT(t, g, victim, "the second target", 10, 10)
}
