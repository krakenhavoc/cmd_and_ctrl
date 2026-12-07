package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g060_cards_test.go — S82 GAP8 batch g060 (#6479), seam S8-34.

const (
	g060GraveChoice = "f24d0138-c3d9-48ba-9031-6249808b220b"
	g060Snowborn    = "a7315125-8453-46a5-8d65-e1e29ed72e85"
	g060Laezel      = "a5fd1ba0-4416-4f02-b2be-d71be39e3f9b"
	g060Thrall      = "042790ef-217e-4f61-aa3b-e5c2fd521a96"
	g060Viconia     = "bfd05128-6a04-49e9-8744-e044099358e3"
	g060Arcana      = "91fffc09-cb01-4705-afff-84a462e99e9e"
	g060Blood       = "d2b20eb8-b80d-4dd4-ae2a-9d5b3838e3e1"
	g060Rebirth     = "d402cfff-6245-436c-b39b-61cb62c17e4f"
	g060Strength    = "ca9701f0-20c0-409c-9cb0-5872c8549af4"
	g060Violence    = "c81aef10-a012-4e8a-9490-1686faeacb20"
)

func TestG060CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g060GraveChoice: "Grave Choice",
		g060Snowborn:    "Snowborn Simulacra",
		g060Laezel:      "Lae'zel, Githyanki Warrior",
		g060Thrall:      "Lae'zel, Illithid Thrall",
		g060Viconia:     "Viconia, Nightsinger's Disciple",
		g060Arcana:      "Viconia, Disciple of Arcana",
		g060Blood:       "Viconia, Disciple of Blood",
		g060Rebirth:     "Viconia, Disciple of Rebirth",
		g060Strength:    "Viconia, Disciple of Strength",
		g060Violence:    "Viconia, Disciple of Violence",
	})
}

// --- Grave Choice ----------------------------------------------------------

// The opponent sacrifices the creature THEY choose; a mana value 2 creature
// is duplicated into my hand with prismatic, and the duplicate is cast with
// mana of any type.
func TestG060GraveChoiceDuplicatesACheapCreatureWithPrismatic(t *testing.T) {
	g, me, opp := g06xTable(t)
	bear := g06xCreature(g, opp.ID, "Grizzly Bears", "{1}{G}", 2, 2)
	giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
	spell := g06xHand(me, game.Card{Name: "Grave Choice", TypeLine: "Instant", ManaCost: "{2}{B}", OracleID: g060GraveChoice})
	g06xCast(t, g, me, spell, "{B}{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	if c := effectstest.SacrificeChoiceFor(g, opp.ID); c == nil || !effectstest.EdictOffers(effectstest.SacrificeOptions(c), giant) {
		t.Fatalf("the opponent is not asked to choose: %+v", g.PendingChoices)
	}
	effectstest.AnswerSacrifice(t, g, opp.ID, bear)
	g06xSettle(t, g)
	if g.Battlefield.Contains(bear) || !g.Battlefield.Contains(giant) {
		t.Fatal("the opponent's chosen creature was not the one sacrificed")
	}
	dup := g06xOnePrismatic(t, me.Hand, "Grizzly Bears")
	if dup.Owner != me.ID {
		t.Errorf("the duplicate is owned by %v, want me", dup.Owner)
	}
	// Prismatic: three black mana pays {1}{G}.
	effectstest.Acrb1AddMana(t, g, me.ID, "{B}{B}")
	if err := g.CastSpell(me.ID, dup.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("casting the prismatic duplicate with black mana: %v", err)
	}
}

// A creature with mana value 3 or more is sacrificed and not duplicated.
func TestG060GraveChoiceDoesNotDuplicateAnExpensiveCreature(t *testing.T) {
	g, me, opp := g06xTable(t)
	giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
	spell := g06xHand(me, game.Card{Name: "Grave Choice", TypeLine: "Instant", ManaCost: "{2}{B}", OracleID: g060GraveChoice})
	g06xCast(t, g, me, spell, "{B}{B}{B}", game.CastSpellParams{Targets: effectstest.Pr6Player(opp.ID)})
	effectstest.AnswerSacrifice(t, g, opp.ID, giant)
	g06xSettle(t, g)
	if g.Battlefield.Contains(giant) {
		t.Fatal("the creature was not sacrificed")
	}
	if n := len(g06xConjured(me.Hand, "Hill Giant")); n != 0 {
		t.Errorf("%d duplicates of a mana value 4 creature, want 0", n)
	}
}

