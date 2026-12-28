package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const improvisationCapstoneOracle = "fd4f0315-567a-4cc5-bc7e-88a9d2cee910"

// improvisationCapstoneCard is a library card with a printed mana
// cost, which is what the running total reads.
func improvisationCapstoneCard(name, typeLine, manaCost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: manaCost}
}

// "Until you exile cards with total mana value 4 or greater": the
// card that carries the total over the line is exiled too, and the
// exile stops there.
func TestImprovisationCapstoneExilesUntilTheTotalReachesFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	// seedSearchLibrary pushes each under the previous, so the FIRST
	// listed is on top.
	ids := effectstest.SeedSearchLibrary(me,
		improvisationCapstoneCard("One", "Instant", "{R}"),
		improvisationCapstoneCard("Two", "Sorcery", "{1}{R}"),
		improvisationCapstoneCard("Three", "Creature — Bear", "{2}{R}"),
		improvisationCapstoneCard("Deep", "Instant", "{R}"),
	)
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	// 1 + 2 = 3, still short; the third card takes it to 6 and the
	// exile stops. The fourth stays in the library.
	for i, want := range []bool{true, true, true, false} {
		if g.Exile.Contains(ids[i]) != want {
			t.Errorf("card %d exiled=%v, want %v", i, !want, want)
		}
	}
	if me.Library.Size() != 1 {
		t.Errorf("library %d, want 1", me.Library.Size())
	}
}

// The permission is exactly what is printed: the caster may CAST the
// exiled cards, at no mana cost, while the spell resolves.
func TestImprovisationCapstoneGrantsThePrintedPermission(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.SeedSearchLibrary(me,
		improvisationCapstoneCard("Bolt", "Instant", "{R}"),
		improvisationCapstoneCard("Wurm", "Creature — Wurm", "{5}{G}"),
	)
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	for _, id := range ids {
		if !g.Exile.Contains(id) {
			t.Fatalf("%s reached exile", id)
		}
		perm := effectstest.ExiledPermission(g, id)
		if perm.Player != me.ID {
			t.Errorf("the caster holds the grant, got %v", perm.Player)
		}
		if perm.Cost != "{0}" {
			t.Errorf("no mana is charged, got cost %q", perm.Cost)
		}
		if !perm.CastOnly {
			t.Error(`"cast any number of spells" does not let a land be played`)
		}
		if perm.LapseOnPass != game.LapseStaysInExile {
			t.Errorf("the cast is made during the resolution: lapse %q", perm.LapseOnPass)
		}
	}

	// Any NUMBER of them: casting one leaves the other castable.
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, ids[0], game.CastSpellParams{}); err != nil {
		t.Fatalf("casting the first exiled card: %v", err)
	}
	if !effectstest.PermissionLive(g, effectstest.ExiledPermission(g, ids[1]), me.ID) {
		t.Error("the second card is still castable after the first was cast")
	}
}

// The spells are cast while Improvisation Capstone resolves, whatever their own
// timing, and a land among them is not offered (CR 608.2g, #9256).
func TestImprovisationCapstoneCastsDuringItsResolution(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.SeedSearchLibrary(me,
		improvisationCapstoneCard("Trick", "Sorcery", "{R}"),
		improvisationCapstoneCard("Forest", "Basic Land — Forest", ""),
		improvisationCapstoneCard("Wurm", "Creature — Wurm", "{5}{G}"),
	)
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, ids[0], ids[2])
	if len(c.DiscardOptions) != 2 {
		t.Fatalf("offered %d cards, want the two spells", len(c.DiscardOptions))
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	me = g.PlayerByIDForEffect(me.ID)
	for _, id := range []uuid.UUID{ids[2], ids[0]} {
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
	}
	for _, id := range []uuid.UUID{ids[2], ids[0]} {
		effectstest.CastInsideTheResolution(t, g, id)
	}
	if len(me.CastPermissions) != 0 || !g.Exile.Contains(ids[1]) {
		t.Errorf("permissions %+v, the land still exiled = %v", me.CastPermissions, g.Exile.Contains(ids[1]))
	}
}

// An empty library is not an error: nothing is exiled and nothing is
// granted.
func TestImprovisationCapstoneSurvivesAnEmptyLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Library.Cards = nil
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life <= 0 {
		t.Error("nobody loses for an empty library here — only a draw does")
	}
}

// The grants are per OBJECT, at the epoch the card was exiled at
// (ADR 0066, CR 400.7): one row per exiled card, and a card that
// leaves exile and comes back is a new object with nothing granted.
func TestImprovisationCapstoneGrantsAreOneObjectEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.SeedSearchLibrary(me,
		improvisationCapstoneCard("Bolt", "Instant", "{R}"),
		improvisationCapstoneCard("Wurm", "Creature — Wurm", "{5}{G}"),
	)
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	if len(me.CastPermissions) != len(ids) {
		t.Fatalf("%d grants for %d exiled cards — one each", len(me.CastPermissions), len(ids))
	}
	for _, perm := range me.CastPermissions {
		if len(perm.Cards) != 1 {
			t.Errorf("a grant names %d objects, want 1", len(perm.Cards))
		}
	}

	// Out of exile and back again: a new object, nothing granted.
	g.WithWriteLock(func() {
		_ = g.BounceToHandForEffect(ids[1])
		_, _ = game.MoveCard(me.Hand, g.Exile, ids[1])
	})
	if effectstest.PermissionLive(g, effectstest.ExiledPermission(g, ids[1]), me.ID) {
		t.Error("a card that left exile and came back is a new object with nothing granted")
	}
}

// A card not cast then stays exiled and can't be cast later.
func TestImprovisationCapstoneDeclinedCardsStayExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.SeedSearchLibrary(me,
		improvisationCapstoneCard("Bolt", "Instant", "{R}"),
		improvisationCapstoneCard("Wurm", "Creature — Wurm", "{5}{G}"),
	)
	effectstest.CastCatalogSpell(t, g, "Improvisation Capstone", "Sorcery — Lesson", improvisationCapstoneOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, ids[0], game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
	if len(me.CastPermissions) != 0 {
		t.Errorf("a permission lingers: %+v", me.CastPermissions)
	}
	if err := g.CastSpell(me.ID, ids[1], game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Error("the declined card was cast later")
	}
	if !g.Exile.Contains(ids[1]) {
		t.Error("the declined card left exile")
	}
}

// A game saved by the old code has a permission with no end: it still casts.
func TestImprovisationCapstoneOldPermissionStillCasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bolt := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: bolt, Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
		g.GrantCastPermissionOverCardForEffect(bolt, game.CastPermission{Player: me.ID, Zone: game.ZoneExile, Cost: "{0}", CastOnly: true,
			Duration: game.IndefiniteDuration(), Label: "Improvisation Capstone — cast it without paying its mana cost"})
	})
	g = effectstest.RestoreRoundTrip(t, g, true)
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Errorf("the saved permission no longer casts: %v", err)
	}
}
