package legal

import (
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// specialActionParams is the special_action wire payload this package
// emits. Strict + auto_tap for the same reason every cast is: the
// enumerator decides affordability here, so the engine never has to
// reject a move a bot was offered (#544).
type specialActionParams struct {
	CardID  string `json:"card_id,omitempty"`
	Kind    string `json:"kind"`
	Strict  bool   `json:"strict,omitempty"`
	AutoTap bool   `json:"auto_tap,omitempty"`
	// Cost picks between two offers of one kind on one card (#1391).
	Cost string `json:"cost,omitempty"`
	// Door is the door an unlock unlocks (ADR 0103).
	Door string `json:"door,omitempty"`
	// SacrificeID is the permanent an ignore_effect pays (CR 116.2d,
	// #1986). The enumerator names the first of the payment order, the
	// one a "choose for me" would give up.
	SacrificeID string `json:"sacrifice_id,omitempty"`
	// ExileIDs are the graveyard cards an ignore_effect whose price is
	// "exile N cards from your graveyard" exiles (S82, Lost in Thought):
	// the first N of the candidates the engine lists.
	ExileIDs []string `json:"exile_ids,omitempty"`
	// Route names which turn-face-up offer this is, sent only when the
	// card offers turn_face_up more than once (ADR 0189 decision 4).
	Route string `json:"route,omitempty"`
	// XValue is the X for an {X} in the cost (CR 107.3d, #5249): the
	// largest the seat can pay, and the move's Value says every X from
	// 0 up to it is payable too.
	XValue int `json:"x_value,omitempty"`
	// RevealID is the hand card a reveal morph cost shows (#6249,
	// CR 702.37e). The enumerator names the first that can pay it.
	RevealID string `json:"reveal_id,omitempty"`
	// AttachID is the creature a turn_face_up attaches the Aura to as it
	// turns face up (S82, Gift of Doom, CR 708.11).
	AttachID string `json:"attach_id,omitempty"`
	// DiscardID is the hand card a discard morph cost discards (S82,
	// Gathan Raiders, CR 702.37e): the first that can pay it.
	DiscardID string `json:"discard_id,omitempty"`
	// ReturnIDs are the permanents a return morph cost returns (S82,
	// Fathom Seer, CR 702.37e): the first that can pay it.
	ReturnIDs []string `json:"return_ids,omitempty"`
	// CopyID is the creature Vesuvan Shapeshifter becomes a copy of as it
	// turns face up (S82, CR 708.11): the one with the greatest power,
	// since a Shapeshifter that copies nothing is a 0/0.
	CopyID string `json:"copy_id,omitempty"`
}

// specialActionMoves enumerates the CR 116.2 special actions the seat
// may take on cards in its own hand — foretell (CR 702.143a) and
// suspend (CR 702.62a).
//
// IT DOES NOT COPY THE SPLIT-SECOND EARLY RETURN that opens
// castMoves and activatedMoves, and that is the whole reason ADR 0062
// Decision 4 wrote this method down before anything implemented it.
// CR 702.61b stops casts and activations of non-mana abilities; a
// special action is neither, so foretelling under a Trickbind is
// legal. Suspend is barred under split second — but by its own
// wording (CR 702.62c imports every restriction on beginning to cast
// the card), which the engine's per-kind timing table says and this
// loop asks rather than assumes.
//
// One question per (card, kind): the engine's own
// SpecialActionTimingOKLocked, so the enumerator and the engine
// cannot drift apart the way two copies of a timing rule always do.
func (e *enumerator) specialActionMoves() {
	g, p := e.g, e.p
	if p == nil {
		return
	}
	e.outsidePlayMove()
	e.ignoreEffectMoves()
	e.payToCancelMoves()
	e.ransomMoves()
	e.payToPreventMoves()
	e.planarDieMove()
	if p.Hand != nil {
		for i := range p.Hand.Cards {
			e.specialActionMovesForCard(p.Hand.Cards[i], game.ZoneHand)
		}
	}
	// #1391: the top of the seat's own library, the one card a granted
	// zone reaches (Fblthp, Lost on the Range's plot). Without a grant
	// SpecialActionsOfferedLocked answers nothing here, so this costs
	// one lookup per seat in every game without a Fblthp.
	if p.Library != nil && len(p.Library.Cards) > 0 {
		e.specialActionMovesForCard(p.Library.Cards[len(p.Library.Cards)-1], game.ZoneLibrary)
	}
	// ADR 0172 §7: the seat's companions, outside the game. The same
	// walk as the hand, asked about ZoneOutside, so the engine's own
	// timing table and pricing decide the move (#544). S9-05: every one
	// of them (The Keeper of Kaldra adds three).
	for _, c := range p.CompanionCards() {
		e.specialActionMovesForCard(c, game.ZoneOutside)
	}
	// S8-15: the seat's own command zone, where a card may declare its
	// own offer (Commander Suspend). The engine answers for the zone.
	if p.Command != nil {
		for i := range p.Command.Cards {
			e.specialActionMovesForCard(p.Command.Cards[i], game.ZoneCommand)
		}
	}
	// S8-25: a graveyard or exile card a cast permission opens may be
	// declared as another card (game/cast_as.go). Walked only while a
	// cast-as permission is in force for the seat.
	if g.HasCastAsPermissionLocked(e.seat) {
		if p.Graveyard != nil {
			for i := range p.Graveyard.Cards {
				e.specialActionMovesForCard(p.Graveyard.Cards[i], game.ZoneGraveyard)
			}
		}
		if g.Exile != nil {
			for i := range g.Exile.Cards {
				e.specialActionMovesForCard(g.Exile.Cards[i], game.ZoneExile)
			}
		}
	}
	// ADR 0227: the seat's face-down conspiracies, revealed with
	// reveal_agenda (CR 702.106c), asked about the command zone.
	for _, c := range g.ConspiraciesOf(e.seat) {
		if c.FaceDown {
			e.specialActionMovesForCard(c, game.ZoneCommand)
		}
	}
	// ADR 0082 decision 6: turn_face_up is the first kind whose card
	// is not in a hand. The seat's own FACE-DOWN permanents are the
	// only battlefield cards that offer anything —
	// SpecialActionsOfferedByCard derives the row from the face-down
	// kind and answers nothing for a face-up permanent — so the walk
	// filters on the one predicate rather than pricing every
	// permanent on the board.
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			card := g.Battlefield.Cards[i]
			// ADR 0103: and a face-up Room offers an unlock per
			// locked door (CR 709.5e).
			// #5781: a licid in its Aura form offers end_effect to the
			// player its effect names, whoever controls it (CR 116.2c).
			if card.ReturnedAura && card.AuraFormEndBy == e.seat {
				e.specialActionMovesForCard(card, game.ZoneBattlefield)
				continue
			}
			// S82 GAP12: a permanent whose static is a token treatment
			// offers its switch to its controller (token_treatment.go).
			if card.Controller == e.seat && len(game.TokenTreatmentsOf(card)) > 0 {
				e.specialActionMovesForCard(card, game.ZoneBattlefield)
				continue
			}
			if !(card.FaceDownIsPermanent() || game.HasSharedTypeLine(card)) || card.Controller != e.seat {
				continue
			}
			e.specialActionMovesForCard(card, game.ZoneBattlefield)
		}
	}
}