// --- Snowborn Simulacra ----------------------------------------------------

// X targets are duplicated with prismatic; with X 5 or more one duplicate
// may be put onto the battlefield, and only a duplicate is offered.
func TestG060SnowbornSimulacraDuplicatesXAndMayPutOne(t *testing.T) {
	for _, x := range []int{2, 5} {
		g, me, opp := g06xTable(t)
		var targets []uuid.UUID
		for i := 0; i < x; i++ {
			targets = append(targets, g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3))
		}
		mine := g06xHand(me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		spell := g06xHand(me, game.Card{Name: "Snowborn Simulacra", TypeLine: "Sorcery", ManaCost: "{X}{U}{U}", OracleID: g060Snowborn})
		mana := "{U}{U}"
		for i := 0; i < x; i++ {
			mana += "{C}"
		}
		g06xCast(t, g, me, spell, mana, game.CastSpellParams{XValue: x, Targets: effectstest.Pr7bTargets(targets...)})
		if x < 5 {
			g06xSettle(t, g)
			if c := effectstest.LatestChooseCardsFor(g, me.ID); c != nil {
				t.Fatalf("X %d: a put is offered", x)
			}
		}
		dups := g06xConjured(me.Hand, "Hill Giant")
		if len(dups) != x {
			t.Fatalf("X %d: %d duplicates, want %d", x, len(dups), x)
		}
		for _, d := range dups {
			if !game.HasPrismatic(&d) {
				t.Errorf("X %d: a duplicate lacks prismatic", x)
			}
		}
		if x < 5 {
			continue
		}
		c := effectstest.LatestChooseCardsFor(g, me.ID)
		if c == nil {
			t.Fatal("X 5: no put prompt")
		}
		if effectstest.HasID(c.ChooseCards, mine) {
			t.Error("a card that is not a duplicate is offered")
		}
		if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{dups[0].InstanceID}); err != nil {
			t.Fatalf("put: %v", err)
		}
		g06xSettle(t, g)
		if !g.Battlefield.Contains(dups[0].InstanceID) {
			t.Error("the chosen duplicate is not on the battlefield")
		}
	}
}

// --- Lae'zel, Githyanki Warrior and Lae'zel, Illithid Thrall ---------------

// g060CastLaezel casts Lae'zel and resolves it and its cast trigger.
func g060CastLaezel(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := g06xHand(me, game.Card{Name: "Lae'zel, Githyanki Warrior", TypeLine: "Legendary Creature — Gith Warrior", ManaCost: "{3}{W}", Power: 2, Toughness: 4, OracleID: g060Laezel})
	g06xCast(t, g, me, id, "{W}{W}{W}{W}", game.CastSpellParams{})
	g06xSettle(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Lae'zel did not resolve")
	}
	return id
}

// The cast trigger gives the permanent the flicker trigger: an opponent's
// targeting offers it, and yes exiles and returns it under its owner.
func TestG060LaezelGainsTheFlickerTriggerAsItIsCast(t *testing.T) {
	g, me, opp := g06xTable(t)
	laezel := g060CastLaezel(t, g, me)
	exiles := effectstest.AcCountEvents(g, game.EventZoneMove)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesTarget, Actor: opp.ID, CardID: laezel, Target: laezel})
	})
	g06xSettle(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	g06xSettle(t, g)
	if effectstest.AcCountEvents(g, game.EventZoneMove) < exiles+2 {
		t.Fatal("Lae'zel was not exiled and returned")
	}
	var back *game.Card
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == "Lae'zel, Githyanki Warrior" {
			back = &g.Battlefield.Cards[i]
		}
	}
	if back == nil || back.Owner != me.ID || back.Controller != me.ID {
		t.Fatalf("Lae'zel is not back under its owner: %+v", back)
	}
}

// My own targeting does not trigger it.
func TestG060LaezelIgnoresItsControllersTargeting(t *testing.T) {
	g, me, _ := g06xTable(t)
	laezel := g060CastLaezel(t, g, me)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesTarget, Actor: me.ID, CardID: laezel, Target: laezel})
	})
	g06xSettle(t, g)
	if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil || g.Stack.Size() != 0 {
		t.Fatal("my own targeting triggered Lae'zel")
	}
}

