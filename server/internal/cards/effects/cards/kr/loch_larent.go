package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Loch Larent — Land (Alchemy: Wilds of Eldraine, S82 GAP7 f101, #6479):
//
//	"Loch Larent enters tapped.
//	 {T}: Add {U}.
//	 {1}{U}, {T}: Scry 3. Target opponent gets a one-time boon with 'When you
//	 cast a creature spell, that creature enters tapped and with a stun
//	 counter on it.' Activate only during your turn and only once."
//
// The boon goes to the targeted opponent (CreateEmblem{Player}), who gets it
// when it resolves; the boon's trigger marks the creature spell on the stack
// with both clauses, so every entry replacement sees them (Tenacious Pup's
// shape). With the opponent gone (no legal target), the ability is removed
// from the stack and does nothing at all (CR 608.2b), as printed.
//
// No simplification.
func init() {
	const name = "Loch Larent"
	effects.Register(effects.Spec{
		OracleID:     "5c19c055-5350-4fd8-be90-8ce4ea132faf",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U}",
			Label:    "Add {U}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     "{1}{U}, {T}: Scry 3. Target opponent gets a one-time boon. Activate only during your turn and only once.",
			Purpose:   game.Purpose{Scry: 3},
			Cost:      effects.Plus(effects.ManaCost("{1}{U}"), effects.TapCost()),
			OnlyOnce:  true,
			Condition: effects.DuringYourTurn(),
			Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.Scry{N: 3}).Apply(ctx); err != nil {
					return err
				}
				return effects.TargetOpponentGetsAnEmblem(g, item)
			},
		}},
		Emblem: &effects.EmblemSpec{
			Label:     "Loch Larent boon",
			Text:      "When you cast a creature spell, that creature enters tapped and with a stun counter on it.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.Gap7F101StunnedCreatureBoon("Loch Larent boon — that creature enters tapped and with a stun counter on it")},
		},
	})
}
