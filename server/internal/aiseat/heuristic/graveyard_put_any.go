package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_put_any.go is Config.PricePutsFromAnyGraveyard (#9046): a
// choose_cards pick that puts the named card onto the battlefield under
// the bot's control, from candidates in more than one player's
// graveyard.
//
// Necromantic Selection reads "Destroy all creatures, then return a
// creature card put into a graveyard this way to the battlefield under
// your control." Its candidates sit in every graveyard the wipe filled,
// so valueTakenFromGraveyard (the bot's own graveyard only) never read
// it, and every card was the flat "choose cards" 0.50: at judged111
// seeds 11110502 round 8 and 11110506 round 15 the bot took the first
// listed, Tower Winder (1/1) over Endbringer and Cemetery Reaper (2/2)
// over Benthic Anomaly. Now each named card is worth the permanent it
// becomes (permanentValue), as a put from the hand is.

// valuePutFromAnyGraveyard prices an answer to such a pick: the bodies
// it names. ok is false for any other prompt, for one whose candidates
// are not all in some player's graveyard, and with the switch off.
func (p *Policy) valuePutFromAnyGraveyard(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PricePutsFromAnyGraveyard || ch == nil || len(ch.Options) == 0 || st.view == nil {
		return 0, false
	}
	if ch.ChooseDestination != chooseOntoBattlefield && ch.ChooseDestination != chooseOntoBattlefieldTapped {
		return 0, false
	}
	yards := map[string]bool{}
	for i := range st.view.Seats {
		for j := range st.view.Seats[i].Graveyard.Cards {
			yards[st.view.Seats[i].Graveyard.Cards[j].InstanceID] = true
		}
	}
	var v float64
	for i := range ch.Options {
		c := &ch.Options[i]
		if !yards[c.InstanceID] {
			return 0, false
		}
		if slices.Contains(named, c.InstanceID) {
			v += st.w.permanentValue(c)
		}
	}
	return v, true
}
