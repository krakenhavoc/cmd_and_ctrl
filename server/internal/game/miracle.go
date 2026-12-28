package game

import (
	"github.com/google/uuid"
)

// miracle.go — miracle (CR 702.94), #1665.
//
//	CR 702.94a  "Miracle is a static ability linked to a triggered
//	             ability. 'Miracle [cost]' means 'You may reveal this
//	             card from your hand as you draw it if it's the first
//	             card you've drawn this turn. When you reveal this card
//	             this way, you may cast it by paying [cost] rather than
//	             its mana cost.'"
//	CR 702.94b  "If a player chooses to reveal a card using its miracle
//	             ability, they play with that card revealed until that
//	             card leaves their hand, that ability resolves, or that
//	             ability otherwise leaves the stack."
//
// Three pieces, and none of them is a new model. It is madness's
// shape (madness.go, ADR 0066's #657 amendment) moved one zone over:
//
//   - THE PRICE is a printed AlternativeCost under the key "miracle"
//     (effects.Miracle), so CR 118.9's machinery — the X rule, the
//     commander tax, cost modifiers, StackItem.AltCost — prices the
//     cast with nothing miracle-specific. What makes it miracle's is
//     one flag, AlternativeCost.RequiresGrant: the offer is claimable
//     only while a live CastPermission for this card OBJECT carries
//     the same key. A Terminus sitting in a hand is not castable for
//     {W}; a Terminus the miracle trigger has just resolved for is.
//
//   - THE TRIGGER watches EventDrawCard from the HAND (#925's zone
//     dimension, which gains ZoneHand here) and applies only to the
//     first card its owner drew this turn — Game.DrawnThisTurn, which
//     actuallyDrawCardLocked appends to before it emits the event, so
//     "the first card" is a fact the harvest reads rather than a count
//     it has to trust. The "you MAY reveal" is the trigger's
//     OptionalPrompt: "Reveal Terminus for its miracle cost {W}?" A
//     "yes" reveals the card to the table (RevealForEffect, CR 701.20)
//     and puts the trigger on the stack; a "no" leaves an ordinary
//     card in an ordinary hand.
//
//   - THE CAST is the trigger's resolution, and it is madness's
//     grant: a per-instance CastPermission{Zone: ZoneHand, AltCostKey:
//     "miracle", Timing: TimingFlash, CastOnly: true} over the one
//     object the trigger was about. The printed offer supplies the
//     price; the permission supplies the right to claim it and CR
//     608.2g's "ignoring timing" — which is what lets a Terminus drawn
//     in an opponent's upkeep be cast there.
//
// # CR 702.94b: the card must still be the card that was revealed
//
// The trigger's item carries the revealed OBJECT (Params.Object, id
// and CR 400.7 epoch). A card that has left the hand since — cast in
// response through some other permission, discarded to a Duress,
// Brainstormed back onto the library — is not that object any more,
// and the resolution grants nothing. A card that left and came BACK is
// a new object with a new epoch, and is refused for the same reason.
//
// # The window, and the one place it is wider than paper
//
// SANDBOX SIMPLIFICATION, madness's and cascade's, for their reason:
// the cast happens with an ordinary cast_spell action AFTER the
// trigger resolves rather than inline in its resolution, because an
// inline cast would have to run the whole announce — targets, modes,
// X, the cost picker — under a paused resolution frame.
//
// Madness bounds its window with an end-step cleanup because its card
// is in exile and would otherwise be stranded. A miracle card is in a
// hand, where an unbounded "cast it for {W} at instant speed" would be
// strictly STRONGER than printed, so its window is shut tighter:
//
//   - by CR 400.7 — the card leaving the hand (the cast itself
//     included) ends the grant, through the epoch it names;
//   - by the holder PASSING PRIORITY (closeMiracleWindowLocked, from
//     PassPriority): in paper the choice is made inside the
//     resolution, and passing is how a player says "no";
//   - by the sandbox's own skip-ahead, AdvanceStep (#1686): it is
//     documented as "pass priority until this step ends," so it
//     closes every seat's window with the same call, rather than
//     leaving a grant open past the passes it stands in for;
//   - by the end of the turn at the latest — the permission's
//     zero Duration, stamped at the grant.
//
// What is left of the widening is CR 117.3b's window: after the
// trigger resolves, the ACTIVE player receives priority first. When the
// miracle's owner is the active player — every draw-step miracle — they
// act first and nothing is wider. When a card was drawn on another
// player's turn, that player may act before the owner casts, and the
// owner may then cast the miracle in response. Madness declares the
// same gap for the same reason.
//
// # The printed cost stays exactly where it was
//
// The permission is scoped to its CLAIM (CastPermission.ForClaim): a
// cast out of a hand that pays the printed cost ignores it entirely,
// so a live miracle grant does not turn a {4}{W}{W} Terminus into an
// instant. The enumerator narrows per offer the same way, so a bot is
// offered the miracle cast at instant speed and the printed one only
// where a sorcery could be cast.

