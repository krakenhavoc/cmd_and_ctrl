package cardsgr

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grimoire Thief — Creature — Merfolk Rogue {U}{U}, 2/2 (Morningtide, #5592):
//
//	"Whenever this creature becomes tapped, exile the top three cards of target
//	 opponent's library face down.
//	 You may look at cards exiled with this creature.
//	 {U}, Sacrifice this creature: Turn all cards exiled with this creature face
//	 up. Counter all spells with those names."
//
// Badgey's becomes-tapped watch (a tap, or an attack that taps it) over Jester's
// Scepter's exile: one batch off the top of the target opponent's library, face
// down and linked to this object (CR 607.2a), the controller made a knower of each
// (CR 406.3), which is "you may look at cards exiled with this creature". The
// ability's cost sacrifices the Thief, so it reads the object it came from (CR
// 608.2h): every card still exiled with that object is turned face up (CR 406.3b),
// then every spell on the stack with one of those names is countered (CR 701.6),
// the names read off the cards as they now are.
//
// No simplification.
func init() {
	const name = "Grimoire Thief"
	effects.Register(effects.Spec{
		OracleID:     "a067233b-cff0-45ae-89d9-377e94fcf3b3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, effects.ThisBecameTapped,
				name+" — exile the top three cards of target opponent's library face down",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetPlayer {
						return nil
					}
					source, _ := g.SourceObjectForEffect(item)
					return g.ExileTopFaceDownLinkedSeenByForEffect(source, t.ID, ctx.Controller(), 3)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice this creature: Turn all cards exiled with this creature face up. Counter all spells with those names.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				names := map[string]bool{}
				for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
					id, cname := c.InstanceID, c.Name
					g.TurnExiledFaceUpForEffect(item.SourceCardID, id, name+" — turn the exiled cards face up")
					if now, ok := g.LookupCardForEffect(id); ok {
						cname = now.Effective().Name
					}
					if cname != "" {
						names[strings.ToLower(cname)] = true
					}
				}
				if len(names) == 0 {
					return nil
				}
				return effects.CounterAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					return names[strings.ToLower(c.Effective().Name)]
				}}.Apply(ctx)
			},
		}},
	})
}
