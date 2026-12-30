package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Archmage Emeritus — Creature — Human Wizard {2}{U}{U}, 2/2 (EDHREC
// rank 255):
//
//	"Magecraft — Whenever you cast or copy an instant or sorcery
//	 spell, draw a card."
//
// The spellslinger deck's card-draw engine; Storm-Kiln Artist's
// trigger with a draw where the Treasure was. The trigger goes on
// the stack above the spell that caused it and resolves first, so
// the card is in hand before the spell resolves — as in paper.
//
// The "or copy" half rides EventSpellCopied (createSpellCopyLocked), so
// a copy of an instant or sorcery you control draws too (CR 207.2c). No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8305d576-21d8-4ce7-8eda-a7cd9793aca5",
		Name:         "Archmage Emeritus",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #10226: the row declares its draw, so the bot counts it against
			// its library before each instant or sorcery it casts.
			effects.TriggerWithPurpose(effects.Magecraft("Archmage Emeritus — draw a card (magecraft)", effects.Do(effects.DrawCards{N: 1})),
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastPayoffInstantOrSorcery, Draws: 1}),
		},
	})
}
