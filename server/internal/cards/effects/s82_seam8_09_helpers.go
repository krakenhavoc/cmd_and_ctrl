package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_09_helpers.go — S82 seam S8-09 (#6479): keyword and permission
// grants to cards in a hand or a graveyard, with a cost derived from each
// card. Append-only.
//
// Most of the seam was already on develop under other names: a static's
// ability grant to the cards of a zone (StaticAbility.GrantZone, ADR 0093
// amendment 2026-10-13) read from a face-up plane (CR 901.7), a granted
// row priced at the card's own mana cost (ItsManaCost), and the granted
// miracle offer (granted_miracle.go). What S8-09 adds is the "minus {N}"
// on a granted row's derived cost (ItsManaCostMinus) and a face-up plane
// as the source of a granted miracle's reveal trigger.

// AnyCardYouOwn is a zone grant's AppliesTo for "cards in your hand" or
// "cards in your graveyard" with no further filter: the cards the source's
// controller owns in the zone the grant names.
var AnyCardYouOwn = CardsYouOwn(func(*game.Card) bool { return true })

// AnyCardInAnyZonePile is a zone grant's AppliesTo for "cards in each
// player's hand" (Bicycle Rack): every card in the zone the grant names,
// whoever owns it. A card in a hand is its owner's to activate (CR 602.2),
// so each player cycles their own cards.
func AnyCardInAnyZonePile(*game.Card, *game.Game, *game.Card) bool { return true }

// fossilizeText is fossilize's reminder text after the cost.
const fossilizeText = "Return this card from your graveyard to the battlefield with a finality counter on it. " +
	"It's an artifact and not a creature."

// Fossilize is "Fossilize <cost> (Return this card from your graveyard to
// the battlefield with a finality counter on it. It's an artifact and not a
// creature.)" (Sue, Everlasting Dinosaur). The keyword is defined by its
// reminder text alone (it is not in the Comprehensive Rules): an activated
// ability that functions while the card is in a graveyard, with no timing
// restriction, so it may be activated whenever its owner has priority.
func Fossilize(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label: "Fossilize " + cost + " (" + cost + ": " + fossilizeText + ")",
		Cost:  ManaCost(cost),
		Zones: []game.ZoneKind{game.ZoneGraveyard},
		// It returns a noncreature artifact: no answer to a spell or an
		// attack (ADR 0142).
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Effect:  fossilizeReturn,
	}
}

// FossilizeCostingItsManaCostMinus is the fossilize row a static grants to
// a card in a graveyard when "its fossilize cost is equal to its mana cost
// minus {n}" (Sue): the card's own mana cost less n generic mana, read off
// the card that has the row.
func FossilizeCostingItsManaCostMinus(n int) ActivatedAbility {
	ab := Fossilize("")
	ab.Label = "Fossilize — its mana cost minus {" + itoa(n) + "}: " + fossilizeText
	ab.Cost = ItsManaCostMinus(n)
	return ab
}

// fossilizeReturn is fossilize's body. The card is the ability's source
// ("this card"); if it has left the graveyard by resolution the ability does
// nothing (CR 608.2a). It returns under the activator's control (its owner,
// CR 602.2) with a finality counter, and the keyed tail makes the permanent
// that entered an artifact and not a creature for as long as it stays on the
// battlefield (CR 611.2a: no duration is stated; CR 400.7).
func fossilizeReturn(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	ctx := NewContext(g, item)
	return g.ReturnFromGraveyardWithCountersKeyedForEffect(id, item.Controller, false,
		map[string]int{game.CounterFinality: 1}, ctx.ItemTail(fossilizeArtifactNotCreature))
}