// specialActionMovesForCard emits one move per special action `card`
// offers in `zone` that the seat may take and afford right now.
func (e *enumerator) specialActionMovesForCard(card game.Card, zone game.ZoneKind) {
	g := e.g
	// ADR 0122 §6.2: the scope a Source filter asks about.
	if !e.enter(scope{source: card.InstanceID}) {
		return
	}
	offers := g.SpecialActionsOfferedLocked(e.seat, card, zone)
	for _, sa := range offers {
		if !game.SpecialActionKindBuilt(sa.Kind) {
			continue
		}
		if !g.SpecialActionOfferTimingOKLocked(e.seat, card, sa) {
			continue
		}
		// The cost is mana and nothing else, and it is the only
		// way a special action can be unaffordable — there is no
		// target to be missing and no choice to be unanswerable.
		// Priced through the same CR 601.2f pass the engine charges
		// with (#1319: SpecialActionManaCostForEffect), so a discount
		// like Ranar's "first foretell each turn costs {0}" is never
		// offered as an ordinary {2} the engine then charges less
		// for, or the reverse. Priced with the same zero spend
		// context the engine pays with, so restricted mana counts
		// here exactly as little as it does there.
		//
		// #5249: a cost with an {X} (Aurelia's Vindicator's disguise
		// {X}{3}{W}) is offered once, at the largest X the seat can pay
		// (CR 107.3d), with the X open from 0 to that, as an X cast's
		// is (ADR 0122 §6.2). Nothing else in the move is sized by X.
		x, xv := 0, (*MoveValue)(nil)
		// #5844: the engine's own payment gate, so a tax on a cost that
		// prints no mana is priced here as it is charged there.
		if g.SpecialActionChargesManaForEffect(e.seat, card, sa.Kind, sa) {
			cost, err := g.SpecialActionManaCostForEffect(e.seat, card, sa.Kind, sa)
			if err != nil {
				continue
			}
			// #5537: a suspend X's "X can't be 0" is the search's floor,
			// so a seat that can pay only X=0 is offered nothing.
			floor := game.SpecialActionXFloor(sa)
			best, ok := e.affordableXFrom(cost, game.SpecialActionSpendContextFor(sa, card), floor)
			if !ok {
				continue
			}
			if game.SpecialActionDemandsX(sa) {
				x, xv = best, openX(floor, best)
			}
		}
		label := sa.Label
		if label == "" {
			label = string(sa.Kind)
		}
		// A face-down permanent has NO NAME (CR 708.2), so the row
		// would read "Turn face up {1}{U} " with a dangling space.
		// The label alone is the whole of what the seat is choosing
		// between.
		switch {
		case sa.Kind == game.SpecialActionRevealAgenda:
			// ADR 0227: the offer's own label says which agenda.
			label = sa.Label + " (" + card.Name + ")"
		case sa.Kind == game.SpecialActionCompanion:
			// ADR 0172 §7: one sentence a seat can choose by.
			label = "Pay " + sa.Cost + ": put " + card.Name + " into your hand (companion)"
		case card.Name != "" && sa.Kind != game.SpecialActionUnlock:
			label += " " + card.Name
		}
		params := specialActionParams{
			CardID:  card.InstanceID.String(),
			Kind:    string(sa.Kind),
			Strict:  true,
			AutoTap: true,
			Door:    game.DoorName(sa.Door),
			XValue:  x,
		}
		if xv != nil {
			label += fmt.Sprintf(" for X=%d", x)
		}
		// #6249: a reveal morph cost names a card to show; the offer is
		// made only while one exists, so the first is always there.
		if opts := g.FaceUpRevealOptionsForEffect(e.seat, sa); len(opts) > 0 {
			params.RevealID = opts[0].String()
		}
		// S82: a sacrifice morph cost names the first creature that can
		// pay it (the offer is made only while one exists), and "you may
		// attach it to a creature" names the first of the seat's own
		// creatures it could enchant, other than the one sacrificed.
		var sacrificed uuid.UUID
		if opts := g.FaceUpSacrificeOptionsForEffect(e.seat, card.InstanceID, sa); len(opts) > 0 {
			sacrificed = opts[0]
			params.SacrificeID = sacrificed.String()
		}
		// S82: a discard or return morph cost names the first cards that
		// can pay it (the offer is made only while they exist), and
		// Vesuvan Shapeshifter's "you may choose another creature" the
		// strongest creature it could copy.
		if opts := g.FaceUpDiscardOptionsForEffect(e.seat, sa); len(opts) > 0 {
			params.DiscardID = opts[0].String()
		}
		if opts := g.FaceUpReturnOptionsForEffect(e.seat, card.InstanceID, sa); sa.ReturnCount > 0 && len(opts) >= sa.ReturnCount {
			for _, id := range opts[:sa.ReturnCount] {
				params.ReturnIDs = append(params.ReturnIDs, id.String())
			}
		}
		if sa.Kind == game.SpecialActionTurnFaceUp {
			best := -1 << 30
			for _, id := range g.FaceUpCopyOptionsForEffect(card.InstanceID) {
				if h, ok := g.LookupCardForEffect(id); ok && game.EffectiveOf(&h).Power > best {
					best = game.EffectiveOf(&h).Power
					params.CopyID = id.String()
				}
			}
		}
		if sa.Kind == game.SpecialActionTurnFaceUp {
			for _, id := range g.FaceUpAttachOptionsForEffect(card.InstanceID, sacrificed) {
				if h, ok := g.LookupCardForEffect(id); ok && h.Controller == e.seat {
					params.AttachID = id.String()
					break
				}
			}
		}
		// #1391: an offer a grant opened in another zone names its
		// price, because the card may offer the same kind twice
		// there (a Djinn of Fool's Fall under Fblthp: its own plot
		// cost and its mana cost). A card in its own zone offers each
		// kind once, and its params stay exactly as they were.
		if sa.Zone != "" {
			params.Cost = sa.Cost
		}
		// ADR 0189: a manifested or cloaked card whose card also has
		// morph or disguise offers turn_face_up twice, perhaps at the
		// same price, so each move names its route.
		if sa.Kind == game.SpecialActionTurnFaceUp && sa.Route != "" && turnFaceUpOffers(offers) > 1 {
			params.Route = string(sa.Route)
		}
		if sa.Zone == game.ZoneLibrary {
			label += " from the top of your library"
		}
		e.add(Move{
			Type:   TypeSpecialAction,
			Player: e.seat,
			Kind:   KindSpecialAction,
			Label:  label,
			Source: card.InstanceID,
			Params: mustJSON(params),
			Value:  xv,
			// #7547: a foretell or a suspend from an over-size hand at
			// the seat's own empty end step.
			// #8108: and none, turning face up included, in the seat's
			// own declare step with nothing attacking (#7991).
			AnswersNow: e.answerWindow().ownDeclareIdleVerdict(e.answerWindow().handSizeSpecialActionVerdict(sa.Kind, card.InstanceID, zone)),
		})
	}
}

