package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dazzling Flameweaver — Creature — Lizard Warlock {1}{B}{R}, 3/3
// (Alchemy: Bloomburrow, Arena; S82 gap7 batch f207, #6479):
//
//	"Menace
//	 Ward—Pay 3 life.
//	 Whenever one or more creatures you control deal combat damage to a
//	 player, conjure a random card from Dazzling Flameweaver's spellbook into
//	 exile. You may play that card until the end of your next turn."
//
// Ward is ward.go's life cost (CR 702.21). The trigger is one per player the
// controller's creatures connect with in a combat damage step (CR 603.2c);
// the card is drawn at random from the S7-18 list on the keyed pick stream
// and conjured into exile (ConjureRandomFromSpellbook), then a stored
// permission lets the controller play it (a land too) until the end of
// their next turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "109b2fba-6477-4fc6-8e25-4aff574ae6bd",
		Name:            "Dazzling Flameweaver",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardLife(3), "Dazzling Flameweaver — ward, pay 3 life"),
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
				"Dazzling Flameweaver — conjure a random card from Dazzling Flameweaver's spellbook into exile; you may play it until the end of your next turn",
				effects.Do(effects.ConjureRandomFromSpellbook{
					Book: effects.CheckSpellbook("Dazzling Flameweaver"), Zone: game.ZoneExile, ThenTail: dazzlingFlameweaverPlay,
				})),
		},
	})
}

// dazzlingFlameweaverPlay is "You may play that card until the end of your
// next turn", on the conjured card in exile. An on-disk key: never renamed,
// never reused.
var dazzlingFlameweaverPlay = effects.CardTail("spellbook/dazzling-flameweaver-play", func(ctx *effects.Context, o game.TailOutcome) error {
	effects.GrantPlayDraftedFromExile(ctx, o.IDs, ctx.Game.UntilEndOfYourNextTurnDuration(ctx.Controller()), false,
		"Dazzling Flameweaver", "Dazzling Flameweaver — you may play that card until the end of your next turn")
	return nil
})
