package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RhysticTrigger is "Whenever an opponent casts a spell, you may draw a card
// unless that player pays {1}." (Rhystic Study, White Rhystic Study): the cast
// trigger, the caster's "pay {1}?" and, when the tax goes unpaid, the
// controller's "draw a card?". declineKey and drawKey are the two on-disk
// continuation keys (a table waiting on either is a restore point, #4256,
// #4264): never renamed, never reused, one pair per card.
func RhysticTrigger(name, declineKey, drawKey string) game.TriggeredAbility {
	draw := MayAnswer(drawKey, func(ctx *Context, r game.ConfirmAnswer) error {
		if !r.Accepted {
			return nil
		}
		return DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
	})
	decline := PayUnlessElse(declineKey, func(ctx *Context, _ game.PayUnlessAnswer) error {
		return MayChoice{
			Question: name + " — draw a card?",
			Draws:    1,
			Then:     draw,
		}.Apply(ctx)
	})
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventCast},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return g.IsOpponent(source.Controller, ev.Actor)
		},
		Key: name + " — draw unless caster pays {1}",
		// What a decline gives the controller (ADR 0126 §6): the card a
		// tax-paying bot weighs (ADR 0136, 2026-10-09).
		Purpose: game.Purpose{Draws: 1},
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			return PayUnless{
				Chooser:  ctx.Trigger().Event.Actor,
				Cost:     "{1}",
				Question: name + " — pay {1}?",
				Else:     decline,
			}.Apply(ctx)
		},
	}
}

// F080WindmillToken is Windmill Slam's 4/4 colorless Windmill artifact creature
// token with defender. No token card was printed for it and it has no ability
// beyond the keyword, so it is a plain template, not a catalog row.
func F080WindmillToken() game.Card {
	return game.Card{
		Name:      "Windmill",
		TypeLine:  "Token Artifact Creature — Windmill",
		Power:     4,
		Toughness: 4,
		Keywords:  []string{"defender"},
	}
}

// F080AnimatedRoleToken is Wistful Puppeteer's Animated Role: a colorless Aura
// Role token with "Enchant permanent. Enchanted permanent is a 4/4 artifact
// creature."
func F080AnimatedRoleToken() game.Card { return TokenFromCatalog(printedF080AnimatedRoleToken) }

// printedF080AnimatedRoleToken is the Role as PRINTED: no token card was
// printed for it, so the key is the slug, an on-disk identity that is never
// renamed. Its enchant clause is "enchant permanent" (the reminder text says
// "enchanted permanent"), so a noncreature artifact is a legal host. The 4/4 is
// a layer-7b set and the creature type a layer-4 addition, so counters and
// anthems still apply on top.
func printedF080AnimatedRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "animated-role",
		Card:    roleCard("Animated Role"),
		Enchant: TargetPermanent("permanent"),
		Static: []game.StaticAbility{
			{
				Label:     "Enchanted permanent is an artifact creature.",
				Layer:     game.Layer4Type,
				AppliesTo: AttachedToSource,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					AddArtifactCreatureTypes(c)
				},
			},
			SetAttachedBasePT(4, 4),
		},
		Text: "Enchant permanent\nEnchanted permanent is a 4/4 artifact creature.",
	}
}

// F080CreateAnimatedRole is "create an Animated Role token attached to <host>".
// A host that is not on the battlefield creates nothing (CR 303.4f, 303.7); a
// creature host is legal here, since the Role enchants any permanent.
func F080CreateAnimatedRole(ctx *Context, host uuid.UUID) error {
	z := ctx.Game.FindCardZoneForEffect(host)
	if host == uuid.Nil || z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	tail := ctx.Tail(roleAttachToHost)
	tail.Carry = []uuid.UUID{host}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template: RuleDefinedToken(F080AnimatedRoleToken()),
			Count:    1,
		}},
	}, tail)
}

// AddArtifactCreatureTypes adds the artifact and creature card types to a
// characteristic: the layer-4 write of "becomes an artifact creature" (War
// Balloon, Animated Role), in addition to what it already is.
func AddArtifactCreatureTypes(c *game.Characteristic) {
	for _, t := range []string{"Artifact", "Creature"} {
		if !slices.Contains(c.Types, t) {
			c.Types = append(c.Types, t)
		}
	}
}
