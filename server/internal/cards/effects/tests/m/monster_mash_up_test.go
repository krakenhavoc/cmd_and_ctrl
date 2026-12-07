package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	s818MashUp   = "817f08a9-dbbf-4c68-9acb-1e6a8ba56b1e"
	s818Grusilda = "33b61f1f-190f-4d34-acfb-6301f8baf636"
	s818Angel    = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d"
	s818Elf      = "c6a3a882-a127-4590-93d7-679ef4313efe"
	s818Bears    = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
)

func TestS818MergedObjectCardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{s818MashUp: "Monster Mash-Up", s818Grusilda: "Grusilda, Monster Masher"} {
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

// s818Angel is Serra Angel in `p`'s graveyard: 4/4 flying, vigilance.
func s818PushAngel(p *game.Player) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{
		InstanceID: id, OracleID: s818Angel, Name: "Serra Angel", TypeLine: "Creature — Angel", ManaCost: "{3}{W}{W}",
		Colors: []string{"W"}, Power: 4, Toughness: 4, PrintedPTKnown: true, Keywords: []string{"Flying", "Vigilance"},
		Owner: p.ID, Controller: p.ID,
	})
	return id
}

// s818PushElf is Elvish Visionary in `p`'s graveyard: 1/1, "When this
// creature enters, draw a card."
func s818PushElf(p *game.Player) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{
		InstanceID: id, OracleID: s818Elf, Name: "Elvish Visionary", TypeLine: "Creature — Elf Shaman", ManaCost: "{1}{G}",
		Colors: []string{"G"}, Power: 1, Toughness: 1, PrintedPTKnown: true,
		Owner: p.ID, Controller: p.ID,
	})
	return id
}

func s818Targets(ids ...uuid.UUID) []game.TargetRef {
	var out []game.TargetRef
	for _, id := range ids {
		out = append(out, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	return out
}

func s818Find(g *game.Game, id uuid.UUID) (game.Card, string) {
	var out game.Card
	where := ""
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			out = c
		}
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				where = "battlefield"
			}
		}
		for _, p := range g.Seats {
			if p.Graveyard.Contains(id) {
				where = "graveyard"
			}
		}
	})
	return out, where
}

func TestS818MonsterMashUpCombinesTwoCreatureCardsFromGraveyardsIntoOneCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	angel := s818PushAngel(opp)
	elf := s818PushElf(me)
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	}
	before := len(g.Battlefield.Cards)
	effectstest.CastCatalogSpell(t, g, "Monster Mash-Up", "Sorcery", s818MashUp, s818Targets(angel, elf))
	handBefore := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(g.Battlefield.Cards); got != before+1 {
		t.Fatalf("battlefield grew by %d permanents, want one combined creature", got-before)
	}
	c, where := s818Find(g, angel)
	if where != "battlefield" {
		t.Fatalf("the combined creature is not on the battlefield (%q)", where)
	}
	if c.Controller != me.ID || c.Owner != opp.ID {
		t.Errorf("controller %v owner %v, want me controlling the first card's owner's object", c.Controller, c.Owner)
	}
	if _, w := s818Find(g, elf); w != "" {
		t.Errorf("the second card is still in a zone of its own (%q)", w)
	}
	lc := effectstest.LayeredCard(t, g, angel)
	if lc.Power != 5 || lc.Toughness != 5 {
		t.Errorf("combined P/T %d/%d, want 5/5", lc.Power, lc.Toughness)
	}
	if !game.HasName(lc, "Serra Angel") || !game.HasName(lc, "Elvish Visionary") ||
		!game.CardNameMatches(lc, "elvish visionary") || !game.PermanentHasName(lc, "Serra Angel") {
		t.Errorf("it does not have both names: %q", lc.Name)
	}
	if !lc.HasSubtype("Angel") || !lc.HasSubtype("Elf") || !lc.HasSubtype("Shaman") {
		t.Errorf("types %q, want Angel and Elf Shaman", lc.TypeLine)
	}
	if !lc.HasColor("W") || !lc.HasColor("G") {
		t.Errorf("colors %v, want white and green", lc.Colors)
	}
	if mv := lc.ManaValue(); mv != 7 {
		t.Errorf("mana value %d, want 7 (both mana costs)", mv)
	}
	if !s818HasKeyword(lc, "flying") || !s818HasKeyword(lc, "vigilance") {
		t.Error("it lost the Angel's keywords")
	}
	if !effects.IsCombinedCreature(&lc) {
		t.Error("it is not a combined creature")
	}
	// The Elf's text box is the creature's: its enters trigger fires.
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != handBefore+1 {
		t.Errorf("hand %d, want %d: the Visionary's enters trigger did not draw", len(me.Hand.Cards), handBefore+1)
	}

	// They separate again when the creature leaves the battlefield.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(angel); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	a, wa := s818Find(g, angel)
	e, we := s818Find(g, elf)
	if wa != "graveyard" || we != "graveyard" {
		t.Fatalf("after leaving: angel in %q, elf in %q, want both in graveyards", wa, we)
	}
	if !opp.Graveyard.Contains(angel) || !me.Graveyard.Contains(elf) {
		t.Error("each card did not go to its own owner's graveyard")
	}
	if a.Name != "Serra Angel" || a.Power != 4 || a.Combined || len(a.MergedFrom) != 0 {
		t.Errorf("the Angel came back as %q %d/%d combined=%v", a.Name, a.Power, a.Toughness, a.Combined)
	}
	if e.Name != "Elvish Visionary" || e.Power != 1 || e.Combined {
		t.Errorf("the Visionary came back as %q %d/%d combined=%v", e.Name, e.Power, e.Toughness, e.Combined)
	}
}

