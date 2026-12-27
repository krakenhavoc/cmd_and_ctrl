package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// IfAnOpponentsCreatureAttacksAllTheirCreaturesAttack is War's Toll's "If a
// creature an opponent controls attacks, all creatures that opponent controls
// attack if able" (S82 older-set gap c005, CR 508.1d). Like Viashino Bey's line
// it is a constraint on declaring an attack, not a trigger: each creature an
// opponent of the source's controller controls carries one requirement, owed only
// in a declaration in which another creature of its controller attacks
// (IfAnotherYouControlAttacks, Ekundu Cyclops' gate). A creature that attacks
// alone obeys it by attacking, so "a creature attacks" and "another creature
// attacks" ask the same of the declaration.
func IfAnOpponentsCreatureAttacksAllTheirCreaturesAttack() game.StaticAbility {
	return game.StaticAbility{
		Layer: game.Layer6Ability,
		Label: "If a creature an opponent controls attacks, all creatures that opponent controls attack if able.",
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.IsCreature() && target.Controller != uuid.Nil && g.IsOpponent(source.Controller, target.Controller)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			r := requirementFrom(source, uuid.Nil)
			r.IfAnotherYouControlAttacks = true
			c.AttackRequirements = append(c.AttackRequirements, r)
		},
	}
}

// OnlyAsASorcery is "Activate only as a sorcery" on a mana ability (Grinning
// Ignus): a main phase of its controller's own turn with the stack empty
// (game.SorcerySpeedOpenForEffect). A CR 602 ability says it with
// ActivatedAbility.SorcerySpeed; a mana ability has no such field, so this is
// its Condition. A player who may ignore those words (Terry Pin,
// Turboturtle: game.SorceryWordsIgnoredForEffect) is not held to them.
func OnlyAsASorcery() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		return g.SorcerySpeedOpenForEffect(controller) || g.SorceryWordsIgnoredForEffect(controller)
	}
}
