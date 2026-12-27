package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Selvala, Heart of the Wilds — Legendary Creature — Elf Scout
// {1}{G}{G}, 2/3:
//
//	"Whenever another creature enters, its controller may draw a card
//	 if its power is greater than each other creature's power.
//	 {G}, {T}: Add X mana in any combination of colors, where X is
//	 the greatest power among creatures you control."
//
// The green ramp legend that turns one fatty into a whole turn. Two
// clauses, and each has a trap in it.
//
// The TRIGGER is political: it watches EVERY creature that enters,
// not only the ones its controller controls, and the "may" and the
// draw both belong to the ENTERING creature's controller. That is
// why it is not WheneverAnotherCreatureEntersUnderYourControl and why
// the optional prompt carries a Chooser override, exactly as Edric,
// Spymaster of Trest does — the trigger is still Selvala's ability
// and sits on the stack under Selvala's controller, but the question
// and the card go to the other seat.
//
// "Greater than EACH OTHER creature's power" is strictly greater than
// every other creature on the battlefield, any controller, ties
// losing. The "if" does not follow the trigger condition, so it is no
// intervening "if" (CR 603.4): she triggers for every other creature,
// and the powers are compared only as the ability resolves (her
// rulings), the creature's own as it last was if it has left
// (CR 608.2h). When it isn't the greatest, nobody is asked.
//
// The MANA ABILITY is "in any combination of colors", which is X
// independent any-colour picks (AnyCombinationOfColors) and NOT
// "X mana of any one color" (OneColorOfAmount, Nykthos). With a 5/5
// out this is five separate picks and can pay {W}{U}{B}{R}{G};
// written the other way it would be locked to one colour, which is a
// different and much worse card. X is the greatest power among
// creatures the ACTIVATOR controls — Selvala herself included, since
// the text says "creatures you control" and not "other" — and a
// negative or zero X produces the empty string, which adds nothing
// while the ability still costs {G} and taps her.
//
// Summoning sickness applies: the cost has {T} on a creature
// (CR 302.6), and the engine enforces it inside ActivateManaAbility.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d725121-e50c-42f0-9128-56802f07c89e",
		Name:         "Selvala, Heart of the Wilds",
		Completeness: effects.CompletenessFull,
		// InterveningIf's resolution half only: the condition is read
		// before the "may" is asked, and AppliesTo doesn't look at it.
		Triggered: []game.TriggeredAbility{effects.MayDraw(effects.InterveningIf(selvalaGreatestPowerEntered, game.TriggeredAbility{
			Watches:    []game.EventKind{game.EventETB},
			EntryWatch: game.EntryWatch{Creature: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := selvalaCreatureEntered(ev, source, g)
				return ok
			},
			Key: selvalaDrawLabel,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				entered, ok := selvalaCreatureEntered(ev, source, g)
				if !ok {
					return nil
				}
				item := game.NewTriggeredItem(source, selvalaDrawLabel)
				item.Params.Player = entered.Controller
				item.Params.Object.ID = entered.InstanceID
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DrawCards{Player: item.Params.Player, N: 1}.Apply(effects.NewContext(g, item))
			},
			OptionalPrompt: &game.TriggerOptionalPrompt{
				Question: "Selvala, Heart of the Wilds — draw a card?",
				Chooser: func(ev game.Event, source *game.Card, g *game.Game) uuid.UUID {
					entered, ok := selvalaCreatureEntered(ev, source, g)
					if !ok {
						// Nil falls back to the source's controller,
						// and Build declines the trigger anyway.
						return uuid.Nil
					}
					return entered.Controller
				},
			},
		}), 1)},
		ManaAbilities: []effects.ManaAbility{{
			Cost:           effects.ManaAbilityCost{Tap: true, Mana: "{G}"},
			ProducedAmount: effects.ProducedAnyCombinationOfColors(selvalaGreatestPower),
			Label:          "{G}, {T}: Add X mana in any combination of colors, where X is the greatest power among creatures you control",
		}},
	})
}

// selvalaDrawLabel is the stack label, shared by the Build and the
// resolution so the "once per" reads cannot disagree.
const selvalaDrawLabel = "Selvala, Heart of the Wilds — its controller may draw a card"

// selvalaCreatureEntered answers "another creature entered", returning
// the entering creature so the caller can read its controller.
//
// Caller holds g.mu.
func selvalaCreatureEntered(ev game.Event, source *game.Card, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsCreature() {
		return game.Card{}, false
	}
	return c, true
}

// selvalaGreatestPowerEntered is "if its power is greater than each other
// creature's power" as the ability resolves: strictly greater than every
// OTHER creature on the battlefield, whoever controls it. A tie is not
// greater, so two 5/5s entering back to back draw nothing. The creature's
// own card, back on the battlefield as a new object, is another creature
// (CR 400.7).
var selvalaGreatestPowerEntered = effects.CondBoard{
	Name: "its power is greater than each other creature's power",
	Test: func(ctx *effects.Context) bool {
		entered, ok := ctx.TriggeringPermanent()
		if !ok {
			return false
		}
		ref := ctx.Trigger().Object.Ref()
		for _, other := range ctx.Game.BattlefieldCardsForEffect() {
			if !other.IsCreature() || (other.InstanceID == ref.ID && other.ObjectEpoch == ref.Epoch) {
				continue
			}
			if other.PowerForComparison() >= entered.Power {
				return false
			}
		}
		return true
	},
}

// selvalaGreatestPower is the mana ability's X, in the shape
// ProducedAnyCombinationOfColors wants.
func selvalaGreatestPower(g *game.Game, controller, _ uuid.UUID) int {
	return effects.B42GreatestPowerControlledBy(g, controller)
}
