package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lorthos.go — Lorthos, the Tidemaker's attack trigger, shared by the card
// (cards/kr/lorthos_the_tidemaker.go) and the Lorthos, the Tidemaker token
// Map to Lorthos's Temple creates (S82 GAP6, #5465):
//
//	"Whenever Lorthos attacks, you may pay {8}. If you do, tap up to eight
//	 target permanents. Those permanents don't untap during their
//	 controllers' next untap steps."
//
// The targets are chosen when the trigger goes on the stack (CR 603.3d),
// before anyone knows whether {8} will be paid, as printed: this is not a
// reflexive trigger. The payment is MayPay's prompt, and the paid branch
// (LorthosPaid) taps whichever of the chosen permanents are still legal
// targets and then makes each of them skip its controller's next untap step
// (TapAndFreeze).

// LorthosAttackTrigger is the printed trigger.
func LorthosAttackTrigger() game.TriggeredAbility {
	return Targeting(
		WheneverThisAttacks("Lorthos, the Tidemaker — you may pay {8}",
			func(g *game.Game, item *game.StackItem) error {
				return MayPay{
					Chooser:  item.Controller,
					Cost:     "{8}",
					Question: "Lorthos, the Tidemaker — pay {8} to tap up to eight target permanents?",
					Then:     LorthosPaid,
				}.Apply(NewContext(g, item))
			}),
		TargetPermanent("up to eight target permanents").WithCount(0, 8))
}

// LorthosPaid taps the chosen permanents that are still legal targets and
// freezes them through their controllers' next untap steps. An on-disk key.
var LorthosPaid = PayUnlessBranches("pay-unless/lorthos-tap-and-freeze",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		var ids []uuid.UUID
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard {
				ids = append(ids, t.ID)
			}
		}
		return TapAndFreeze{Targets: ids, Label: "Lorthos, the Tidemaker"}.Apply(ctx)
	}, nil)

// LorthosToken is Map to Lorthos's Temple's "Lorthos, the Tidemaker token":
// the card Lorthos, the Tidemaker as a token, a legendary 8/8 blue Octopus
// with its attack trigger. No token card was printed for it.
func LorthosToken() game.Card { return TokenFromCatalog(printedLorthosToken) }

// printedLorthosToken is the Lorthos token with the card's characteristics.
func printedLorthosToken() TokenTemplate {
	return TokenTemplate{
		Slug: "lorthos-the-tidemaker",
		Card: game.Card{
			Name:      "Lorthos, the Tidemaker",
			TypeLine:  "Token Legendary Creature — Octopus",
			ManaCost:  "{5}{U}{U}{U}",
			Power:     8,
			Toughness: 8,
			Colors:    []string{"U"},
		},
		Triggered: []game.TriggeredAbility{LorthosAttackTrigger()},
		Text:      "Whenever Lorthos attacks, you may pay {8}. If you do, tap up to eight target permanents. Those permanents don't untap during their controllers' next untap steps.",
	}
}
