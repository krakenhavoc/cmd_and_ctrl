package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vhal, Scholar of Elements — Legendary Creature — Human Wizard {2}{U}{R}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Vhal, Eager Scholar (S7-07):
//
//	"When this creature specializes, remove all study counters from it. When you
//	 do, Vhal, Scholar of Elements deals that much damage to target creature or
//	 planeswalker an opponent controls.
//	 {T}: Draw a card, then discard a card."
//
// "When you do" is a reflexive trigger (CR 603.12): it exists only if a counter
// was removed, and its target is chosen as it goes on the stack. The loot is Vhal, Eager Scholar's without the study counter.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "817dda5d-acfd-47f6-ba57-b41b17db4821",
		Name:         "Vhal, Scholar of Elements",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.VhalLootAbility(false)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Vhal, Scholar of Elements — remove all study counters; when you do, it deals that much damage to target creature or planeswalker an opponent controls",
				effects.VhalWhenYouDo("Vhal, Scholar of Elements — deals that much damage to target creature or planeswalker an opponent controls", effects.VhalElementsBody)),
		},
	})
}