// fossilizeArtifactNotCreature is "It's an artifact and not a creature" as
// a keyed tail: a layer-4 type change pinned to the permanent that entered.
// The creature's subtypes go with the creature type (CR 205.1a, applied by
// RemoveTypesMod). An on-disk key.
var fossilizeArtifactNotCreature = CardTail("fossilize/artifact-not-creature", func(ctx *Context, o game.TailOutcome) error {
	var id uuid.UUID
	if len(o.IDs) > 0 {
		id = o.IDs[0]
	}
	if id == uuid.Nil {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	return (ScopedEffectFor{Target: id,
		Mods:     []game.Mod{game.AddTypesMod("Artifact"), game.RemoveTypesMod("Creature")},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
		Label:    "Fossilize — it's an artifact and not a creature"}).Apply(ctx)
})

// MiracleForEachCardInYourHandReducedBy is Terminus, End of the Line's
// static: "Each card in your hand has miracle. Its miracle cost is equal to
// its mana cost minus {N}." Aminatou, Veil Piercer's granted miracle with no
// card filter: every nonland card (a land is never cast, CR 305.1) priced at
// its own mana cost less N generic mana.
func MiracleForEachCardInYourHandReducedBy(n int) game.GrantedAlternativeCost {
	g := grantedMiracleInYourHand("", game.PermissionFilter{}, "Each card in your hand")
	g.PricedAtManaCost = true
	g.ManaCostReducedBy = n
	return g
}

// PerpetuallyPumpHandAndGraveyardCreatures is "creature cards in your hand
// and graveyard perpetually get +p/+t" (Valgavoth, the Lifeline), over the
// cards in those zones as the ability resolves.
func PerpetuallyPumpHandAndGraveyardCreatures(ctx *Context, power, toughness int) error {
	if err := PerpetuallyPumpHandCreatures(ctx, power, toughness); err != nil {
		return err
	}
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(power, toughness)); err != nil {
			return err
		}
	}
	return nil
}

// PutEachPlayersCreaturesOnTheBottomInRandomOrder is "each player puts all
// creatures they control on the bottom of their deck in a random order"
// (Terminus, End of the Line): in turn order from the active player
// (CR 101.4), each player's creatures go to the bottom of their owners'
// libraries in an order the engine randomizes for that player.
func PutEachPlayersCreaturesOnTheBottomInRandomOrder(g *game.Game, _ *game.StackItem) error {
	n := len(g.Seats)
	for i := 0; i < n; i++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, i)]
		if p == nil || p.Eliminated {
			continue
		}
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == p.ID && c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
		if err := g.PutOnBottomInRandomOrderForEffect(p.ID, game.ZoneBattlefield, ids); err != nil {
			return err
		}
	}
	return nil
}

// ThisGetsPlusOneForEachCardYouDiscardedThisTurn is "This creature gets
// +1/+1 for each card you've discarded this turn" (the ability Bicycle
// Rack's chaos ability grants): a layer 7c modification (CR 613.4c) by the
// number of cards the creature's controller has discarded this turn, cycling
// discards included. A discard is a hand move, so DependsOnHandSize keeps
// the layer pass current between recomputes.
func ThisGetsPlusOneForEachCardYouDiscardedThisTurn() game.StaticAbility {
	return game.StaticAbility{
		Label:             "This creature gets +1/+1 for each card you've discarded this turn.",
		Layer:             game.Layer7PT,
		SubLayer:          game.SubLayer7C_Modify,
		AppliesTo:         SelfOnly,
		DependsOnHandSize: true,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
			if g == nil {
				return
			}
			// The layer-2 controller, settled before layer 7 (CR 613.1b).
			n := g.TurnTallyFor(c.Controller).CardsDiscarded
			c.Power += n
			c.Toughness += n
		},
	}
}

// GrantedAltCostSpectacle is a granted spectacle's offer key
// (game.GrantedAltCostSpectacle). An on-disk identity.
const GrantedAltCostSpectacle = game.GrantedAltCostSpectacle

// AVehicleOrSpacecraftYouControlHitAnOpponentThisTurn is "a Spacecraft or
// Vehicle you control dealt combat damage to an opponent this turn" (Falko,
// Showoff Pilot): the turn's combat-damage tally by the dealer's subtype as
// it dealt the damage (recorded at the damage, so a Vehicle that has since
// left still counts), narrowed to opponents of `you`.
func AVehicleOrSpacecraftYouControlHitAnOpponentThisTurn(g *game.Game, you uuid.UUID) bool {
	for _, sub := range []string{"Vehicle", "Spacecraft"} {
		for victim := range g.PlayersDealtCombatDamageThisTurnBySubtype(you, sub) {
			if g.IsOpponent(you, victim) {
				return true
			}
		}
	}
	return false
}

