package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// slice296c_helpers.go — shared bodies behind roadmap slice 296-c
// (the Equipment slice: Helm of the Host, Commander's Plate, The
// Reaver Cleaver, Brotherhood Regalia, Hammer of Nazahn, Buster
// Sword, Tarrian's Soulcleaver, Conqueror's Flail, Embercleave,
// Caduceus Staff of Hermes, Bloodforged Battle-Axe, Sting the
// Glinting Dagger, Illusionist's Bracers). Own file per the #231
// convention.

// attachedHostFor looks up the permanent an attachment (equipment or
// aura) with instance ID `sourceID` is currently attached to. Nil
// when the source can't be found or isn't attached to a card — a
// quiet no-op rather than an error, the same posture every other
// attachment read in this package takes.
func AttachedHostFor(g *game.Game, sourceID uuid.UUID) *game.Card {
	src, ok := g.LookupCardForEffect(sourceID)
	if !ok {
		return nil
	}
	return g.AttachedHostOf(&src)
}

// AttachedHostObject is "equipped creature" or "enchanted <permanent>" as
// the resolving ability's source has it: what it is attached to now, or
// what it was attached to as it last existed on the battlefield once it
// has gone (CR 608.2h, Helm of the Host's 2018-04-27 ruling). False when
// it was attached to nothing, which includes a host that left first.
func AttachedHostObject(ctx *Context) (game.ObjectRef, bool) {
	if info, ok := ctx.SourcePermanent(); ok && info.Left {
		if info.AttachedObject == nil {
			return game.ObjectRef{}, false
		}
		return *info.AttachedObject, true
	}
	host := AttachedHostFor(ctx.Game, ctx.Source())
	if host == nil {
		return game.ObjectRef{}, false
	}
	return game.ObjectRef{ID: host.InstanceID, Epoch: host.ObjectEpoch}, true
}

// AttachedHostCopyTemplate is a token copy of the equipped or enchanted
// permanent (AttachedHostObject), from its last-known copiable values when
// that object has gone too. False when there is nothing to copy.
func AttachedHostCopyTemplate(ctx *Context) (game.Card, bool) {
	host, ok := AttachedHostObject(ctx)
	if !ok {
		return game.Card{}, false
	}
	if info, ok := ctx.Game.PermanentForEffect(host); ok && !info.Left {
		return TokenCopyTemplate(ctx.Game, host.ID)
	}
	return ctx.Game.TokenCopyTemplateForObjectForEffect(host)
}

// dealtCombatDamageToPlayerOrPlaneswalkerByAttached is The Reaver
// Cleaver's trigger condition: "whenever THIS CREATURE [the equipped
// creature] deals combat damage to a player or planeswalker". The
// Swords' attachedCreatureDealtCombatDamageToPlayer widened to also
// match a planeswalker target, which none of the existing Swords
// need.
func DealtCombatDamageToPlayerOrPlaneswalkerByAttached(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
		return false
	}
	if !source.IsAttachedTo(ev.Source) {
		return false
	}
	if g.PlayerByIDForEffect(ev.Target) != nil {
		return true
	}
	c, ok := g.LookupCardForEffect(ev.Target)
	return ok && c.IsPlaneswalker()
}

// anotherArtifactOrCreaturePutIntoGraveyardFromBattlefield is
// Tarrian's Soulcleaver's trigger condition. "Another" excludes only
// the Soulcleaver's own instance, per the printed "another" — the
// equipped creature dying counts, which is the whole reason the card
// still grows when its own carrier trades in combat.
func AnotherArtifactOrCreaturePutIntoGraveyardFromBattlefield(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard {
		return false
	}
	if ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	return LeftAsType(ev, c, "artifact") || LeftAsType(ev, c, "creature")
}

// colorsAmongPermanentsControlledBy counts the distinct colors among
// the permanents `source`'s controller controls — Conqueror's Flail's
// "for each color among permanents you control". Colorless permanents
// contribute nothing, which is correct: a colorless-only board makes
// the Flail a plain +0/+0.
func ColorsAmongPermanentsControlledBy(g *game.Game, source *game.Card) int {
	if g == nil || source == nil {
		return 0
	}
	seen := map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != source.Controller {
			continue
		}
		for _, color := range []string{"W", "U", "B", "R", "G"} {
			if !seen[color] && c.HasColor(color) {
				seen[color] = true
			}
		}
	}
	return len(seen)
}

// removeLegendaryFromTypeLine strips the "Legendary" supertype from a
// token template's type line — Helm of the Host's and Miirym's "except
// the token isn't legendary". A token template's line is "Token
// Legendary Creature — Dragon" (TokenCopyTemplate prepends the Token
// supertype), so the word is removed wherever it stands among the
// supertypes, not only at the front. A type line that never carried
// it is returned unchanged.
func RemoveLegendaryFromTypeLine(tl string) string {
	const word = "Legendary "
	for i := 0; i+len(word) <= len(tl); i++ {
		if tl[i:i+len(word)] != word {
			continue
		}
		// Whole word: at the start or after a space, and before the
		// dash that ends the supertypes and card types.
		if i > 0 && tl[i-1] != ' ' {
			continue
		}
		if dash := strings.Index(tl, "—"); dash >= 0 && dash < i {
			continue
		}
		return tl[:i] + tl[i+len(word):]
	}
	return tl
}
