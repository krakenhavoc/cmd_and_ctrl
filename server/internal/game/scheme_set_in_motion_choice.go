package game

import "github.com/google/uuid"

// scheme_set_in_motion_choice.go — "As you set this scheme in motion,
// choose an opponent." (Bow to My Command, S8-31, #6479).
//
// The choice is part of setting the scheme in motion (CR 701.32b), not a
// trigger: nothing can respond to it, and it can't be countered. It is
// queued the moment the scheme turns face up, the way an "as this enters,
// choose a player" permanent queues its question
// (QueueChoosePlayerAsEntersForEffect): the same option pick over seats,
// and the open prompt stops priority, so no player can act before it is
// answered. Until then the scheme's chosen player is nobody, which is the
// safe direction (its statics bind no one). A seat that leaves while the
// question is open comes off its buttons like any seat prompt's.

// setInMotionChooseOpponentThen stores the answer on the face-up scheme,
// Carry's one ID. An on-disk key: never renamed, never reused.
var setInMotionChooseOpponentThen OptionPickThen

func init() {
	setInMotionChooseOpponentThen = RegisterOptionPickThen("option-pick/scheme-set-in-motion-choose-opponent",
		func(g *Game, r OptionPicked) error {
			if len(r.Carry) == 0 {
				return nil
			}
			chosen := chosenSeat(r)
			if g.SetSchemeChosenPlayerForEffect(r.Carry[0], chosen) {
				c, p := g.faceUpSchemeLocked(r.Carry[0])
				actor := uuid.Nil
				if p != nil {
					actor = p.ID
				}
				if c != nil {
					g.EmitEvent(Event{Kind: EventPlayerChosen, Actor: actor, CardID: c.InstanceID, Target: chosen, Label: g.seatLabelLocked(chosen)})
				}
			}
			return nil
		})
}

// queueSetInMotionOpponentChoiceLocked asks p, who has just set c in
// motion, for the opponent c's catalog entry chooses, when it declares
// one. Caller must hold g.mu (write).
func (g *Game) queueSetInMotionOpponentChoiceLocked(p *Player, c Card) {
	d := catalogDef(CatalogKey(c))
	if d == nil || !d.SetInMotionChoosesOpponent {
		return
	}
	// Every other player is the archenemy's opponent (CR 904.1, the
	// team plays against the archenemy).
	var opps []uuid.UUID
	for _, s := range g.Seats {
		if s != nil && s.ID != p.ID && !s.Eliminated {
			opps = append(opps, s.ID)
		}
	}
	eligible := g.eligibleChosenPlayersLocked(opps)
	if len(eligible) == 0 {
		return
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.ID,
		Source:   c.InstanceID,
		Question: c.Name + " — choose an opponent",
		Options:  g.seatChoiceOptionsLocked(eligible),
		ThenKey:  setInMotionChooseOpponentThen,
		Carry:    []uuid.UUID{c.InstanceID},
	})
}