// SpectacleForCardsInYourHandWhile is a granted spectacle (CR 702.137a) for
// the cards in its controller's hand, priced at each card's mana cost minus
// {n} generic (never below {0}, coloured symbols kept), switched on while
// `while` holds for the caster. `text` is the printed subject for the
// ability row, any "as long as" clause included. The offer also asks
// spectacle's own condition, an opponent lost life this turn.
func SpectacleForCardsInYourHandWhile(n int, text string, while func(g *game.Game, you uuid.UUID) bool) game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:   GrantedAltCostSpectacle,
			Label: "Spectacle",
			Condition: func(g *game.Game, controller uuid.UUID) bool {
				return while(g, controller) && OpponentLifeLostThisTurn(g, controller) > 0
			},
		},
		Zones:             []game.ZoneKind{game.ZoneHand},
		SpellsText:        text,
		PricedAtManaCost:  true,
		ManaCostReducedBy: n,
	}
}

// PaidSpectacle reports whether `key` — a StackItem's or a permanent's
// AltCost — is a spectacle cost: the card's own or one Falko gave it. "If
// its spectacle cost was paid" (Rafter Demon) is true for either, as
// PaidEmerge is for emerge.
func PaidSpectacle(key string) bool {
	return key == "spectacle" || key == GrantedAltCostSpectacle
}

// CastForItsSpectacleCost is "whenever you cast a spell for its spectacle
// cost": the cast spell's stack item (its ID is the card's, CR 601.2a)
// claimed the printed spectacle or a granted one.
func CastForItsSpectacleCost(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if source == nil || ev.Actor != source.Controller {
		return false
	}
	it := g.StackItemForEffect(ev.CardID)
	return it != nil && PaidSpectacle(it.AltCost)
}

// WhenYouPlaneswalkToThisAndAtEachUpkeep is "When you planeswalk here and at
// the beginning of each upkeep, <effect>" (Overstuffed Bicycle Rack): ONE
// triggered ability with two trigger conditions, like
// WhenYouPlaneswalkToThisAndAtYourUpkeep, but its upkeep half is every
// player's upkeep, not only the planar controller's (they differ only while
// the planar controller is not the active player, CR 901.6).
func WhenYouPlaneswalkToThisAndAtEachUpkeep(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventBeginUpkeep}, youPlaneswalkedToThisOrAnUpkeep, label, effect)
}

func youPlaneswalkedToThisOrAnUpkeep(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	switch ev.Kind {
	case game.EventPlaneswalkTo:
		return ev.CardID == source.InstanceID && ev.Actor == source.Controller
	case game.EventBeginUpkeep:
		return true
	}
	return false
}

// CreaturesYouControlGetPlusXForEachCardYouDrewThisTurn is "creatures you
// control get +X/+X until end of turn, where X is the number of cards you've
// drawn this turn" (Overstuffed Bicycle Rack's chaos ability): X is counted
// once, as the ability resolves (CR 608.2h), and the creatures are those you
// control then (CR 611.2c).
func CreaturesYouControlGetPlusXForEachCardYouDrewThisTurn(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		n := g.TurnTallyFor(item.Controller).CardsDrawn
		if n == 0 {
			return nil
		}
		return BoostUntilEOT{Match: And(Creature(), YouControl()), Power: n, Toughness: n, Label: label}.Apply(NewContext(g, item))
	}
}

// GainsWarpUntilEndOfTurn is "That card gains warp {cost} until end of
// turn" over one card in its owner's hand (Gravitic Herald, S82 seam
// S8-09): a stored hand permission over that one instance claimed under
// the granted-warp key (game.GrantedAltCostWarp), so the cast for `cost`
// carries warp's exile clause (CR 702.185a) and the warped card may be
// cast from exile on a later turn. It ends at cleanup with the turn
// (CR 514.2) and with the card leaving the hand (CR 400.7). The card is
// cast at its own timing; the printed cost stays available beside it.
// `sourceName` names the grant. Reports whether the card was still in a
// hand.
func GainsWarpUntilEndOfTurn(ctx *Context, cardID uuid.UUID, cost, sourceName string) bool {
	return ctx.Game.GrantCastPermissionOverCardForEffect(cardID, game.CastPermission{
		Zone:       game.ZoneHand,
		AltCostKey: game.GrantedAltCostWarp,
		Cost:       cost,
		Duration:   ctx.Game.UntilEndOfTurnDuration(),
		CastOnly:   true,
		Source:     ctx.Source(),
		SourceName: sourceName,
		Label:      "Warp " + cost,
	})
}

