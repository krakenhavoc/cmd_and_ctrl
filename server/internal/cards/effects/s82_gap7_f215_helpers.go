package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f215_helpers.go — shared shapes of the GAP7 batch f215 scheme
// cards (Archenemy, ADR 0231, seam S7-19, #6479).

// F215ScarecrowToken is the 4/4 colorless Scarecrow artifact creature token
// with vigilance (I Am Untouchable, Kneel Before My Legions).
func F215ScarecrowToken() game.Card {
	return TokenCard("4/4 colorless Scarecrow artifact with vigilance")
}

// F215IsYourCommander is "your commander" read off a permanent: a card
// `you` own that carries the commander designation (CR 903.3), whoever
// controls it. A token is never a commander (CR 707.2).
func F215IsYourCommander(c *game.Card, you uuid.UUID) bool {
	return c != nil && c.CommanderForEffect() && c.CommanderPlayer() == you && !c.IsToken()
}

// F215CombatDamageDealtToYou is "when combat damage is dealt to you": combat
// damage to the source's controller, from any source. Paired with
// OncePerBatch, a combat damage step is one trigger however many creatures
// dealt it.
func F215CombatDamageDealtToYou(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source != nil && ev.Kind == game.EventDealDamage && ev.Combat && ev.Amount > 0 &&
		ev.Target == source.Controller
}

// F215WithModes declares a triggered ability's CR 700.2 mode clause (a
// scheme's "When you set this scheme in motion, choose one —"): the modes
// are chosen as the ability is put on the stack (CR 603.3c) and each
// option's body runs as it resolves.
func F215WithModes(t game.TriggeredAbility, modes *game.ModeSpec) game.TriggeredAbility {
	t.Modes = modes
	return t
}