// ignoreEffectMoves offers CR 116.2d's special action for every static
// ability that bears on the seat and may be ignored (Damping Engine,
// #1986): one move per source, paying with the first permanent of the
// payment order. The engine's own accessor decides what is on offer
// (IgnoreEffectOffersLocked), so this cannot disagree with it; the action
// has no mana cost and no timing beyond priority, so there is nothing
// else to ask. Under a split-second spell the move is still offered: a
// special action is neither a cast nor an activation (CR 702.61b).
func (e *enumerator) ignoreEffectMoves() {
	for _, offer := range e.g.IgnoreEffectOffersLocked(e.seat) {
		if !e.enter(scope{source: offer.Source}) {
			continue
		}
		if offer.ExileCount > 0 {
			// S82: paid by exiling N graveyard cards (Lost in Thought);
			// the engine offers it only when N are there.
			ids := make([]string, 0, offer.ExileCount)
			for _, id := range offer.ExileCandidates[:offer.ExileCount] {
				ids = append(ids, id.String())
			}
			e.add(Move{
				Type:   TypeSpecialAction,
				Player: e.seat,
				Kind:   KindSpecialAction,
				Label:  offer.Label,
				Source: offer.Source,
				Params: mustJSON(specialActionParams{
					CardID:   offer.Source.String(),
					Kind:     string(game.SpecialActionIgnoreEffect),
					ExileIDs: ids,
				}),
			})
			continue
		}
		if offer.ManaCost != "" {
			// #6247: paid in mana (Leonin Arbiter's {2}). Offered only
			// when the seat can pay it, in the special-action spend
			// context the engine charges with, strict and auto-tapped
			// like every other special action with mana (#544).
			cost, err := game.ParseCost(offer.ManaCost)
			if err != nil || !e.canPay(cost, 0, game.SpecialActionSpendContext(game.SpecialActionIgnoreEffect)) {
				continue
			}
			e.add(Move{
				Type:   TypeSpecialAction,
				Player: e.seat,
				Kind:   KindSpecialAction,
				Label:  offer.Label,
				Source: offer.Source,
				Params: mustJSON(specialActionParams{
					CardID:  offer.Source.String(),
					Kind:    string(game.SpecialActionIgnoreEffect),
					Strict:  true,
					AutoTap: true,
				}),
			})
			continue
		}
		e.add(Move{
			Type:   TypeSpecialAction,
			Player: e.seat,
			Kind:   KindSpecialAction,
			Label:  offer.Label,
			Source: offer.Source,
			Params: mustJSON(specialActionParams{
				CardID:      offer.Source.String(),
				Kind:        string(game.SpecialActionIgnoreEffect),
				SacrificeID: offer.Candidates[0].String(),
			}),
		})
	}
}

