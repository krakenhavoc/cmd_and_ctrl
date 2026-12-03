package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f132_helpers.go — S82 GAP7 batches f132 and f133 (#6479): the
// shared vocabulary of the perpetual-change cards in the Alchemy sets
// Territory (Tarkir Dragonstorm), Wilds of Eldraine and Lost Caverns.

// BeheldCards is the card the caster named to behold when they cast this
// spell (CR 701.4a), as the announcement recorded it (PaidCost.Beheld):
// "if a Dragon creature was beheld, it perpetually gets +2/+2" is that
// card, wherever it is now. Nil when the offer was declined, for an
// exiling behold and for every ability item.
func (c *Context) BeheldCards() []uuid.UUID {
	if c.Item == nil || !c.WasBeheld() {
		return nil
	}
	return append([]uuid.UUID(nil), c.Item.Paid.Beheld...)
}

// Gap7TurnTargetIntoFrog is "Until end of turn, target creature loses all
// abilities and becomes a blue Frog with base power and toughness 1/1"
// (Turn to Frog's resolution, Amphibian Accident's): one until-end-of-turn
// effect locked as the spell resolves (CR 611.2c) over the clause's
// first target, its parts in their layers at one timestamp.
func Gap7TurnTargetIntoFrog(label string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		id := FirstLegalBattlefieldTarget(ctx)
		if id == uuid.Nil {
			return nil
		}
		return UntilEndOfTurn(ctx, id, nil, label,
			game.SetTypesMod([]string{"Creature"}, ctx.TextSubtypes("Frog")),
			game.SetColorsMod(ctx.TextColor("U")),
			game.LoseAllAbilitiesMod(),
			game.SetBasePowerMod(1),
			game.SetBaseToughnessMod(1),
		)
	}
}

// Gap7PerpetualSelfWhere is a triggered ability's "<this> perpetually gets
// +1/+1 ... This ability also triggers if this card is in <zones>": the
// card's own perpetual change, made wherever it is (S7-04), from the
// battlefield and the listed zones (CR 113.6). `when` is the trigger's
// event test.
func Gap7PerpetualSelfWhere(kind game.EventKind, when func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool, label string, mods []game.Mod, zones ...game.ZoneKind) game.TriggeredAbility {
	t := On(kind, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return source != nil && when(ev, source, lki, g)
	}, label, Do(Instruction(func(ctx *Context) error {
		return PerpetuallyModifyCard(ctx, ctx.Source(), mods...)
	})))
	t.Zones = append([]game.ZoneKind{game.ZoneBattlefield}, zones...)
	return t
}

// Gap7GrantToBouncedTail is the tail of "Return it to its owner's hand. That
// card perpetually gains '<ability>'": told the card that reached a hand, it
// gives the bundle `grant` (a key some card declares in Spec.Grants) to
// that card, perpetually. `key` is the tail's on-disk identity: never
// renamed, never reused.
func Gap7GrantToBouncedTail(key, grant string) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(grant)); err != nil {
				return err
			}
		}
		return nil
	})
}
