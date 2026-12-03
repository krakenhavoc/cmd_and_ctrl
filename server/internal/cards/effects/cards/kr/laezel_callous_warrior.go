package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Callous Warrior — Legendary Creature — Gith Warrior {3}{W}{B}, 3/6
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Lae'zel, Githyanki Warrior (S7-07):
//
//	"Double strike
//	 When this creature enters or specializes, return up to two target
//	 creature cards with total mana value 3 or less from your graveyard to
//	 the battlefield."
//
// The targets are held to the total as they are chosen and again as the ability
// resolves (the set rule of Phoenix, Warden of Fire's chapter III); the ones
// still legal enter together.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d722052b-c91a-4044-afdd-bf5ee1077d82",
		Name:            "Lae'zel, Callous Warrior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEntersOrSpecializes("Lae'zel, Callous Warrior — return up to two creature cards with total mana value 3 or less from your graveyard to the battlefield", effects.PutEveryLegalTargetCardFromGraveyardOntoBattlefield),
				effects.TargetCardInGraveyard("up to two target creature cards with total mana value 3 or less from your graveyard",
					effects.Creature(), effects.YouOwn()).WithCount(0, 2).WithTotal(effects.TotalManaValueAtMost(3))),
		},
	})
}