// planarDieMove offers CR 901.9's planar die (ADR 0216 §4) to the active
// player in their main phase with an empty stack, when they can pay its
// {N}, priced by the same CR 601.2f pass and spend context the engine
// charges with. It is taken on no card, so the params carry no card_id.
func (e *enumerator) planarDieMove() {
	g := e.g
	sa := g.PlanarDieOfferForLocked(e.seat)
	if sa == nil || !g.SpecialActionTimingOKLocked(e.seat, game.Card{}, game.SpecialActionPlanarDie) {
		return
	}
	cost, ok := g.PlanarDieCostForEffect(e.seat)
	if !ok || !e.canPay(cost, 0, game.SpecialActionSpendContext(game.SpecialActionPlanarDie)) {
		return
	}
	e.add(Move{
		Type:   TypeSpecialAction,
		Player: e.seat,
		Kind:   KindSpecialAction,
		Label:  sa.Label,
		Params: mustJSON(specialActionParams{
			Kind:    string(game.SpecialActionPlanarDie),
			Strict:  true,
			AutoTap: true,
		}),
	})
}

// outsidePlayMove offers the Wish right's action (#3955): name a card from
// the card database to play this turn. Offered while the seat holds the
// right (game.CanNameOutsideCardLocked) and its container is empty. The
// engine accepts the action whenever the right is live; the empty
// container is policy for an automated seat, which would otherwise name
// a fresh card at every priority it holds a card it cannot yet cast (a
// sorcery on another player's turn). A human has the button regardless.
func (e *enumerator) outsidePlayMove() {
	g, p := e.g, e.p
	if !g.CanNameOutsideCardLocked(e.seat) || (p.Sideboard != nil && p.Sideboard.Size() > 0) {
		return
	}
	right := g.OutsidePlayRightLocked(e.seat)
	if right == nil {
		return
	}
	e.add(Move{
		Type:   TypeOutsidePlay,
		Player: e.seat,
		Kind:   KindSpecialAction,
		Label:  right.SourceName + ": name a card you own from outside the game to play this turn",
		Params: mustJSON(struct {
			Kind string `json:"kind"`
		}{Kind: "outside_play"}),
	})
}

