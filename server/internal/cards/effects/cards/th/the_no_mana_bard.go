package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The No Mana Bard — Legendary Creature — Human Bard {B}{B}, 2/2 (Unknown
// Event, S82 GAP11 k005, #6479):
//
//	"If a player would create a Treasure token, instead an opponent of your
//	 choice loses 2 life.
//	 Whenever The No Mana Bard attacks, you may pay {5}{R}{G}. If you do,
//	 you may put a creature card from your hand onto the battlefield tapped
//	 and attacking."
//
// The replacement is S11-05's token-creation window that asks
// (game/token_life_loss_instead.go), under the owner's Q27 reading
// (docs/rulings/un-readings.md): per Treasure, one opponent chosen per
// Treasure. Any player's creation is replaced; the other tokens of the same
// instruction are still created, and a doubler is ordered against it by the
// creating player (CR 616.1).
//
// The attack trigger pays through the keyed "you may pay" prompt, then
// offers the creature through the shared hand-attacker putter, which asks
// what it attacks (CR 508.4).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "369d7e9c-ad11-4d06-a4a8-cdc65fe62141",
		Name:            "The No Mana Bard",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Each Treasure is replaced on its own: for every Treasure a player would create, you choose an opponent who loses 2 life."},
		Replacements: []game.ReplacementEffect{{
			RowLabel: "If a player would create a Treasure token, instead an opponent of your choice loses 2 life",
			Label:    "The No Mana Bard: an opponent loses 2 life instead of each Treasure",
			Watches:  []game.EventKind{game.EventTokenCreated},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventCreateTokens &&
					ev.TokenTemplatesMatch(func(t game.Card) bool { return t.HasSubtype("Treasure") })
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			TokenLifeLossInstead: &game.TokenLifeLossInstead{Subtype: "Treasure", Life: 2},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks(noManaBardAttackLabel, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{5}{R}{G}",
					Question: "The No Mana Bard — pay {5}{R}{G} to put a creature card from your hand onto the battlefield tapped and attacking?",
					Then:     noManaBardPaid,
				}.Apply(ctx)
			}),
		},
	})
}

const noManaBardAttackLabel = "The No Mana Bard — you may pay {5}{R}{G}. If you do, you may put a creature card from your hand onto the battlefield tapped and attacking"

// noManaBardPaid is "if you do": the creature offer. An on-disk key: never
// renamed, never reused.
var noManaBardPaid = effects.PayUnlessBranches("pay-unless/s82-gap11-k005-the-no-mana-bard",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		noManaBardPutter.Offer(ctx.Game, ctx.Item, effects.HandCardsMatching(ctx.Game, ctx.Controller(), effects.Creature()),
			"The No Mana Bard — you may put a creature card from your hand onto the battlefield tapped and attacking")
		return nil
	}, nil)

var noManaBardPutter = effects.NewHandAttackerPutter("s82-gap11-k005-the-no-mana-bard", "The No Mana Bard",
	effects.EnteredTail("s82-gap11-k005-the-no-mana-bard/entered", func(*effects.Context, uuid.UUID, game.TailOutcome) error { return nil }))
