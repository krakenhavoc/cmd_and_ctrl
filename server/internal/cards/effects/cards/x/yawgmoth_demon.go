package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Yawgmoth Demon — Creature — Phyrexian Demon {4}{B}{B}, 6/6 (Antiquities, S82 OLD b885, #5640):
//
//	"Flying
//	 First strike
//	 At the beginning of your upkeep, you may sacrifice an artifact. If you don't, tap this
//	 creature and it deals 2 damage to you."
//
// The upkeep offers the sacrifice of any artifact you control (the Demon is not one); a "no", or no
// artifact to give, taps the Demon and has it deal 2 damage to you, as it last existed if it has
// left (CR 608.2h). Unlike Minion of Leshrac, the tap does not depend on the damage being dealt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6c54fc14-2af8-46e8-a4dc-b2a0a88ef2e1",
		Name:            "Yawgmoth Demon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "first strike"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Yawgmoth Demon — you may sacrifice an artifact; if you don't, tap this creature and it deals 2 damage to you", effects.OldB885YawgmothDemonUpkeep),
		},
	})
}