// Specializing by a blue discard makes it Lae'zel, Illithid Thrall, whose
// "enters or specializes" trigger conjures a prismatic duplicate of a
// creature card of the chosen opponent's library.
func TestG060LaezelSpecializesIntoTheIllithidThrall(t *testing.T) {
	g, me, opp := g06xTable(t)
	g06xLibrary(opp, game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}", Power: 3, Toughness: 3})
	laezel := g060CastLaezel(t, g, me)
	blue := g06xHand(me, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", Colors: []string{"U"}})
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, laezel, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{blue}}); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	g06xSettle(t, g)
	var now game.Card
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == laezel {
			now = c
		}
	}
	if now.Name != "Lae'zel, Illithid Thrall" {
		t.Fatalf("specialized into %q", now.Name)
	}
	g06xChoosePlayer(t, g, me.ID, opp.ID)
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Hill Giant")
}

// --- the Viconia family ----------------------------------------------------

// g060ViconiaWith puts Viconia, Nightsinger's Disciple onto my battlefield and
// exiles each of `cards` (put into the opponent's graveyard first) with its
// {1} ability.
func g060ViconiaWith(t *testing.T, g *game.Game, me, opp *game.Player, cards ...game.Card) (uuid.UUID, []uuid.UUID) {
	t.Helper()
	viconia := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Viconia, Nightsinger's Disciple", TypeLine: "Legendary Creature — Elf Cleric", ManaCost: "{1}{B}", Power: 2, Toughness: 3, OracleID: g060Viconia})
	var ids []uuid.UUID
	for _, c := range cards {
		id := effectstest.PushGraveyardPermanent(opp, c.Name, c.TypeLine, c.ManaCost)
		ids = append(ids, id)
		effectstest.Acrb1AddMana(t, g, me.ID, "{C}")
		if err := g.ActivateCatalogAbility(me.ID, viconia, 1, game.ActivateAbilityParams{Targets: effectstest.Pr7bTargets(id)}); err != nil {
			t.Fatalf("exile: %v", err)
		}
		g06xSettle(t, g)
		if !g.Exile.Contains(id) {
			t.Fatalf("%s was not exiled", c.Name)
		}
	}
	return viconia, ids
}

// g060Specialize discards a card of `color` to specialize Viconia and
// checks the Disciple it became.
func g060Specialize(t *testing.T, g *game.Game, me *game.Player, viconia uuid.UUID, color, want string) {
	t.Helper()
	discard := g06xHand(me, game.Card{Name: "Colored Card", TypeLine: "Instant", ManaCost: "{1}", Colors: []string{color}})
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, viconia, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == viconia && c.Name != want {
			t.Fatalf("specialized into %q, want %q", c.Name, want)
		}
	}
}

var g060Giant = game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}"}

// Strength: the creature card exiled before specializing is still exiled
// with it; the duplicate is +2/+2 with prismatic.
func TestG060ViconiaDiscipleOfStrength(t *testing.T) {
	g, me, opp := g06xTable(t)
	viconia, ids := g060ViconiaWith(t, g, me, opp, g060Giant)
	g060Specialize(t, g, me, viconia, "G", "Viconia, Disciple of Strength")
	effectstest.PickCard(t, g, me.ID, ids[0])
	g06xSettle(t, g)
	dup := g06xOnePrismatic(t, me.Hand, "Hill Giant")
	if p, tt := dup.PerpetualPTDelta(); p != 2 || tt != 2 {
		t.Errorf("perpetual delta %d/%d, want +2/+2", p, tt)
	}
}

// Violence: +1/+0, haste and prismatic.
func TestG060ViconiaDiscipleOfViolence(t *testing.T) {
	g, me, opp := g06xTable(t)
	viconia, ids := g060ViconiaWith(t, g, me, opp, g060Giant)
	g060Specialize(t, g, me, viconia, "R", "Viconia, Disciple of Violence")
	effectstest.PickCard(t, g, me.ID, ids[0])
	g06xSettle(t, g)
	dup := g06xOnePrismatic(t, me.Hand, "Hill Giant")
	if p, _ := dup.PerpetualPTDelta(); p != 1 || !game.HasKeyword(&dup, "haste") && !slices.Contains(dup.PerpetualKeywords, "haste") {
		t.Errorf("delta power %d, perpetual keywords %v; want +1 and haste", p, dup.PerpetualKeywords)
	}
}

