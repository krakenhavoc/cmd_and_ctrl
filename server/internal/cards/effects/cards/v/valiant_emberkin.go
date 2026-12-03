package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Valiant Emberkin — Enchantment Creature — Mouse Glimmer {1}{R}{W}, 1/2
// (Alchemy: Duskmourn, S82 GAP7 f121, #6479):
//
//	"Haste
//	 Whenever this creature enters or attacks, target creature you control
//	 perpetually gets +1/+0.
//	 If a creature you control becoming the target of a spell or ability causes
//	 a triggered ability of a permanent you control to trigger, that ability
//	 triggers an additional time."
//
// The doubler (CR 603.2d) applies to a triggered ability of a permanent you
// control whose cause is a creature you control becoming a target, this
// creature's own enters and attacks trigger included once it has a target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d56ae143-b5d4-4fe5-86d5-6d23891856db",
		Name:            "Valiant Emberkin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEntersOrAttacks("Valiant Emberkin — target creature you control perpetually gets +1/+0",
					effects.Do(effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.ModifyPTMod(1, 0)}})),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
		TriggerDoublers: []game.TriggerDoubler{valiantEmberkinDoubler()},
	})
}

func valiantEmberkinDoubler() game.TriggerDoubler {
	d := effects.DoublesAbilitiesOf(nil, effects.DoublesAbilitiesOfOptions{
		SourceMatch: func(g *game.Game, q game.TriggerDoublingQuery) bool {
			if q.Event.Kind != game.EventBecomesTarget || !q.SourceIsPermanent {
				return false
			}
			c, ok := g.LookupCardForEffect(q.Event.CardID)
			return ok && c.IsCreature() && c.Controller == q.DoublerLKI.Controller
		},
	})
	d.Label = "Valiant Emberkin"
	d.RowLabel = "A triggered ability of a permanent you control triggers an additional time when a creature you control becomes the target of a spell or ability."
	return d
}
