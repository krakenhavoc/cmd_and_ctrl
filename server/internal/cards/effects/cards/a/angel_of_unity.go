package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angel of Unity — Creature — Angel Cleric {1}{W}, 1/3 (Alchemy: Innistrad:
// Midnight Hunt, S82 GAP7 f124, #6479):
//
//	"Flying, lifelink
//	 Whenever this creature enters and whenever you cast a party spell,
//	 choose a party creature card in your hand. It perpetually gets +1/+1.
//	 (A party card or spell is a Cleric, Rogue, Warrior, or Wizard.)"
//
// One ability with two triggers (it entering, and you casting a Cleric,
// Rogue, Warrior or Wizard spell). The choice is the controller's, among the
// creature cards in their hand that have one of the four party types, as the
// ability resolves; a hand with none asks nothing. The change is perpetual
// (S7-04).
//
// No simplification.
func init() {
	const label = "Angel of Unity — choose a party creature card in your hand; it perpetually gets +1/+1"
	body := effects.Gap7ChooseInHand("choose-cards/gap7-f124-angel-of-unity-pump", label,
		effects.Gap7F124IsPartyCard,
		func(g *game.Game, id uuid.UUID) error {
			return g.PerpetuallyModifyForEffect(id, "Angel of Unity", game.ModifyPTMod(1, 1))
		})
	effects.Register(effects.Spec{
		OracleID:        "b7416785-651a-403b-ae64-8bc7251b5d3a",
		Name:            "Angel of Unity",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, body),
			effects.On(game.EventCast, effects.Gap7F124YouCastAPartySpell, label, body),
		},
	})
}
