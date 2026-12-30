package heuristic

import (
	"strings"
)

// graveyard_exile_one_card.go: Config.PriceOneCardGraveyardExile (#9678,
// bot276). Relic of Progenitus's "{T}: Target player exiles a card from
// their graveyard." targets a player. It gives up nothing, so the one-shot
// hold (graveyard_exile_hold.go, #8219) never sees it, and it was priced as
// any player target is: a flat +2.30 at the table leader. In seed 2760002
// it was tapped every upkeep, four of six times at an empty graveyard while
// another seat's held cards. With the switch on, the row is priced by the
// target's graveyard. An empty graveyard, the bot's own or a teammate's is
// priced at emptyActivation, below passing. Otherwise it is worth the least
// card the owner can give up: oneCardExileNoncreature when the graveyard
// holds a noncreature card, else oneCardExileCreature.

// The least card a "target player exiles a card from their graveyard"
// takes: the owner gives up a noncreature card while it has one.
const (
	oneCardExileNoncreature = 0.3
	oneCardExileCreature    = 0.6
)

// oneCardGraveyardExile prices cp's activation as described at the top of
// this file. ok is false when the switch is off or the row is not such a
// row.
func (p *Policy) oneCardGraveyardExile(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceOneCardGraveyardExile || len(cp.Targets) != 1 || cp.Targets[0].Kind != "player" {
		return 0, "", false
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || row.Purpose == nil || !row.Purpose.Declares("graveyard") || row.SacrificeSelf || row.ExileSelf ||
		row.Purpose.ExilesTargetGraveyard || !strings.Contains(strings.ToLower(row.Label), "exiles a card from their graveyard") {
		return 0, "", false
	}
	id := cp.Targets[0].ID
	s := st.seatByID(id)
	if id == st.me || st.mate(id) || s == nil {
		return emptyActivation, "activate: it exiles a card of the bot's own side", true
	}
	if len(s.Graveyard.Cards) == 0 {
		return emptyActivation, "activate: the graveyard it picks is empty", true
	}
	for j := range s.Graveyard.Cards {
		if !isCreature(&s.Graveyard.Cards[j]) {
			return oneCardExileNoncreature, "activate: the card its owner gives up", true
		}
	}
	return oneCardExileCreature, "activate: the creature card its owner gives up", true
}
