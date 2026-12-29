package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diregraf Captain — Creature — Zombie Soldier {1}{U}{B}, 2/2 (EDHREC
// rank 2310):
//
//	"Deathtouch
//	 Other Zombie creatures you control get +1/+1.
//	 Whenever another Zombie you control dies, target opponent loses
//	 1 life."
//
// The Dimir Zombie lord. Deathtouch rides PrintedKeywords; the
// anthem is TribalAnthem over "other Zombies you control" — both
// words printed, so it buffs only your side; the drain is a targeted
// dies trigger: another Zombie the controller controlled died (a
// Zombie as it last existed on the battlefield, CR 603.10a — so a
// changeling counts and so does a creature that was a Zombie only
// through Maskwood Nexus or another grant, #1679), the controller
// picks the opponent as the trigger goes on the stack, and that player loses 1 life (life loss, not damage) on
// resolution.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "70de24d9-c585-4bf6-ac2c-c5b4b7aa298c",
		Name:            "Diregraf Captain",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Zombie"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{{
			Watches:    []game.EventKind{game.EventLTB},
			LeaveWatch: game.LeaveWatch{Creature: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AnotherZombieYouControlDied(ev, source, g)
			},
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Key:     "Diregraf Captain — target opponent loses 1 life",
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetPlayer {
						return g.ChangePlayerLifeForEffect(item.SourceCardID, t.ID, -1)
					}
				}
				return nil
			},
		}},
	})
}
