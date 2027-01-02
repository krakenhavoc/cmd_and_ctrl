package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_skycat_offspring_10406_test.go — #10406 (trig204's
// audit, seed 204000 T14–T15): Skycat Sovereign cast with the offspring
// Zinnia, Valley's Voice gives, beside Boss's Chauffeur's Alliance counter,
// asked "can't yet compare Skycat Sovereign's trigger". The token copy
// carries Skycat's "+1/+1 for each other creature you control with flying",
// a static that grows only with the permanents on the battlefield
// (StaticAbility.GrowsWithPermanents) and applies to nothing but the copy.

var t208Skycat = game.Card{Name: "Skycat Sovereign", TypeLine: "Creature — Elemental Cat", ManaCost: "{W}{U}", Power: 1, Toughness: 1,
	Colors: []string{"W", "U"}, Keywords: []string{"flying"}}

// t208CastWithOffspring casts card from my hand with the first optional
// cost (Zinnia's offspring) paid.
func t208CastWithOffspring(t *testing.T, g *game.Game, me *game.Player, card game.Card) {
	t.Helper()
	card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
	card.OracleID = effectstest.OracleByName(card.Name)
	g.WithWriteLock(func() { me.Hand.PushTop(card) })
	effectstest.FloatMana(t, g, me, "{W}{U}{C}{C}")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast %s with offspring: %v", card.Name, err)
	}
}

func t208Zinnia(g *game.Game, me *game.Player) {
	t10126Push(g, me, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", "{U}{R}{W}", 1, 3)
}

func TestSkycatOffspringBesideBossChauffeurDoesNotAsk10406(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t208Zinnia(g, me)
			t10126Push(g, me, "Boss's Chauffeur", "Creature — Elf Citizen", "{4}{W}", 0, 0)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t208CastWithOffspring(t, g, me, t208Skycat) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// An opponent's Elesh Norn, Grand Cenobite gives the copy -2/-2 as it
// enters, so whether it survives (CR 704.5f) turns on the fliers in play by
// then: the batch still asks, naming Elesh Norn, not "can't yet compare".
func TestSkycatOffspringUnderAShrinkStillAsks10406(t *testing.T) {
	why, _ := t10126Why(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, opp *game.Player) {
			t208Zinnia(g, me)
			t10126Push(g, me, "Boss's Chauffeur", "Creature — Elf Citizen", "{4}{W}", 0, 0)
			t10126Push(g, opp, "Elesh Norn, Grand Cenobite", "Legendary Creature — Phyrexian Praetor", "{5}{W}{W}", 4, 7)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t208CastWithOffspring(t, g, me, t208Skycat) },
	})
	if !strings.Contains(why, "Elesh Norn") {
		t.Errorf("asked %q, want Elesh Norn named", why)
	}
}

// Devilish Valet's doubling beside Boss's Chauffeur's counter under Zinnia
// (seed 204000 T14): Zinnia counts creatures by base power (CR 208.4b),
// which a +X/+0 or a +1/+1 counter doesn't change.
func TestDevilishValetBesideBossChauffeurUnderZinniaDoesNotAsk10406(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t208Zinnia(g, me)
			t10126Push(g, me, "Boss's Chauffeur", "Creature — Elf Citizen", "{4}{W}", 0, 0)
			t10126Push(g, me, "Devilish Valet", "Creature — Devil Warrior", "{2}{R}", 1, 3)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t208Skycat) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}