// Blood: the duplicate, cast with black mana (prismatic), drains each
// opponent for 2 as it enters.
func TestG060ViconiaDiscipleOfBlood(t *testing.T) {
	g, me, opp := g06xTable(t)
	viconia, ids := g060ViconiaWith(t, g, me, opp, g060Giant)
	g060Specialize(t, g, me, viconia, "B", "Viconia, Disciple of Blood")
	effectstest.PickCard(t, g, me.ID, ids[0])
	g06xSettle(t, g)
	dup := g06xOnePrismatic(t, me.Hand, "Hill Giant")
	life, mine := opp.Life, me.Life
	g06xCast(t, g, me, dup.InstanceID, "{B}{B}{B}{B}", game.CastSpellParams{})
	g06xSettle(t, g)
	if !g.Battlefield.Contains(dup.InstanceID) {
		t.Fatal("the duplicate did not enter")
	}
	if opp.Life != life-2 || me.Life != mine+2 {
		t.Errorf("life: opponent %d (was %d), me %d (was %d); want -2 and +2", opp.Life, life, me.Life, mine)
	}
}

// Rebirth: a mana value 3 or less duplicate may be put onto the
// battlefield; a bigger one is not offered.
func TestG060ViconiaDiscipleOfRebirth(t *testing.T) {
	for _, small := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		c := g060Giant
		if small {
			c = game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"}
		}
		viconia, ids := g060ViconiaWith(t, g, me, opp, c)
		g060Specialize(t, g, me, viconia, "W", "Viconia, Disciple of Rebirth")
		effectstest.PickCard(t, g, me.ID, ids[0])
		g06xSettle(t, g)
		dup := g06xOnePrismatic(t, me.Hand, c.Name)
		put := effectstest.LatestChooseCardsFor(g, me.ID)
		if !small {
			if put != nil {
				t.Error("a mana value 4 duplicate is offered")
			}
			continue
		}
		if put == nil || len(put.ChooseCards) != 1 || put.ChooseCards[0] != dup.InstanceID {
			t.Fatalf("put prompt %+v, want the duplicate alone", put)
		}
		if err := g.ResolveChooseCards(put.ID, me.ID, []uuid.UUID{dup.InstanceID}); err != nil {
			t.Fatalf("put: %v", err)
		}
		g06xSettle(t, g)
		if !g.Battlefield.Contains(dup.InstanceID) {
			t.Error("the duplicate is not on the battlefield")
		}
	}
}

// Arcana: up to one creature card and up to one instant or sorcery card
// exiled with it are duplicated with prismatic.
func TestG060ViconiaDiscipleOfArcana(t *testing.T) {
	g, me, opp := g06xTable(t)
	viconia, ids := g060ViconiaWith(t, g, me, opp, g060Giant, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	g060Specialize(t, g, me, viconia, "U", "Viconia, Disciple of Arcana")
	effectstest.PickCard(t, g, me.ID, ids[0])
	effectstest.PickCard(t, g, me.ID, ids[1])
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Hill Giant")
	g06xOnePrismatic(t, me.Hand, "Opt")
}

// A card exiled by another source is not "exiled with this creature".
func TestG060ViconiaOnlyItsOwnExiles(t *testing.T) {
	g, me, opp := g06xTable(t)
	viconia, _ := g060ViconiaWith(t, g, me, opp)
	other := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
	g.WithWriteLock(func() {
		if _, err := game.MoveCard(opp.Graveyard, g.Exile, other); err != nil {
			t.Fatal(err)
		}
	})
	g060Specialize(t, g, me, viconia, "G", "Viconia, Disciple of Strength")
	g06xSettle(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil && effectstest.HasID(p.PickTargetCards, other) {
		t.Error("a card exiled by something else is offered")
	}
	if n := len(g06xConjured(me.Hand, "Hill Giant")); n != 0 {
		t.Errorf("%d duplicates, want 0", n)
	}
}
