package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	s82OldE005DescendOracle      = "b0cb91a3-b38b-4afc-b873-17717e53e3ce"
	s82OldE005InterventionOracle = "bb2abcbf-2c80-4920-9420-205e16c5c0e8"
	s82OldE005TouchOracle        = "aff2baa7-e129-4579-9022-59d8fbee4d63"
	s82OldE005FuryOracle         = "8caab5e1-4195-4c2c-97f7-813db3fbe2a3"
	s82OldE005DanceOracle        = "898498e6-ff56-4b00-ab8c-f13a76a0daee"
)

func e005MustBeBlocked(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := effectstest.FindBattlefieldCardByID(g, id)
	if c == nil {
		t.Fatalf("%s is not on the battlefield", id)
	}
	for _, r := range c.Effective().BlockRequirements {
		if r.Kind == game.BlockRequirementMustBeBlocked {
			return true
		}
	}
	return false
}

// e005Attack casts the sorcery, then attacks with a Minotaur and a Bear.
func e005Attack(t *testing.T, name, oracle string) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	minotaur := effectstest.B12Creature(g, me.ID, "Minotaur Test", "Creature — Minotaur Warrior", 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear Test", "Creature — Bear", 2, 2)
	effectstest.P1g2Cast(t, g, name, "Sorcery", oracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, minotaur, bear)
	effectstest.PassPriorityAroundTable(t, g)
	return g, minotaur, bear
}

// Touch of the Horned God: an attacking Minotaur gains deathtouch, a Bear does not.
func TestS82OldE005TouchOfTheHornedGod(t *testing.T) {
	g, minotaur, bear := e005Attack(t, "Touch of the Horned God", s82OldE005TouchOracle)
	if !effectstest.EffectiveAbilitiesContain(t, g, minotaur, "deathtouch") {
		t.Error("the attacking Minotaur has no deathtouch")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "deathtouch") {
		t.Error("the attacking Bear gained deathtouch")
	}
}

// Descend on the Prey: an attacking Minotaur gains first strike and must be blocked.
func TestS82OldE005DescendOnThePrey(t *testing.T) {
	g, minotaur, bear := e005Attack(t, "Descend on the Prey", s82OldE005DescendOracle)
	if !effectstest.EffectiveAbilitiesContain(t, g, minotaur, "first strike") {
		t.Error("the attacking Minotaur has no first strike")
	}
	if !e005MustBeBlocked(t, g, minotaur) {
		t.Error("the attacking Minotaur is not required to be blocked")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "first strike") || e005MustBeBlocked(t, g, bear) {
		t.Error("the attacking Bear was affected")
	}
}

// Unquenchable Fury: Minotaurs (any controller's) gain menace; others do not;
// a Minotaur arriving later does not.
func TestS82OldE005UnquenchableFury(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Minotaur", 2, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Minotaur Warrior", 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.P1g2Cast(t, g, "Unquenchable Fury", "Sorcery", s82OldE005FuryOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	late := effectstest.B12Creature(g, me.ID, "Late", "Creature — Minotaur", 2, 3)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.EffectiveAbilitiesContain(t, g, id, "menace") {
			t.Errorf("%s has no menace", id)
		}
	}
	for _, id := range []uuid.UUID{bear, late} {
		if effectstest.EffectiveAbilitiesContain(t, g, id, "menace") {
			t.Errorf("%s gained menace", id)
		}
	}
}

// Intervention of Keranos: 3 damage to each creature at the beginning of combat
// this turn, and not before.
func TestS82OldE005InterventionOfKeranos(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 3)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ox", 2, 4)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.P1g2Cast(t, g, "Intervention of Keranos", "Sorcery", s82OldE005InterventionOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, small) || !effects.OnBattlefield(g, big) {
		t.Fatal("a creature died before combat")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, small) {
		t.Error("the 2/3 survived 3 damage")
	}
	if !effects.OnBattlefield(g, big) {
		t.Error("the 2/4 died to 3 damage")
	}
}

// Dance of Flame: each attacking Reveler (any controller's) deals 1 to each player.
func TestS82OldE005DanceOfFlame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Dance of Flame", "Enchantment", s82OldE005DanceOracle, false)
	reveler := effectstest.B12Creature(g, me.ID, "Reveler Test", "Creature — Satyr Reveler", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, reveler, bear)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != before[p.ID]-1 {
			t.Errorf("%s has %d life, want %d (one attacking Reveler)", p.Name, p.Life, before[p.ID]-1)
		}
	}
}