// AltCostKeyMiracle is the alternative-cost key a miracle cast is
// claimed under — the printed offer's (effects.Miracle) and the
// permission's, which must agree for RequiresGrant to open the offer.
const AltCostKeyMiracle = "miracle"

// AltCostKeyGrantedMiracle is the alternative-cost key of a GRANTED
// miracle: "Nonland cards in your hand have miracle {0}" (Molecule Man).
// It is its own key, not AltCostKeyMiracle, so a card that prints miracle
// and is also granted one has two miracle abilities, each with its own
// price, reveal and grant (CR 113.2c); the printed offer is never shadowed
// by the per-key dedupe of the offer list. An on-disk identity: it lands
// on StackItem.AltCost and on a CastPermission, so it is never renamed or
// reused.
const AltCostKeyGrantedMiracle = "granted-miracle"

// MiracleTriggerLabel is the stack label and the OncePerBatch key. The
// reveal's log line names the card; the stack overlay shows the source.
const MiracleTriggerLabel = "Miracle — cast it for its miracle cost"

// MiracleTrigger builds CR 702.94a's linked pair for one card: the
// "you may reveal it as you draw it" (the OptionalPrompt) and the
// "when you reveal it this way, you may cast it" (the item). The
// catalog grows it from the card's Miracle alternative cost
// (effects.buildDef), so a card file declares the keyword once.
//
// `name` is only the prompt's copy — "Reveal Terminus for its miracle
// cost {W}?" — and `cost` is only the copy and the log: the price
// itself is the printed offer's.
//
// The trigger is harvested from the HAND, where the card is when the
// draw event fires, with the owner as "you" (CR 108.4; the zone
// harvest hands AppliesTo a source whose Controller is its Owner).
func MiracleTrigger(name, cost string) TriggeredAbility {
	return TriggeredAbility{
		Zones:   []ZoneKind{ZoneHand},
		Watches: []EventKind{EventDrawCard},
		Key:     MiracleTriggerLabel,
		Keyword: AltCostKeyMiracle,
		OptionalPrompt: &TriggerOptionalPrompt{
			Question: "Reveal " + name + " for its miracle cost " + cost + "?",
			// CR 702.94a: the reveal is made as the card is drawn, and
			// it is what makes the trigger, so it is asked before the
			// stack rather than at resolution (CR 603.5, #2494).
			BeforeStack: true,
		},
		AppliesTo: func(ev Event, source *Card, _ Characteristic, g *Game) bool {
			return source != nil && ev.CardID == source.InstanceID &&
				ev.Actor == source.Owner &&
				g.firstCardDrawnThisTurnLocked(ev.Actor) == ev.CardID
		},
		Build: func(_ Event, source *Card, _ Characteristic, g *Game) *StackItem {
			if source == nil {
				return nil
			}
			ref := ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
			// The reveal is the "yes" (CR 702.94a), made of the card as it
			// sits NOW. One that left the hand while the prompt was open
			// is not there to reveal; its trigger still goes on the stack
			// and grants nothing when it resolves (CR 702.94b), exactly as
			// a revealed card Brainstormed away in response would.
			if g.miracleCardInHandLocked(source.Owner, ref) != nil {
				g.RevealForEffect(RevealSpec{
					Player: source.Owner,
					Source: source.InstanceID,
					Reason: "Miracle — " + source.Name,
					Cards:  []uuid.UUID{source.InstanceID},
				})
			}
			return NewKeyedTriggeredItem(source, MiracleTriggerLabel, miracleOfferBody,
				EffectParams{Cost: cost, Object: ref})
		},
	}
}

