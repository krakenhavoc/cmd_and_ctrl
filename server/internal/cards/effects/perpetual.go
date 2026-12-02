package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// perpetual.go — the catalog side of S82 GAP7 seam S7-04 (#6479):
// perpetual changes beyond a keyword. The engine half is
// game/perpetual.go (Card.Perpetual, applied in its layers on the
// battlefield and folded onto the baseline in every other zone). A
// perpetual change is one or more game.Mods of the kinds
// game.PerpetualModKindAllowed lists:
//
//	"perpetually gets +X/+Y"                game.ModifyPTMod(x, y)
//	"perpetually has base power and …"     game.SetBasePTMods(p, t)
//	"perpetually loses all abilities"       game.LoseAllAbilitiesMod()
//	"perpetually gains '<text ability>'"    game.GrantAbilitiesMod(<bundle key>)
//	"perpetually becomes a <type> …"        game.AddTypesMod / AddSubtypesMod
//	"perpetually becomes <colour>"          game.SetColorsMod / AddColorsMod
//
// A gained text ability is a bundle the card registers in Spec.Grants
// (ADR 0093), never a func on the card. "Perpetually gains <keyword>" is
// still PerpetuallyGainKeyword (conjure.go).

// PerpetuallyModifyCard is "<card> perpetually <mods>" for the card `id`,
// wherever it is. The change is attributed to the resolving item's
// source by name. A card that is gone changes nothing.
func PerpetuallyModifyCard(ctx *Context, id uuid.UUID, mods ...game.Mod) error {
	if id == uuid.Nil {
		return nil
	}
	name := ""
	if src, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		name = src.Name
	}
	return ctx.Game.PerpetuallyModifyForEffect(id, name, mods...)
}

// PerpetuallyModify is "<target> perpetually <mods>": the item's target
// in slot Target, if it is still legal as the ability resolves (CR
// 608.2b).
type PerpetuallyModify struct {
	Target int
	Mods   []game.Mod
}

func (p PerpetuallyModify) Apply(ctx *Context) error {
	t, ok := ctx.ClauseTarget(p.Target)
	if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
		return nil
	}
	return PerpetuallyModifyCard(ctx, t.ID, p.Mods...)
}

// PerpetuallyModifySelf is "<this> perpetually <mods>" for the item's
// own source card, wherever it is ("this creature perpetually gets
// -1/-1"). It changes the source only while it is still the object that
// made the item (CR 400.7).
type PerpetuallyModifySelf struct {
	Mods []game.Mod
}

func (p PerpetuallyModifySelf) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
		return nil
	}
	return PerpetuallyModifyCard(ctx, ctx.Source(), p.Mods...)
}

// BoonCreatureSpellPerpetualPT is a boon's one triggered ability, "When
// you cast a(nother|your next) creature spell, it perpetually gets
// +P/+T" (Valiant Farewell, Mephit's Enthusiasm). The boon is
// EmblemSpec{Boon: true}, so the trigger triggers once and the boon is
// gone (ADR 0099 amendment 2026-11-24). When FromNumber is set, the
// power is the number the boon was created with ("+X/+0, where X is the
// noted number", game.CreateEmblemWithNumberForEffect), read as the
// trigger is put on the stack, while the boon is still there.
//
// The change goes on the creature spell's card only while it is still
// that spell (CR 400.7): a spell countered in response gets nothing.
func BoonCreatureSpellPerpetualPT(label string, power, toughness int, fromNumber bool) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		p := power
		if fromNumber {
			p = item.Params.Amount
		}
		if p == 0 && toughness == 0 {
			return nil
		}
		return PerpetuallyModifyCard(NewContext(g, item), obj.ID, game.ModifyPTMod(p, toughness))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		if fromNumber && source != nil {
			item.Params.Amount = source.ChosenNumber
		}
		return item
	}
	return t
}