func TestS818MonsterMashUpPutsTheOneLegalCardOntoTheBattlefieldAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	angel := s818PushAngel(opp)
	elf := s818PushElf(me)
	effectstest.CastCatalogSpell(t, g, "Monster Mash-Up", "Sorcery", s818MashUp, s818Targets(angel, elf))
	// The Elf leaves its graveyard in response.
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(elf); err != nil {
			t.Fatalf("exile: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	c, where := s818Find(g, angel)
	if where != "battlefield" || c.Controller != me.ID {
		t.Fatalf("the legal target is in %q under %v, want the battlefield under me", where, c.Controller)
	}
	if c.Combined || len(c.MergedFrom) != 0 || c.Name != "Serra Angel" {
		t.Errorf("it entered combined (%q)", c.Name)
	}
}

func TestS818MonsterMashUpNeedsTwoCreatureCardTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	elf := s818PushElf(me)
	sorcery := effectstest.PushGraveyardPermanent(me, "Old Spell", "Sorcery", "")
	angel := s818PushAngel(me)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Monster Mash-Up", "Sorcery", s818MashUp, s818Targets(elf, sorcery)); err == nil {
		t.Error("targeted a noncreature card")
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Monster Mash-Up", "Sorcery", s818MashUp, s818Targets(elf)); err == nil {
		t.Error("cast with one target")
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Monster Mash-Up", "Sorcery", s818MashUp, s818Targets(elf, angel)); err != nil {
		t.Errorf("two creature cards refused: %v", err)
	}
}

func TestS818GrusildaCombinesAndGivesCombinedCreaturesMenace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	grusilda := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: s818Grusilda, Name: "Grusilda, Monster Masher", TypeLine: "Legendary Creature — Zombie Villain",
		ManaCost: "{3}{B}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: s818Bears, Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	angel := s818PushAngel(opp)
	bears2 := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: bears2, OracleID: s818Bears, Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].SummonedThisTurn = false
		}
	})
	effectstest.FillPoolColored(me, "B", 2)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, grusilda, 0, game.ActivateAbilityParams{Strict: true, Targets: s818Targets(bears2, angel)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	lc := effectstest.LayeredCard(t, g, bears2)
	if lc.Controller != me.ID || lc.Power != 6 || lc.Toughness != 6 {
		t.Fatalf("combined creature %q %d/%d under %v, want 6/6 under me", lc.Name, lc.Power, lc.Toughness, lc.Controller)
	}
	if !s818HasKeyword(lc, "menace") {
		t.Error("a combined creature I control lacks menace")
	}
	if !s818HasKeyword(lc, "flying") {
		t.Error("the combined creature lacks the Angel's flying")
	}
	if s818HasKeyword(effectstest.LayeredCard(t, g, bear), "menace") {
		t.Error("a creature that is not combined, enchanted or equipped has menace")
	}
	if s818HasKeyword(effectstest.LayeredCard(t, g, grusilda), "menace") {
		t.Error("Grusilda herself has menace")
	}
}

func s818HasKeyword(c game.Card, kw string) bool { return game.HasKeyword(&c, kw) }
