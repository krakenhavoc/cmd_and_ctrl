package game

import "github.com/google/uuid"

// leaver_opponents_footprint.go reads FootprintLeaverOpponentsDraw and
// FootprintLeaverOpponentsGainLife (#9897): Bounty Board's "each of its
// controller's opponents draws a card and gains 2 life", where "its" is
// the creature that died. The players are fixed by the triggering exit
// before the batch exists, as FootprintLeaverControllerLosesLife's loser
// is; each is then FootprintDrawEachPlayer's draw or FootprintGainLife's
// gain, for those players. Opponents are CR 102.3's, so a teammate of the
// creature's controller is not one.

// addLeaverOpponentsStepLocked adds the step's draws or gains to a. An
// unstamped exit, or a controller who has left the game, is refused.
//
// Caller must hold g.mu.
func (g *Game) addLeaverOpponentsStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventLTB {
		return false
	}
	who, stamped := t.Trigger.Event.LeftUnderControlOf()
	leaver := g.playerByIDLocked(who)
	if !stamped || leaver == nil || leaver.Eliminated {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !g.IsOpponent(who, p.ID) {
			continue
		}
		switch s.Kind {
		case FootprintLeaverOpponentsDraw:
			a.cards[p.ID] = true
			a.draws[p.ID] += s.N
		case FootprintLeaverOpponentsGainLife:
			a.life[p.ID] |= lifeUp
			if a.gains == nil {
				a.gains = map[uuid.UUID][]int{}
			}
			a.gains[p.ID] = append(a.gains[p.ID], s.N)
		default:
			return false
		}
	}
	if s.Kind == FootprintLeaverOpponentsDraw {
		a.emit(EventDrawCard)
	} else {
		a.emit(EventChangeLife)
	}
	return true
}
