package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chea, Friend to Maybe Too Many — Legendary Creature — Human Wizard
// {1}{W}{B}{G}, 2/4 (Mystery Booster 2 playtest card, S82 #5465):
//
//	Familiar spells you cast have flash. (Bats, Birds, Cats, Dragons,
//	Faeries, Foxes, Frogs, Imps, Lizards, and Spiders are familiars, as
//	well as any creature with "Familiar" in its name.)
//	{T}: Add X {G} and each opponent loses X life, where X is the number
//	of familiars you control.
//
// "Familiar" is game.IsFamiliar, the reminder text's definition read
// through the layered view (a changeling is a Bat). The flash line is
// Breath of the Sleepless's "Spirit spells you cast have flash" narrowed
// by game.PermissionFilter.FamiliarOnly.
//
// The mana ability counts familiars as it resolves, and the life loss is
// its rider: it is still a mana ability (CR 605.1a), so both happen at
// once with no stack object, and both read the same X.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3020f78-15d5-4166-a610-75522a454e0a",
		Name:         "Chea, Friend to Maybe Too Many",
		Completeness: effects.CompletenessFull,
		CastTimings: []game.CastTimingRule{
			effects.CastKindAsThoughFlash(game.PermissionFilter{FamiliarOnly: true}, "Familiar spells you cast have flash."),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:           effects.ManaAbilityCost{Tap: true},
			ProducedAmount: effects.ProducedPerPermanent("G", cheaIsFamiliar),
			Label:          "Add X {G} and each opponent loses X life, where X is the number of familiars you control",
			Rider:          cheaOpponentsLoseX,
		}},
	})
}

func cheaIsFamiliar(c game.Card) bool { return game.IsFamiliar(&c) }

// cheaOpponentsLoseX is "and each opponent loses X life", X counted as the
// mana was.
func cheaOpponentsLoseX(g *game.Game, controller, source uuid.UUID) error {
	x := effects.ProducedPerPermanent("G", cheaIsFamiliar)(g, controller, source).N
	if x <= 0 {
		return nil
	}
	return g.LoseLifeEachKeyedForEffect(source, effects.B27OtherOpponents(g, controller, uuid.Nil), x, game.KeyedTail{})
}