// turnFaceUpOffers counts the turn_face_up offers in a card's list.
func turnFaceUpOffers(offers []game.SpecialAction) int {
	n := 0
	for _, sa := range offers {
		if sa.Kind == game.SpecialActionTurnFaceUp {
			n++
		}
	}
	return n
}

// payToCancelMoves offers each "… unless they pay {N} before that step"
// payment waiting on the seat (#6220, game/pay_to_cancel.go) that it can
// afford, priced as an effect's cost (game.EffectCostSpend, #8371), as
// the engine pays it. Any
// time the seat has priority, split second or not: paying is neither a
// cast nor an activation.
func (e *enumerator) payToCancelMoves() {
	g := e.g
	for _, o := range g.PayToCancelOffersLocked(e.seat) {
		cost, ok := g.PayToCancelCostForEffect(e.seat, o.ID)
		if !ok || !e.canPay(cost, 0, game.EffectCostSpend(game.SpendPurposeUnknown)) {
			continue
		}
		label := "Pay " + o.Cost
		if o.Label != "" {
			label += ": " + o.Label
		}
		e.add(Move{
			Type:   TypeSpecialAction,
			Player: e.seat,
			Kind:   KindSpecialAction,
			Label:  label,
			Params: mustJSON(specialActionParams{
				CardID:  o.ID.String(),
				Kind:    string(game.SpecialActionPayToCancel),
				Strict:  true,
				AutoTap: true,
			}),
		})
	}
}

