package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 801.13b (ADR 0250 §3) for a prevention static on a permanent: "If a
// spell or ability creates an effect that prevents damage that would be
// dealt to a permanent or player, it can affect only permanents and
// players within the spell or ability's controller's range of
// influence", and one that prevents damage dealt by a source affects only
// sources within range. The static is on a general's permanent (seat 0,
// which reaches seats 5, 0 and 1).
func TestEmperorPreventionStaticOnlyWithinRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me, mate, near, far := g.Seats[0], g.Seats[1], g.Seats[5], g.Seats[3]
	creature := func(owner uuid.UUID, name string) game.Card {
		c := game.NewCard(name, owner)
		c.TypeLine = "Creature — Test"
		c.Controller = owner
		return c
	}
	var static, mine, theirs game.Card
	g.WithWriteLock(func() {
		static = game.NewCard("Matrix", me.ID)
		static.TypeLine = "Artifact"
		static.Controller = me.ID
		mine, theirs = creature(mate.ID, "Teammate's Bear"), creature(far.ID, "Far Bear")
		for _, c := range []game.Card{static, mine, theirs} {
			g.Battlefield.PushTop(c)
		}
	})
	hit := func(source *game.Player, to uuid.UUID) *game.ReplacementEvent {
		return &game.ReplacementEvent{
			Kind: game.RepEventDamage, DamageAmount: 3, DamageTarget: to, DamageSource: uuid.New(),
			SourceLKI: &game.Characteristic{Controller: source.ID, Types: []string{"Creature"}},
		}
	}
	applies := func(r game.ReplacementEffect, ev *game.ReplacementEvent) (ok bool) {
		g.WithWriteLock(func() { ok = r.AppliesTo(ev, g, &static) })
		return ok
	}

	// "Prevent all damage that would be dealt to creatures" (Bubble
	// Matrix) names the recipient only.
	toCreatures := effects.PreventAllDamageDealtTo(effects.PreventionStatic{To: effects.ToACreature, Label: "test"})
	if !applies(toCreatures, hit(far, mine.InstanceID)) {
		t.Error("a recipient in range: the damage to the teammate's creature is not prevented")
	}
	if applies(toCreatures, hit(near, theirs.InstanceID)) {
		t.Error("a recipient out of range: the damage to the far creature is prevented")
	}

	// "If a creature would deal damage to a creature, prevent it" names
	// both, so both must be in range.
	both := effects.PreventAllDamageDealtTo(effects.PreventionStatic{To: effects.ToACreature, From: effects.FromACreature(), Label: "test"})
	if !applies(both, hit(near, mine.InstanceID)) {
		t.Error("source and recipient in range: not prevented")
	}
	if applies(both, hit(far, mine.InstanceID)) {
		t.Error("a source out of range: prevented")
	}

	// Off the variant the same static reaches across the table.
	ffa := effectstest.NewCatalogGame(t)
	var fs, fc game.Card
	ffa.WithWriteLock(func() {
		fs = game.NewCard("Matrix", ffa.Seats[0].ID)
		fs.Controller = ffa.Seats[0].ID
		fc = creature(ffa.Seats[2].ID, "Bear")
		ffa.Battlefield.PushTop(fs)
		ffa.Battlefield.PushTop(fc)
	})
	ev := hit(ffa.Seats[3], fc.InstanceID)
	var ok bool
	ffa.WithWriteLock(func() { ok = both.AppliesTo(ev, ffa, &fs) })
	if !ok {
		t.Error("a free-for-all table limits the static")
	}
}
