package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tarkir Charm — {3}{R} Sorcery (Unknown Event, S82 gap7 f071, #6479):
//
//	"Choose one —
//	 • Bathe in Dragonfire (4 damage to a creature.)
//	 • Hordeling Outburst (Create three 1/1 Goblin tokens.)
//	 • Sarkhan's Triumph (Search for a dragon.)"
//
// Each mode is the named card's effect: Bathe in Dragonfire's 4 damage to
// target creature, Hordeling Outburst's three 1/1 red Goblins and Sarkhan's
// Triumph's "Search your library for a Dragon creature card, reveal it, put
// it into your hand, then shuffle" (B36IsDragonCreatureCard).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "315c97ee-e544-4166-8016-a5dce87adf63",
		Name:         "Tarkir Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.Mode("Bathe in Dragonfire — Tarkir Charm deals 4 damage to target creature.",
				effects.TargetCreature("target creature")), effects.ForTargets(effects.DamageToTarget(0, 4))),
			effects.ModeWithPurpose(effects.Mode("Hordeling Outburst — Create three 1/1 red Goblin creature tokens."),
				game.Purpose{Tokens: 3, CreatureTokens: 3}),
			effects.ModeWithPurpose(effects.Mode("Sarkhan's Triumph — Search your library for a Dragon creature card, reveal it, put it into your hand, then shuffle."),
				game.Purpose{Tutors: 1, Answers: game.AnswerValue}),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			switch {
			case ctx.HasMode(0):
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
					return nil
				}
				return effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: 4}.Apply(ctx)
			case ctx.HasMode(1):
				return effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: 3}.Apply(ctx)
			case ctx.HasMode(2):
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: effects.B36IsDragonCreatureCard,
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Tarkir Charm — Sarkhan's Triumph: a Dragon creature card",
				}.Apply(ctx)
			}
			return nil
		},
	})
}
