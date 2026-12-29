package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curse of Opulence — Enchantment — Aura Curse for {R}:
//
//	"Enchant player
//	 Whenever enchanted player is attacked, create a Gold token. Each
//	 opponent attacking that player does the same."
//
// The Curse is in this batch for a structural reason rather than a
// power one: it is the card that proves the TargetPlayer branch of
// the attachment relation end to end. `Card.AttachedTo` is a
// TargetRef and not a card ID precisely so that "enchant player" has
// somewhere to live — a bare UUID could not say whether it named a
// seat or a permanent — and this is the card that exercises it,
// including the state-based action that puts the Curse in the
// graveyard when the enchanted player is eliminated.
//
// The one-red-mana political card: point it at whoever is ahead and
// the whole table is paid to attack them.
//
// It is one ability (CurseYouAndEachAttackingOpponent): "IS ATTACKED" is
// once per combat in paper (CR 506.3 — one or more creatures attacking that
// player). The engine emits one EventAttack per attacker, so it is batched
// by the OncePerBatch guard Professional Face-Breaker uses: one declaration
// is one batch (see docs/adding-cards.md). Without that, three attackers
// would make three Golds, which is STRONGER than printed and not shippable.
//
// "EACH OPPONENT ATTACKING THAT PLAYER DOES THE SAME": only the active
// player declares attackers in any one combat (CR 508.1), so that is at
// most one player per batch, and never the Curse's own controller ("each
// opponent"). The Gold is theirs; the ability is still the Curse
// controller's (CR 603.3a), so it is placed with their other triggers in
// APNAP order (CR 603.3b, #7466).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba0d3df2-3acf-46d7-8d64-8d67d1579adc",
		Name:         "Curse of Opulence",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPlayer(),
		Triggered: effects.CurseYouAndEachAttackingOpponentDo("Curse of Opulence — create a Gold token; the attacking opponent does the same",
			"Curse of Opulence — create a Gold token",
			"Curse of Opulence — the attacking opponent creates a Gold token",
			func(ctx *effects.Context, player uuid.UUID) error {
				return effects.CreateToken{Template: effects.GoldToken(), N: 1, Controller: player}.Apply(ctx)
			},
			effects.CreateToken{Template: effects.GoldToken(), N: 1},
			effects.TheAttackingOpponentCreates{Template: effects.GoldToken(), N: 1}),
	})
}