// GrantedMiracleTriggerLabel is the stack label of a granted miracle's
// reveal-and-cast trigger. Distinct from MiracleTriggerLabel so a card
// with a printed miracle and a granted one raises two triggers.
const GrantedMiracleTriggerLabel = "Miracle (granted) — cast it for its miracle cost"

// GrantedMiracleTrigger is CR 702.94a's linked trigger for a miracle a
// battlefield permanent GRANTS to the cards in its controller's hand
// (Molecule Man, "Nonland cards in your hand have miracle {0}"). The card
// has no catalog row of its own for it, so the trigger is a row of the
// GRANTING permanent: it watches the same draw the printed one does, and
// fires for the first card its controller drew this turn when that card
// is still in their hand and the permanent's GrantedAlternativeCost under
// AltCostKeyGrantedMiracle reaches it (a land is not offered one).
//
// The item it builds is the printed one's: the revealed OBJECT in
// Params.Object and a body that grants the cast permission, its source the
// drawn card so the prompt, the log and the stack read as that card's
// miracle. `cost` is the granted price ("{0}", Lorehold, the Historian's
// "{2}"), and it rides the item (Params.Cost) onto the permission, so once
// the ability has triggered the cast no longer needs the permanent that
// granted it (CR 113.7a, ADR 0066 amendment of 2026-11-03, #4685).
//
// The trigger is the GRANTING permanent's own: it fires only when that
// permanent's static reaches the card, so Lorehold's "instant and sorcery"
// never reveals a creature card that Molecule Man's "nonland" reaches
// beside it. Two permanents that grant the same miracle at the same price
// (two Loreholds) make one reveal, not two: the instances are identical,
// and only the first such permanent in battlefield order fires. Two at
// different prices (Molecule Man and Lorehold) each fire, each with its
// own price.
func GrantedMiracleTrigger(cost string) TriggeredAbility {
	return TriggeredAbility{
		Watches: []EventKind{EventDrawCard},
		Key:     GrantedMiracleTriggerLabel,
		OptionalPrompt: &TriggerOptionalPrompt{
			Question:    "Reveal the card you drew for its miracle cost " + cost + "?",
			BeforeStack: true,
		},
		AppliesTo: func(ev Event, source *Card, _ Characteristic, g *Game) bool {
			return g.grantedMiracleCardLocked(source, ev, cost) != nil
		},
		Build: func(ev Event, source *Card, _ Characteristic, g *Game) *StackItem {
			if source == nil {
				return nil
			}
			// Like the printed trigger's, the item is always made: a card
			// that left the hand (or a Molecule Man that did) while the
			// prompt was open is not there to reveal, and the resolution
			// grants nothing (CR 702.94b). Its object is then one no card
			// in a hand is, epoch -1.
			card := *source
			ref := ObjectRef{ID: ev.CardID, Epoch: -1}
			price := cost
			if c := g.grantedMiracleCardLocked(source, ev, cost); c != nil {
				// A price read off the card (Aminatou, Veil Piercer) is fixed
				// here too, while the permanent that sets it is there to ask.
				price = g.grantedMiraclePriceLocked(source, ev.Actor, *c)
				ref = ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
				g.RevealForEffect(RevealSpec{
					Player: c.Owner,
					Source: c.InstanceID,
					Reason: "Miracle — " + c.Name,
					Cards:  []uuid.UUID{c.InstanceID},
				})
				card = *c
				card.Controller = card.Owner
			}
			return NewKeyedTriggeredItem(&card, GrantedMiracleTriggerLabel, miracleGrantedOfferBody,
				EffectParams{Cost: price, Object: ref})
		},
	}
}