// SeekThenItGainsWarpUntilEndOfTurn is "seek a <quality> card. That card
// gains warp {cost} until end of turn." (Gravitic Herald): the found card
// goes to its seeker's hand and gains the granted warp there. Finding
// nothing grants nothing.
func SeekThenItGainsWarpUntilEndOfTurn(match func(c game.Card) bool, cost, sourceName string) Instruction {
	return func(ctx *Context) error {
		ids := SeekPick(ctx, ctx.Controller(), match, 1)
		if len(ids) == 0 {
			return nil
		}
		if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{}); err != nil {
			return err
		}
		GainsWarpUntilEndOfTurn(ctx, ids[0], cost, sourceName)
		return nil
	}
}

// fiveFingerDiscountAnyColor is "You may spend mana as though it were mana
// of any color the next time you cast that card" as the bounce's keyed
// "then" (Five-Finger Discount): told the card when it reached a hand. The
// card goes to its owner's hand (CR 400.3), so the clause reaches it only
// when the spell's controller owns it; a card in another player's hand is
// one "you" never cast from there. The grant is a stored hand permission
// over that object that only widens payment (game.CastPermission
// HandSpendRule, CR 609.4b), and it ends as the card leaves the hand
// (CR 400.7), which is the next time it is cast. An on-disk key.
var fiveFingerDiscountAnyColor = CardTail("five-finger-discount/any-color", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	id := o.IDs[0]
	z := ctx.Game.FindCardZoneForEffect(id)
	if z == nil || z.Kind != game.ZoneHand || z.Owner != ctx.Controller() {
		return nil
	}
	ctx.Game.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
		Player:     ctx.Controller(),
		Zone:       game.ZoneHand,
		AnyColor:   true,
		Duration:   game.WhileInZoneDuration(),
		Source:     ctx.Source(),
		SourceName: "Five-Finger Discount",
		Label:      "Five-Finger Discount — spend mana as though it were mana of any color to cast it",
	})
	return nil
})

// BounceTargetToYourHandThenSpendAnyColorNextCast is Five-Finger Discount's
// whole resolution: "Put target nonland permanent into your hand. You may
// spend mana as though it were mana of any color the next time you cast
// that card." An illegal target leaves nothing to do (CR 608.2b).
func BounceTargetToYourHandThenSpendAnyColorNextCast(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return BounceToHand{Target: id, ThenTail: ctx.Tail(fiveFingerDiscountAnyColor)}.Apply(ctx)
}

// JacesBloomburrowBiteKey is the granted optional cost of Jace's
// Bloomburrow, "you may pay {3}. If you do, when that creature enters, it
// bites target creature an opponent controls": an on-disk identity
// (PaidCost.GrantedOptional, CastProvenance.GrantedOptional), never renamed
// or reused.
const JacesBloomburrowBiteKey = "jaces-bloomburrow/bite"

// JacesBloomburrowBiteBody is the entry trigger's resolution: the creature
// that entered (the item's source) deals damage equal to its power, read
// now, to the target (bite's reminder text). A creature that has left the
// battlefield still bites, as it last existed there (CR 113.7a, 608.2h).
// Nothing happens if the target is no longer legal (CR 608.2b). An on-disk
// key.
var JacesBloomburrowBiteBody = game.SimpleDelayedBody("jaces-bloomburrow/bite", func(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	victim, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, SourceObject: thisObject(ctx), Target: victim, Amount: SourcePowerNow(ctx)}.Apply(ctx)
})

// YourCreaturesWithPowerAtLeast is the block scope "creatures you control
// with power N or greater", "you" being the rule's source's controller,
// the power read as the block is declared.
func YourCreaturesWithPowerAtLeast(n int) BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && c.Controller == source.Controller && c.IsCreature() && c.PowerForComparison() >= n
	}
}
