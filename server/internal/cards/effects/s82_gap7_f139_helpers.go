package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f139_helpers.go — S82 GAP7 batch f139 (#6479): the specialized
// Jaheira and Karlach cards (seam S7-07, specialize).

// Gap7UpToOneArtifactOrEnchantment is "up to one target artifact or
// enchantment", the first clause of every specialized Jaheira.
func Gap7UpToOneArtifactOrEnchantment() *game.TargetSpec {
	return TargetPermanent("up to one target artifact or enchantment", Or(Artifact(), Enchantment())).WithCount(0, 1)
}

// Gap7SpecializedJaheira builds one specialized Jaheira's trigger: "When
// this creature specializes, destroy up to one target artifact or
// enchantment. <rest>". `targets` is the target statement (clause 0 first),
// `rest` runs after the destruction.
func Gap7SpecializedJaheira(label string, targets *game.TargetSpec, rest func(ctx *Context) error) game.TriggeredAbility {
	return Targeting(WhenThisSpecializes(label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if err := KineticOozeDestroy(ctx); err != nil {
			return err
		}
		return rest(ctx)
	}), targets)
}

// Gap7BoonCreatureSpellPerpetualPTAndKeyword is a boon's one trigger,
// "When you cast a creature spell, it perpetually gets +P/+T and gains
// <keyword>" (Jaheira, Stirring Harper): BoonCreatureSpellPerpetualPT with
// the keyword given to the same spell's card, perpetually, under the same
// condition (the card is still that spell, CR 400.7).
func Gap7BoonCreatureSpellPerpetualPTAndKeyword(label string, power, toughness int, keyword string) game.TriggeredAbility {
	t := BoonCreatureSpellPerpetualPT(label, power, toughness, false)
	pump := t.Effect
	t.Effect = func(g *game.Game, item *game.StackItem) error {
		if err := pump(g, item); err != nil {
			return err
		}
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || obj.ID == uuid.Nil || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		return g.GainKeywordPerpetuallyForEffect(obj.ID, keyword)
	}
	return t
}

// Gap7KarlachCantBlockGrant is the bundle a Karlach that came back from the
// graveyard perpetually gains, "This creature can't block." The parent card
// registers it in Spec.Grants.
const Gap7KarlachCantBlockGrant = "karlach/cant-block"

// Gap7KarlachCantBlockBundle is that bundle.
func Gap7KarlachCantBlockBundle() AbilityGrant {
	return AbilityGrant{
		Key:    Gap7KarlachCantBlockGrant,
		Static: []game.StaticAbility{RestrictSelf(game.CantBlock)},
		Text:   "This creature can't block.",
	}
}

// Gap7KarlachReturn is every specialized Karlach's first trigger: "When this
// card specializes from your graveyard, return it from your graveyard to the
// battlefield. It perpetually gains 'This creature can't block.'" It watches
// the specialization from a graveyard (CR 113.6, the owner is "you", CR
// 108.4) and does nothing if the card has left the graveyard since.
func Gap7KarlachReturn(name string) game.TriggeredAbility {
	t := WhenThisSpecializes(name+" — return it from your graveyard to the battlefield; it perpetually gains \"This creature can't block.\"",
		func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			id := ctx.Source()
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
				return nil
			}
			if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
				return err
			}
			if !OnBattlefield(g, id) {
				return nil
			}
			return PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(Gap7KarlachCantBlockGrant))
		})
	applies := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return ev.OldZone == game.ZoneGraveyard && applies(ev, source, lki, g)
	}
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	return t
}

// Gap7KarlachFromAnyZone is "When this card specializes from any zone, ...":
// the trigger watches the specialization wherever the card was.
func Gap7KarlachFromAnyZone(t game.TriggeredAbility) game.TriggeredAbility {
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneHand, game.ZoneGraveyard, game.ZoneExile, game.ZoneLibrary, game.ZoneCommand}
	return t
}

// Gap7KarlachPunisherOffer is "You may sacrifice a creature. If you do, you
// draw two cards and each opponent loses 2 life." The controller is asked;
// one with no creature to sacrifice is not (CR 118.3), and a "no" does nothing.
func Gap7KarlachPunisherOffer(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	cost, action := gap7KarlachPunisherSacrifice.Prompt()
	if !g.PayActionCanPayForEffect(ctx.Controller(), action) {
		return nil
	}
	a := *action
	return UpkeepPayUnless{
		Chooser:  ctx.Controller(),
		Cost:     cost,
		Action:   &a,
		Question: "Karlach, Tiefling Punisher — sacrifice a creature to draw two cards and make each opponent lose 2 life?",
		Else:     gap7KarlachPunisherBranches,
	}.Apply(ctx)
}

var gap7KarlachPunisherSacrifice = SacrificePayment(1, "creature", "creatures", QueryType("creature"))

// gap7KarlachPunisherBranches is the "if you do". An on-disk key: never
// renamed, never reused.
var gap7KarlachPunisherBranches = PayUnlessBranches("pay-unless/s82-gap7-f139-karlach-punisher",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		if err := (DrawCards{Player: ctx.Controller(), N: 2}).Apply(ctx); err != nil {
			return err
		}
		return EachOpponentLosesLife{N: 2}.Apply(ctx)
	}, nil)

// Gap7KarlachSpellragerSeek is "Seek an instant or sorcery card with mana
// value 3 or less. Until end of turn, you may cast that card without paying
// its mana cost." The sought card goes to the hand and a hand cast
// permission over that one card, at a {0} price (CR 118.9), lasts until end
// of turn.
func Gap7KarlachSpellragerSeek(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	you := ctx.Controller()
	ids := SeekPick(ctx, you, func(c game.Card) bool {
		return (c.IsInstant() || c.IsSorcery()) && c.ManaValue() <= 3
	}, 1)
	if len(ids) == 0 {
		return nil
	}
	if err := g.TakeFromLibraryToHandKeyedForEffect(you, ids, game.KeyedTail{}); err != nil {
		return err
	}
	for _, id := range ids {
		g.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
			Player:     you,
			Zone:       game.ZoneHand,
			Cost:       "{0}",
			CastOnly:   true,
			Source:     ctx.Source(),
			SourceName: "Karlach, Tiefling Spellrager",
			Label:      "Karlach, Tiefling Spellrager — cast it without paying its mana cost",
		})
	}
	return nil
}

// Gap7SpecializeSourceGone is "the card that activated Specialize is no longer
// the object that did": on the battlefield, the ordinary test of an
// ability's source (AbilitySourceGoneForEffect); in another zone (Karlach's
// "you may also activate this ability if it is in your graveyard"), the card
// must still be the object the ability named, in some zone (CR 400.7), which
// a zone change would have changed.
func Gap7SpecializeSourceGone(g *game.Game, item *game.StackItem) bool {
	if item == nil || item.SourceCardID == uuid.Nil {
		return true
	}
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil {
		return true
	}
	if z.Kind == game.ZoneBattlefield {
		return g.AbilitySourceGoneForEffect(item)
	}
	if ref := item.SourceObject; ref.ID == item.SourceCardID {
		return g.ObjectEpochForEffect(item.SourceCardID) != ref.Epoch
	}
	return false
}