// grantedMiracleCardLocked is the card a granted-miracle trigger of
// `source` is about for a draw event: the first card its controller drew
// this turn, still in their hand, that `source`'s own granted miracle at
// `cost` reaches, when `source` is the first permanent of theirs that
// grants that miracle at that price to it. Nil otherwise.
//
// Caller must hold g.mu.
func (g *Game) grantedMiracleCardLocked(source *Card, ev Event, cost string) *Card {
	if source == nil || ev.Kind != EventDrawCard || ev.Actor != source.Controller ||
		g.firstCardDrawnThisTurnLocked(ev.Actor) != ev.CardID {
		return nil
	}
	p := g.playerByIDLocked(ev.Actor)
	if p == nil || p.Hand == nil {
		return nil
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if c.InstanceID != ev.CardID {
			continue
		}
		if g.grantedAlternativeCostByKeyLocked(ev.Actor, *c, ZoneHand, AltCostKeyGrantedMiracle) == nil {
			return nil
		}
		if g.firstGrantedMiracleSourceLocked(ev.Actor, *c, cost) != source.InstanceID {
			return nil
		}
		return c
	}
	return nil
}

// grantedMiracleQuestionLocked is a granted miracle's reveal question for
// the card `ev` drew, under the grant of `source` (the permanent whose
// trigger this is): "Reveal <card> for its miracle cost <price>?". The
// price is the one the cast is offered at, so a grant priced at the
// card's own mana cost less a reduction (Aminatou, Veil Piercer) shows
// that card's price rather than nothing. "" when no grant of source's
// reaches the card. The words name a card in a hidden hand, so the
// prompt is private (queueTriggerPromptLocked). Caller must hold g.mu.
func (g *Game) grantedMiracleQuestionLocked(source *Card, ev Event) string {
	if source == nil || CatalogGrantedAlternativeCosts == nil {
		return ""
	}
	p := g.playerByIDLocked(ev.Actor)
	if p == nil || p.Hand == nil {
		return ""
	}
	var card *Card
	for i := range p.Hand.Cards {
		if p.Hand.Cards[i].InstanceID == ev.CardID {
			card = &p.Hand.Cards[i]
		}
	}
	if card == nil {
		return ""
	}
	cost := g.grantedMiraclePriceLocked(source, ev.Actor, *card)
	if cost == "" {
		return ""
	}
	return "Reveal " + card.Name + " for its miracle cost " + cost + "?"
}

// GrantedMiraclePriceForEffect is grantedMiraclePriceLocked for a bot
// seat's own decklist (aiseat.OwnDeckOf, #9590): what the miracle a card
// of the deck grants would cost another card of it in its owner's hand.
// Caller must hold g.mu (a read snapshot is enough).
func (g *Game) GrantedMiraclePriceForEffect(source *Card, playerID uuid.UUID, card Card) string {
	return g.grantedMiraclePriceLocked(source, playerID, card)
}

// CardGrantsMiracle reports whether c's catalog row grants miracle to the
// cards in its controller's hand (Aminatou, Veil Piercer), #9590.
func CardGrantsMiracle(c *Card) bool {
	if CatalogGrantedAlternativeCosts == nil || c == nil {
		return false
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		key = CatalogKey(*c)
	}
	for _, gr := range CatalogGrantedAlternativeCosts(key) {
		if gr.Offer.Key == AltCostKeyGrantedMiracle {
			return true
		}
	}
	return false
}

// grantedMiraclePriceLocked is what `source`'s granted miracle costs for
// `card` in `playerID`'s hand: the price it names, or the card's own mana
// cost less the grant's reduction. "" when no grant of source's reaches the
// card. Caller must hold g.mu.
func (g *Game) grantedMiraclePriceLocked(source *Card, playerID uuid.UUID, card Card) string {
	key := catalogAbilityKeyOf(source)
	if key == "" {
		key = CatalogKey(*source)
	}
	for _, gr := range CatalogGrantedAlternativeCosts(key) {
		if gr.Offer.Key != AltCostKeyGrantedMiracle {
			continue
		}
		gr.Spells = gr.Spells.ThroughTextOf(source)
		if !gr.reaches(ZoneHand) || !gr.covers(g, playerID, card) {
			continue
		}
		cost := gr.Offer.ManaCost
		if gr.PricedAtManaCost {
			cost = card.ManaCost
			if pc, err := ParseCost(card.ManaCost); err == nil && gr.ManaCostReducedBy > 0 {
				cost = reduceGeneric(pc, gr.ManaCostReducedBy).String()
			}
		}
		if cost == "" {
			cost = "{0}"
		}
		return cost
	}
	return ""
}

