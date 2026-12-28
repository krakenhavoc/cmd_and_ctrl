package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// preventionRowOf is the catalog prevention row of the permanent `id`.
func preventionRowOf(t *testing.T, g *game.Game, id uuid.UUID) (game.ReplacementEffect, game.Card) {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatalf("no permanent %v", id)
	}
	for _, r := range game.CatalogReplacements(game.CatalogKey(c)) {
		if r.Prevention {
			return r, c
		}
	}
	t.Fatalf("%s has no prevention row", c.Name)
	return game.ReplacementEffect{}, c
}

// CR 801.13b for the prevention statics written by hand (#9147): each
// row declares what it names, and is held to its controller's range by
// it. The statics are on a general's permanents (seat 0, which reaches
// seats 5, 0 and 1). Battletide Alchemist ("If a source would deal damage
// to a player, you may prevent X of that damage") names the recipient;
// Plated Pegasus ("If an instant or sorcery spell would deal damage to a
// permanent or player, prevent 1 damage") names the source.
func TestEmperorHandWrittenPreventionStaticsOnlyWithinRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me, near, far2, far3 := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	alchemist := effectstest.PushCatalogPermanent(g, me.ID, "Battletide Alchemist", "Creature — Kithkin Cleric",
		"4867cc47-de84-4958-b1de-4a0a5050210e", false)
	pegasus := effectstest.PushCatalogPermanent(g, me.ID, "Plated Pegasus", "Creature — Pegasus",
		"30b99bee-c16e-4936-b688-1a256dd0c196", false)
	hit := func(by *game.Player, types string, to uuid.UUID) *game.ReplacementEvent {
		return &game.ReplacementEvent{
			Kind: game.RepEventDamage, DamageAmount: 3, DamageTarget: to, DamageSource: uuid.New(),
			SourceLKI: &game.Characteristic{Controller: by.ID, Types: []string{types}},
		}
	}
	applies := func(id uuid.UUID, ev *game.ReplacementEvent) (ok bool) {
		g.WithWriteLock(func() {
			r, c := preventionRowOf(t, g, id)
			ok = r.AppliesTo(ev, g, &c)
		})
		return ok
	}

	// The recipient: a player in range is protected from any source, one
	// out of range isn't.
	if !applies(alchemist, hit(far3, "Creature", near.ID)) {
		t.Error("Battletide Alchemist: damage to a player in range is not prevented")
	}
	if applies(alchemist, hit(far3, "Creature", far2.ID)) {
		t.Error("Battletide Alchemist: damage to a player out of range is prevented")
	}

	// The source: a spell of a player in range is prevented whoever it
	// hits, and one of a player out of range is not.
	if !applies(pegasus, hit(near, "Instant", far2.ID)) {
		t.Error("Plated Pegasus: an instant of a player in range is not prevented")
	}
	if applies(pegasus, hit(far3, "Instant", far2.ID)) {
		t.Error("Plated Pegasus: an instant of a player out of range is prevented")
	}

	// Off the variant both rows reach across the table.
	ffa := effectstest.NewCatalogGame(t)
	fa := effectstest.PushCatalogPermanent(ffa, ffa.Seats[0].ID, "Battletide Alchemist", "Creature — Kithkin Cleric",
		"4867cc47-de84-4958-b1de-4a0a5050210e", false)
	fp := effectstest.PushCatalogPermanent(ffa, ffa.Seats[0].ID, "Plated Pegasus", "Creature — Pegasus",
		"30b99bee-c16e-4936-b688-1a256dd0c196", false)
	ffa.WithWriteLock(func() {
		for _, id := range []uuid.UUID{fa, fp} {
			r, c := preventionRowOf(t, ffa, id)
			ev := hit(ffa.Seats[2], "Instant", ffa.Seats[3].ID)
			if !r.AppliesTo(ev, ffa, &c) {
				t.Errorf("a free-for-all table limits %s", c.Name)
			}
		}
	})
}
