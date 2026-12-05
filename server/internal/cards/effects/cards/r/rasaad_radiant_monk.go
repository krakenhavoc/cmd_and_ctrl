package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rasaad, Radiant Monk — Legendary Creature — Human Monk {2}{W}{W}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Rasaad, Monk of Selûne (S7-07):
//
//	"When this creature specializes, target creature card exiled with this
//	 creature perpetually loses all abilities and has base power and toughness
//	 1/1."
//
// "Exiled with this creature" is the link its source's exile carries (CR 607.2a;
// ExiledWithThis), read on the object that is Rasaad now, as it specialized
// (the card is the same object). The change is a perpetual one on the exiled
// card (S7-04): it loses its abilities and is 1/1 wherever it goes.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d58fdb22-4ff3-4cd6-91c8-aaaa76f85071",
		Name:         "Rasaad, Radiant Monk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisSpecializes("Rasaad, Radiant Monk — target creature card exiled with this creature perpetually loses all abilities and has base power and toughness 1/1",
					effects.Do(effects.PerpetuallyModify{Target: 0, Mods: append([]game.Mod{game.LoseAllAbilitiesMod()}, game.SetBasePTMods(1, 1)...)})),
				effects.ExiledWithThis(effects.TargetCardInExile("target creature card exiled with this creature", effects.Creature()))),
		},
	})
}
