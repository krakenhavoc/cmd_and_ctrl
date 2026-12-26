package effectstest

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ward_8342.go — #8342: probes for ward beside
// another trigger of the warded player's on the same targeting.

const (
	RimeshieldFrostGiantOracle = "ec47cf67-2580-464f-8118-7eabea5be11c"
	// IndependenceTargetedProbe: "Whenever a creature you control becomes
	// the target of a spell or ability an opponent controls, you gain 1
	// life": a declared gain on the same event as ward.
	IndependenceTargetedProbe = "test-8342-targeted-probe"
	// IndependenceWardProbe: "Creatures you control have ward {1}".
	IndependenceWardProbe = "test-8342-ward-probe"
)

func opponentTargetsACreatureYouControl(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor == source.Controller || ev.StackItemID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsCreature()
}

func init() {
	effects.Register(effects.Spec{
		OracleID: IndependenceTargetedProbe,
		Name:     "Independence Targeted Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, opponentTargetsACreatureYouControl,
				"Independence Targeted Probe — you gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
	effects.Register(effects.Spec{
		OracleID: IndependenceWardProbe,
		Name:     "Independence Ward Probe",
		Triggered: []game.TriggeredAbility{
			effects.WardGranted(effects.WardMana("{1}"), "Independence Ward Probe — ward {1}", func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller && target.IsCreature()
			}),
		},
	})
}
