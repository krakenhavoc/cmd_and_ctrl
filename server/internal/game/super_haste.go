package game

import (
	"errors"

	"github.com/google/uuid"
)

// super_haste.go — S10-08 (#6479): super haste.
//
//	Rocket-Powered Turbo Slug: "Super haste (This may attack the turn
//	before you cast it. (You may put this card from your hand onto the
//	battlefield tapped and attacking during your declare attackers step.
//	If you do, you lose the game at the beginning of your next turn's end
//	step unless you pay this card's mana cost during that turn.))"
//
//	Need for Speed (Not the Odyssey One): "... speed 4 and higher and
//	super haste. (You may put a creature with super haste from your hand
//	onto the battlefield tapped and attacking during your declare
//	attackers step. You may pay its mana cost any time during your next
//	turn. At the beginning of that turn's end step, if you haven't paid
//	its mana cost, you lose the game. ...)"
//
// The Comprehensive Rules define no super haste, so the keyword is read
// from its reminder text, in three pieces the engine already has:
//
//   - the PUT is a CR 116.2 special action (special_action.go) taken on
//     a creature card in your hand, with no cost, any time you hold
//     priority during your own declare attackers step: no stack, nothing
//     to respond to. The card enters tapped and attacking through the
//     hand door ninjutsu uses (ZoneEntryOptions.Attacking), never
//     declared as an attacker (CR 508.4), so it triggers nothing that
//     watches attacks. What it attacks is its controller's choice
//     (CR 508.4): one option_pick over the defenders, the defender its
//     controller's other attackers are attacking first
//     (entryAttackCandidatesLocked), asked only when there are two or
//     more. With nothing to attack it enters tapped, not attacking.
//   - the DEBT is an ordinary delayed trigger (CR 603.7) at the
//     beginning of the end step of its controller's next turn
//     (ControllerTurnOnly, AfterThisTurn): "if you haven't paid its mana
//     cost, you lose the game". It is scheduled as the card is put,
//     whatever happens to the creature afterwards: the debt is the
//     player's, and "this card's mana cost" is read as the card is put
//     ({X} as 0).
//   - the PAYMENT rides the trigger as #6220's PayToCancel
//     (pay_to_cancel.go) with NextTurnOnly: payable any time the player
//     has priority during that next turn, and then the trigger never
//     triggers (an intervening "if", CR 603.4). If it has triggered
//     anyway, the player is asked once more as it resolves, the last
//     moment "during that turn" they could have paid in response. A
//     card with no mana cost can't be paid for (CR 118.6), so its debt
//     is never offered.

// SpecialActionSuperHaste puts a creature card with super haste from its
// owner's hand onto the battlefield tapped and attacking (S10-08). Its
// card_id is the card in hand.
const SpecialActionSuperHaste SpecialActionKind = "super_haste"

// SuperHasteLabel is the offer's menu row and log line.
const SuperHasteLabel = "Super haste (put onto the battlefield tapped and attacking)"

// SuperHasteOffer is the special action a card printing super haste
// offers (effects.SuperHaste), and the one Need for Speed gives a
// creature card in its controller's hand.
func SuperHasteOffer() SpecialAction {
	return SpecialAction{Kind: SpecialActionSuperHaste, Label: SuperHasteLabel}
}

// superHasteWindowOpenLocked is the window: the actor's own declare
// attackers step, while they hold priority. A special action is neither
// a cast nor an activation, so split second does not close it
// (CR 702.61b). Caller must hold g.mu.
func (g *Game) superHasteWindowOpenLocked(playerID uuid.UUID) bool {
	return g.State == StateActive && g.Turn.Step == StepDeclareAttackers &&
		g.IsActiveTeamPlayerLocked(playerID) && g.holdsPriorityLocked(playerID)
}

// handSuperHasteGrantOffersLocked is the super haste a permanent `actor`
// controls gives the creature cards in their hand (Need for Speed, at
// speed 4 or higher: SpecialActionGrant.MinSpeed). The grant names
// "creatures you control", and its reminder text is about the creature
// cards in your hand, the only place super haste does anything. A card
// that prints super haste keeps its own offer and gets no second one.
//
// Caller must hold g.mu (read or write).
func (g *Game) handSuperHasteGrantOffersLocked(actor uuid.UUID, card Card, zone ZoneKind, own []SpecialAction) []SpecialAction {
	if zone != ZoneHand || !card.IsCreature() {
		return nil
	}
	p := g.playerByIDLocked(actor)
	if p == nil || p.Hand == nil || !p.Hand.Contains(card.InstanceID) {
		return nil
	}
	for _, sa := range own {
		if sa.Kind == SpecialActionSuperHaste {
			return nil
		}
	}
	for _, gr := range g.specialActionGrantsLocked(actor) {
		if gr.Kind == SpecialActionSuperHaste && gr.Zone == ZoneHand && p.Speed >= gr.MinSpeed {
			return []SpecialAction{SuperHasteOffer()}
		}
	}
	return nil
}

// superHasteAttacks is the keyed answer to "what does it attack?": the
// card is the carry's first ID, and the defender is read off the option
// picked (#994's rule). An on-disk key: never renamed, never reused.
var superHasteAttacks = RegisterOptionPickThen("option-pick/super-haste-attacks", superHasteAttacksAnswered)

func superHasteAttacksAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) == 0 || r.Option == nil {
		return nil
	}
	target := entryAttackOptionTarget(*r.Option)
	return g.superHastePutLocked(r.Chooser, r.Carry[0], target)
}

// superHasteLocked is the super_haste performer: ask what the card
// attacks when there is a choice, else put it at once. Caller must hold
// g.mu.
func (g *Game) superHasteLocked(p *Player, cardID uuid.UUID, _ SpecialAction) error {
	targets := g.entryAttackCandidatesLocked(p.ID)
	if len(targets) > 1 {
		name := "this card"
		if c, ok := findInZone(p.Hand, cardID); ok && c.Name != "" {
			name = c.Name
		}
		if g.QueueOptionPickForEffect(OptionPickPrompt{
			Chooser:  p.ID,
			Source:   cardID,
			Question: name + " (super haste) — what does it attack?",
			Options:  g.entryAttackOptionsLocked(targets),
			Purpose:  ControlForAttack,
			Subject:  cardID,
			ThenKey:  superHasteAttacks,
			Carry:    []uuid.UUID{cardID},
		}) != uuid.Nil {
			return nil
		}
	}
	target := uuid.Nil
	if len(targets) > 0 {
		target = targets[0]
	}
	return g.superHastePutLocked(p.ID, cardID, target)
}

// superHastePutLocked puts the card from `player`'s hand onto the
// battlefield tapped and attacking `target` (uuid.Nil: not attacking,
// CR 508.4a) and schedules the debt. A card no longer in that hand (it
// cannot leave while the question is open, but a restore could) is left
// alone. Caller must hold g.mu.
func (g *Game) superHastePutLocked(player, cardID, target uuid.UUID) error {
	p := g.playerByIDLocked(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	card, ok := findInZone(p.Hand, cardID)
	if !ok {
		return nil
	}
	cost, payable := superHasteCost(card)
	name := card.Name
	if _, err := g.PutFromHandOntoBattlefieldForEffect(cardID, HandEntryOptions{
		Controller: player,
		Tapped:     true,
		Attacking:  target,
	}); err != nil && !errors.Is(err, ErrCardNotFound) {
		return err
	}
	dt := DelayedTrigger{
		Controller:         player,
		SourceCardID:       cardID,
		Label:              superHasteDebtLabel(name),
		At:                 StepEnd,
		ControllerTurnOnly: true,
		AfterThisTurn:      true,
		Body:               superHasteDebtBody,
		Params:             EffectParams{Cost: cost, Name: name},
	}
	if payable {
		dt.PayToCancel = &PayToCancel{Player: player, Cost: cost, NextTurnOnly: true}
	}
	g.ScheduleDelayedTriggerForEffect(dt)
	return nil
}

// superHasteDebtLabel is the waiting trigger's label: what happens
// unless the debt is paid.
func superHasteDebtLabel(name string) string {
	if name == "" {
		name = "super haste"
	}
	return name + " (super haste) — you lose the game"
}

// superHasteCost is "this card's mana cost" as the card is put, {X} as
// 0, and whether it can be paid at all: a card with no mana cost can't
// (CR 118.6). A mana cost of {0} is written "{0}" and is paid for free.
func superHasteCost(card Card) (string, bool) {
	parsed, ok := libraryManaCost(card)
	if !ok {
		return "", false
	}
	parsed.XSlots = 0
	cost := parsed.String()
	if cost == "" {
		cost = "{0}"
	}
	return cost, true
}

// superHasteDebtBody is the debt's trigger as it resolves: "if you
// haven't paid its mana cost, you lose the game". Reaching here means
// it was not paid while the trigger waited (paying removes the trigger),
// so the player is asked once more, with the trigger resolving, and
// loses on a decline. A debt that can't be paid loses at once. An
// on-disk key: never renamed, never reused.
var superHasteDebtBody = DelayedBody("super-haste/debt", superHasteDebt)

// superHasteDebtDeclined is the decline: the controller loses the game.
// The pay branch does nothing (the debt is paid). An on-disk key.
var superHasteDebtDeclined = RegisterPayUnlessBranches("pay-unless/super-haste-debt", nil, func(g *Game, r PayUnlessAnswer) error {
	_, err := g.LoseTheGameForEffect(r.Chooser, r.Source)
	return err
})

func superHasteDebt(g *Game, item *StackItem, p EffectParams) error {
	if p.Cost == "" {
		lost, err := g.LoseTheGameForEffect(item.Controller, item.SourceCardID)
		if err != nil {
			return err
		}
		if lost || g.State != StateActive {
			return ErrStopResolution
		}
		return nil
	}
	return g.QueuePayUnlessPromptKeyedForEffect(PayUnlessKeyedPrompt{
		Chooser:    item.Controller,
		Source:     item.SourceCardID,
		Cost:       p.Cost,
		Question:   "Pay " + p.Cost + " for " + superHasteName(p.Name) + " (super haste), or lose the game?",
		Then:       superHasteDebtDeclined,
		InThisStep: true,
	})
}

func superHasteName(name string) string {
	if name == "" {
		return "this card"
	}
	return name
}