// ransomMoves offers each ransom on a card the seat owns in exile (S9-12,
// game/ransom.go) that it can afford, priced as an effect's cost
// (game.EffectCostSpend, #8371), as the engine pays it. Any time the seat has priority, split second
// or not.
func (e *enumerator) ransomMoves() {
	g := e.g
	for _, o := range g.RansomOffersLocked(e.seat) {
		cost, ok := g.RansomCostForEffect(e.seat, o.CardID)
		if !ok || !e.canPay(cost, 0, game.EffectCostSpend(game.SpendPurposeUnknown)) {
			continue
		}
		e.add(Move{
			Type:   TypeSpecialAction,
			Player: e.seat,
			Kind:   KindSpecialAction,
			Label:  "Pay " + o.Cost + ": return " + o.Name + " to hand (ransom)",
			Source: o.CardID,
			Params: mustJSON(specialActionParams{
				CardID:  o.CardID.String(),
				Kind:    string(game.SpecialActionRansom),
				Strict:  true,
				AutoTap: true,
			}),
		})
	}
}

// payToPreventMoves offers each "you may pay {1} any time you could cast an
// instant. If you do, prevent the next 1 damage that would be dealt to that
// permanent or player this turn" payment the seat holds (S82, #5458,
// Guardian Angel; game/pay_to_prevent.go) while the engine's timing allows
// it and the seat can afford it, priced as an effect's cost
// (game.EffectCostSpend, #8371), as the engine pays it. The payment may
// be made any number of times, so the move stays on offer after it is
// taken.
func (e *enumerator) payToPreventMoves() {
	g := e.g
	if !g.SpecialActionTimingOKLocked(e.seat, game.Card{}, game.SpecialActionPayToPrevent) {
		return
	}
	for _, o := range g.PayToPreventOffersLocked(e.seat) {
		cost, ok := g.PayToPreventCostForEffect(e.seat, o.Target)
		if !ok || !e.canPay(cost, 0, game.EffectCostSpend(game.SpendPurposeUnknown)) {
			continue
		}
		label := "Pay " + o.Cost + ": prevent the next " + strconv.Itoa(o.Amount) + " damage to " + o.TargetName
		e.add(Move{
			Type:   TypeSpecialAction,
			Player: e.seat,
			Kind:   KindSpecialAction,
			Label:  label,
			Params: mustJSON(specialActionParams{
				CardID:  o.Target.String(),
				Kind:    string(game.SpecialActionPayToPrevent),
				Strict:  true,
				AutoTap: true,
			}),
		})
	}
}