// firstGrantedMiracleSourceLocked is the first permanent `playerID`
// controls, in battlefield order (then the face-up planes they control),
// whose static grants the cards in their
// hand miracle at `cost` and reaches `card` (its filter, its gate), or
// uuid.Nil. It is what keeps a granted-miracle trigger its own
// permanent's: one permanent's static never fires another's reveal, and a
// second permanent granting the identical miracle adds no second reveal.
//
// Caller must hold g.mu.
func (g *Game) firstGrantedMiracleSourceLocked(playerID uuid.UUID, card Card, cost string) uuid.UUID {
	if CatalogGrantedAlternativeCosts == nil || card.IsLand() {
		return uuid.Nil
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			src := &g.Battlefield.Cards[i]
			if src.Controller == playerID && g.grantsMiracleLocked(src, catalogAbilityKeyOf(src), playerID, card, cost) {
				return src.InstanceID
			}
		}
	}
	// Then the face-up planar cards' (CR 901.7: a face-up plane's static
	// functions from the command zone, and its controller is the planar
	// controller, CR 901.6): Terminus, End of the Line's "Each card in your
	// hand has miracle" (S82 seam S8-09). grantedAlternativeCostsLocked
	// already reads a plane's offer; this is the reveal trigger's half.
	if g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			src := &g.PlanarFaceUp.Cards[i]
			if src.Controller == playerID && g.grantsMiracleLocked(src, CatalogKey(*src), playerID, card, cost) {
				return src.InstanceID
			}
		}
	}
	return uuid.Nil
}

// grantsMiracleLocked reports whether `src`, whose catalog ability key is
// `key`, has a static granting the cards in `playerID`'s hand miracle at
// `cost` that reaches `card` (its filter, its gate). Caller must hold g.mu.
func (g *Game) grantsMiracleLocked(src *Card, key string, playerID uuid.UUID, card Card, cost string) bool {
	if key == "" {
		return false
	}
	for _, gr := range CatalogGrantedAlternativeCosts(key) {
		if gr.Offer.Key != AltCostKeyGrantedMiracle || gr.Offer.ManaCost != cost {
			continue
		}
		gr.Spells = gr.Spells.ThroughTextOf(src)
		if gr.reaches(ZoneHand) && gr.covers(g, playerID, card) && gr.gatedOn(g, playerID, src) {
			return true
		}
	}
	return false
}

// miracleGrantedOfferBody is "miracle/granted-offer": a granted miracle
// trigger's resolution, the printed one's with the granted key. The price
// the trigger was made with (Params.Cost) goes on the permission, so the
// cast is priced by the trigger and not by the permanent that granted the
// keyword, which may have left by now (CR 113.7a, #4685).
var miracleGrantedOfferBody = DelayedBody("miracle/granted-offer", func(g *Game, item *StackItem, p EffectParams) error {
	g.grantMiracleCastKeyedLocked(item.Controller, p.Object, AltCostKeyGrantedMiracle, p.Cost)
	return nil
})

// miracleOfferBody is "miracle/offer": the trigger's resolution, read
// entirely off the item (ADR 0041 P9) — the revealed object and, for
// the log, the miracle cost.
var miracleOfferBody = DelayedBody("miracle/offer", func(g *Game, item *StackItem, p EffectParams) error {
	g.grantMiracleCastLocked(item.Controller, p.Object)
	return nil
})

