package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Conspiracy draft-time notes, read in a game (#6102).
//
// CR 905.2b: "Some cards instruct players to reveal them as they're
// drafted and then note some information, such as a number or color.
// This information can be referred to by other abilities during the
// game."
//
// C2's draft (internal/draft) carries out the draft-time text and hands
// each seat's notes to its match tables (game.DraftRecord). These are the
// game-side readers the cards share. A player whose deck was not drafted
// noted nothing: "the highest number you noted" is then no number, read
// as 0, and "a player you noted" is nobody, so the draft-dependent text
// does nothing outside a draft, as ante text does (#5724).

// DraftHighestNoted is "the highest number you noted for cards named
// `name`" for `player`, 0 when they noted none. Caller must hold g.mu.
func DraftHighestNoted(g *game.Game, player uuid.UUID, name string) int {
	n, _ := g.DraftHighestNumber(player, name)
	return n
}

// EntersWithDraftNotedCounters is "This creature enters with X +1/+1
// counters on it, where X is the highest number you noted for cards
// named `name`" (Pyretic Hunter, Lurking Automaton): a CR 614.1c entry
// replacement, counted as the creature enters, for the player it enters
// under.
func EntersWithDraftNotedCounters(name string) game.ReplacementEffect {
	r := B19EntersWithCountersCounted(game.CounterPlusOne, func(g *game.Game, src *game.Card) int {
		return DraftHighestNoted(g, src.Controller, name)
	}, "")
	r.Label = name + " enters with X +1/+1 counters, X the highest number you noted for cards named " + name
	return r
}

// PowerAtMostDraftNoted is a target restriction, "creature with power
// less than or equal to the highest number you noted for cards named
// `name`" (Custodi Peacekeeper). `caster` is the ability's controller,
// the "you". Read as the target is chosen and again as it resolves (CR
// 608.2b).
func PowerAtMostDraftNoted(name string) CardPredicate {
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		return c.CurrentPower() <= DraftHighestNoted(g, caster, name)
	}
}

// AttacksANotedPlayerEachCombat is "This creature attacks a player you
// noted for cards named `name` each combat if able" (Cogwork Tracker): a
// CR 508.1d requirement obeyed only by an attack on a player its
// controller noted, found at this table by draft seat. A noted player who
// is not at this table, or a controller who noted nobody, owes nothing.
//
// One requirement is written per noted player at the table. A draft's
// match seats two players, so at most one is ever written; were there
// several, an attack on any one of them obeys one, which is what "a
// player you noted" asks.
func AttacksANotedPlayerEachCombat(name string) game.StaticAbility {
	return game.StaticAbility{
		Layer: game.Layer6Ability,
		Label: "Attacks a player you noted for cards named " + name + " each combat if able.",
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.IsCreature() && SelfOnly(target, g, source)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			for _, p := range g.DraftNotedPlayers(source.Controller, name) {
				if p == source.Controller {
					continue
				}
				r := requirementFrom(source, uuid.Nil)
				r.MustAttack = p
				c.AttackRequirements = append(c.AttackRequirements, r)
			}
		},
	}
}
