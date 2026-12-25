package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap49_disjoint_test.go — tap49: under Vorinclex, Voice of
// Hunger, Simic Guildgate and Thornwood Falls make two mana each and paid
// a {3}{G}, leaving Llanowar Elves and Priest of Titania, which make green
// only. A held {2}{U}{U} and {1}{U} were stranded. The two creatures pay
// the {3}{G} themselves and leave both lands, but no single swap of a land
// for a creature leaves more held cards payable, and the lands have
// different names, so the climb never reached that plan. The held-cards
// check now also starts from the plan with every planned permanent left
// out (disjointHeldLocked).

const (
	tap49VorinclexOracle = "dbf0ad03-ab31-49d2-89b1-05b45948a61f"
	tap49GuildgateOracle = "e8705df9-6439-4930-91b6-229f818559af"
	tap49FallsOracle     = "ec96cde2-f1e6-495c-94e2-3e8ae79e556c"
	tap49ElvesOracle     = "68954295-54e3-4303-a6bc-fc4547a4e3a3"
	tap49PriestOracle    = "3a198a16-17b9-481e-b516-5bc945c7e247"
	tap49MysticOracle    = "3f3b2c10-21f8-4e13-be83-4ef3fa36e123"
)

// tap49Board seats Vorinclex, the two lands and the two Elves (the lands
// first or last), and a tapped Elvish Mystic, so Priest of Titania makes
// {G}{G}{G}. A {3}{G} creature is in hand.
func tap49Board(t *testing.T, landsFirst bool) (g *game.Game, me *game.Player, lands, dorks []uuid.UUID, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Vorinclex, Voice of Hunger", "Legendary Creature — Phyrexian Praetor", tap49VorinclexOracle, false)
	pushLands := func() {
		lands = append(lands,
			effectstest.PushCatalogPermanent(g, me.ID, "Simic Guildgate", "Land — Gate", tap49GuildgateOracle, false),
			effectstest.PushCatalogPermanent(g, me.ID, "Thornwood Falls", "Land", tap49FallsOracle, false))
	}
	if landsFirst {
		pushLands()
	}
	dorks = append(dorks,
		effectstest.PushCatalogPermanent(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", tap49ElvesOracle, false),
		effectstest.PushCatalogPermanent(g, me.ID, "Priest of Titania", "Creature — Elf Druid", tap49PriestOracle, false))
	if !landsFirst {
		pushLands()
	}
	mystic := effectstest.PushCatalogPermanent(g, me.ID, "Elvish Mystic", "Creature — Elf Druid", tap49MysticOracle, false)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == mystic {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
	spell = effectstest.HandSpell(me, "Packleader", "Creature", "{3}{G}")
	return g, me, lands, dorks, spell
}

// Either way round, the Elves pay and both lands stay for the blue cards,
// which are then cast one after the other.
func TestAutoTapLeavesBothLandsWhenTheElvesPayAlone(t *testing.T) {
	for _, landsFirst := range []bool{true, false} {
		g, me, lands, dorks, spell := tap49Board(t, landsFirst)
		opposition := effectstest.HandSpell(me, "Opposition", "Instant", "{2}{U}{U}")
		effectstest.HandSpell(me, "Cloud of Faeries", "Instant", "{1}{U}")
		effectstest.HandSpell(me, "Leyline", "Enchantment", "{2}{G}{G}")
		tap44Cast(t, g, me, spell, "the {3}{G} creature")
		for _, id := range lands {
			assertTapped(t, g, id, false, "a land")
		}
		for _, id := range dorks {
			assertTapped(t, g, id, true, "an Elf")
		}
		effectstest.ResolveTopOfStack(t, g)
		if err := g.CastSpell(me.ID, opposition, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Errorf("lands first %v: the {2}{U}{U} after the creature: %v", landsFirst, err)
		}
	}
}

// Guard: with only a green card held, the lands pay as before and the
// Elves, a Keep source (#6690), stay untapped.
func TestAutoTapStillTapsTheLandsWhenTheElvesKeepTheHeldCard(t *testing.T) {
	for _, landsFirst := range []bool{true, false} {
		g, me, lands, dorks, spell := tap49Board(t, landsFirst)
		effectstest.HandSpell(me, "Leyline", "Enchantment", "{2}{G}{G}")
		tap44Cast(t, g, me, spell, "the {3}{G} creature")
		for _, id := range lands {
			assertTapped(t, g, id, true, "a land")
		}
		for _, id := range dorks {
			assertTapped(t, g, id, false, "an Elf")
		}
	}
}

// Guard: nothing held, the same.
func TestAutoTapWithNothingHeldStillTapsTheLands(t *testing.T) {
	g, me, lands, dorks, spell := tap49Board(t, true)
	tap44Cast(t, g, me, spell, "the {3}{G} creature")
	for _, id := range lands {
		assertTapped(t, g, id, true, "a land")
	}
	for _, id := range dorks {
		assertTapped(t, g, id, false, "an Elf")
	}
}