// firstCardDrawnThisTurnLocked is the first card `playerID` drew this
// turn, or uuid.Nil. DrawnThisTurn records every draw in order and is
// never pruned when a card leaves the hand — "the first card you drew"
// is a fact about the draw, not about where the card is now.
//
// Caller must hold g.mu.
func (g *Game) firstCardDrawnThisTurnLocked(playerID uuid.UUID) uuid.UUID {
	drawn := g.DrawnThisTurn[playerID]
	if len(drawn) == 0 {
		return uuid.Nil
	}
	return drawn[0]
}

// miracleCardInHandLocked finds the revealed OBJECT in its owner's
// hand: the instance, wearing the epoch it had when it was drawn.
// Nil when it has left (CR 702.94b) or left and come back (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) miracleCardInHandLocked(owner uuid.UUID, ref ObjectRef) *Card {
	p := g.playerByIDLocked(owner)
	if p == nil || p.Hand == nil {
		return nil
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if c.InstanceID == ref.ID {
			if c.ObjectEpoch != ref.Epoch {
				return nil
			}
			return c
		}
	}
	return nil
}

// grantMiracleCastLocked is CR 702.94a's "you may cast it by paying
// [cost] rather than its mana cost", as a permission over the one
// object the trigger revealed. See the file header for the window and
// ForClaim for why the permission leaves the printed cost alone.
//
// No Cost on the permission: the price is the printed offer's, and a
// permission Cost would reprice every cast of the card that read the
// permission — the printed one included (CastCostFor).
//
// Caller must hold g.mu (write).
func (g *Game) grantMiracleCastLocked(owner uuid.UUID, ref ObjectRef) {
	g.grantMiracleCastKeyedLocked(owner, ref, AltCostKeyMiracle, "")
}

// grantMiracleCastKeyedLocked is grantMiracleCastLocked for the offer
// under `key`: the printed miracle's, or a granted one's. `cost` is empty
// for the printed miracle, whose price is the card's own offer; a granted
// miracle's permission carries its price (CastPermission.Cost), and
// AlternativeCostFor synthesises the offer from it. ForClaim keeps that
// price to the miracle claim alone.
//
// Caller must hold g.mu (write).
func (g *Game) grantMiracleCastKeyedLocked(owner uuid.UUID, ref ObjectRef, key, cost string) {
	c := g.miracleCardInHandLocked(owner, ref)
	if c == nil {
		return
	}
	g.GrantCastPermissionForEffect(CastPermission{
		Player:     owner,
		Zone:       ZoneHand,
		Cards:      []PermissionCardRef{{ID: c.InstanceID, Epoch: c.ObjectEpoch}},
		AltCostKey: key,
		Cost:       cost,
		Timing:     TimingFlash,
		CastOnly:   true,
		Source:     c.InstanceID,
		SourceName: c.Name,
		Label:      MiracleTriggerLabel,
	})
}

// closeMiracleWindowLocked drops every miracle permission `playerID`
// holds: they are passing priority, which is the decline (see the file
// header). Called from PassPriority BEFORE the pass runs, because the
// pass that closes one window can be the pass that resolves the next
// miracle trigger and opens another — dropped afterwards, that grant
// would be gone before its owner ever held priority with it.
//
// A no-op for every player with no hand permission, which is every
// player at every pass that does not immediately follow a miracle.
//
// Caller must hold g.mu (write).
func (g *Game) closeMiracleWindowLocked(playerID uuid.UUID) {
	p := g.playerByIDLocked(playerID)
	if p == nil || len(p.CastPermissions) == 0 {
		return
	}
	kept := p.CastPermissions[:0:0]
	for _, perm := range p.CastPermissions {
		if perm.Zone == ZoneHand && isMiracleKey(perm.AltCostKey) {
			continue
		}
		kept = append(kept, perm)
	}
	if len(kept) == len(p.CastPermissions) {
		return
	}
	if len(kept) == 0 {
		kept = nil
	}
	p.CastPermissions = kept
}

// isMiracleKey reports whether `key` names a miracle offer, printed or
// granted.
func isMiracleKey(key string) bool {
	return key == AltCostKeyMiracle || key == AltCostKeyGrantedMiracle
}
