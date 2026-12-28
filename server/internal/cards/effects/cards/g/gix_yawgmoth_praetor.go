package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gix, Yawgmoth Praetor — Legendary Creature — Phyrexian Praetor
// {1}{B}{B}, 3/3:
//
//	"Whenever a creature deals combat damage to one of your
//	 opponents, its controller may pay 1 life. If they do, they draw
//	 a card.
//	 {4}{B}{B}{B}, Discard X cards: Exile the top X cards of target
//	 opponent's library. You may play lands and cast spells from
//	 among cards exiled this way without paying their mana costs."
//
// Edric in black, with a price. The trigger watches EVERY creature
// that connects with one of Gix's controller's opponents — including
// creatures Gix's controller does not control — and the whole payoff
// belongs to the damaging creature's CONTROLLER, which the combat
// damage event carries in Actor. The trigger is still Gix's ability,
// so it goes on the stack under Gix's controller and is APNAP-ordered
// with their other triggers; only the question and the card go
// elsewhere.
//
// The "may" is asked as the ability RESOLVES rather than before it
// goes on the stack, because the payment is part of the effect:
// MayChoice is the CR 608.2 yes/no a resolving effect asks, and it
// takes any seat as its chooser (#568, #796). LifeCost is declared so
// the move list prices it (#547) — a bot at 1 life that could not see
// the price would answer "pay" and lose the game. The branch re-checks
// affordability when the answer arrives, since life moves between the
// question and the answer.
//
// The activated ability (#2527, ADR 0113's 2026-10-07 amendment):
// "Discard X cards" is the variable-count discard cost,
// effects.DiscardX, whose count IS the X announced with the activation
// (CR 602.2b) -- the discard twin of SacrificeX. The activator names
// that many cards in hand, they are discarded as the cost is paid
// (so a discard payoff triggers above the ability), and the effect
// reads the same number with ctx.X(). X may be zero (a legal, empty
// payment, CR 107.3a); XMatters tells the legal-move enumerator not to
// offer that no-op, as it does for any other card whose whole effect
// is X.
//
// The effect exiles the top X cards of the TARGET OPPONENT's library
// face up, and the activator plays lands and casts spells from among them
// while the ability resolves, one after another in any order, or not at
// all (CR 608.2g, #9256; the card's 2022-10-14 ruling says so, and that
// the cards can't be kept for later). Each spell is free, with X at 0
// (CR 107.3b), whatever its own timing. A land needs the activator's own
// turn and a land play left (CR 305.2b, 305.3), and is played as either
// of its land faces (CR 712.12). A card not played stays exiled.
//
// A card is exiled "this way" only if it actually went to exile, so a
// commander that goes to the command zone instead (CR 903.9) is not
// offered. Fewer than X cards in the library exile what is there. If the
// target is gone on resolution nothing is exiled, but the discards were
// paid.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "928d977e-cff0-4e0e-83bb-16d73a754f35",
		Name:         "Gix, Yawgmoth Praetor",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CreatureDealtCombatDamageToAnOpponentOf(ev, source.Controller, g)
			},
			Key: gixPayOneLifeLabel,
			// Actor is the dealing creature's controller, stamped at
			// emit time and carried on item.Trigger.Event — still valid
			// if the creature has since died to simultaneous combat
			// damage. The fill-in Build keeps the "no controller"
			// suppression; the payment itself is the row's Effect.
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
				if ev.Actor == uuid.Nil {
					return nil
				}
				return game.NewTriggeredItem(source, gixPayOneLifeLabel)
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				payer := item.Trigger.Event.Actor
				return effects.MayChoice{
					Player:   payer,
					Question: "Gix, Yawgmoth Praetor — pay 1 life to draw a card?",
					YesLabel: "Pay 1 life",
					NoLabel:  "Decline",
					LifeCost: gixLifePayment,
					Then:     effects.MayPayLifeDraw,
					Word:     "1",
				}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   gixExileLabel,
			Cost:    effects.Plus(effects.ManaCost("{4}{B}{B}{B}"), effects.DiscardX("X cards")),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				if x <= 0 {
					return nil
				}
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetPlayer {
						continue
					}
					return g.ExileTopKeyedForEffect(t.ID, item.Controller, x, ctx.ItemTail(gixExiled))
				}
				return nil
			},
		}},
	})
}

// gixExiled offers the lands and spells among the cards that reached exile.
// An on-disk key: never renamed, never reused.
var gixExiled = effects.CardTail("gix-yawgmoth-praetor/offer-plays", func(ctx *effects.Context, o game.TailOutcome) error {
	effects.OfferFreePlaysFromExile(ctx, "Gix, Yawgmoth Praetor", o.IDs)
	return nil
})

// gixExileLabel is the activated ability as printed.
const gixExileLabel = "{4}{B}{B}{B}, Discard X cards: Exile the top X cards of target opponent's library. You may play lands and cast spells from among cards exiled this way without paying their mana costs."

// gixPayOneLifeLabel is the stack label.
const gixPayOneLifeLabel = "Gix, Yawgmoth Praetor — its controller may pay 1 life to draw a card"

// gixLifePayment is the printed 1.
const gixLifePayment = 1
