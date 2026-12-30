package game

import "github.com/google/uuid"

// opponents_sacrifice_or_lose_footprint_10126.go — what the trigger-order
// check makes of Fandaniel, Telophoroi Ascian's end step (#10126): "each
// opponent may sacrifice a nontoken creature of their choice. Each opponent
// who doesn't loses 2 life for each instant and sorcery card in your
// graveyard." (FootprintOpponentsSacrificeNontokenOrLose).
//
// THE CHOICE. Each opponent decides, as the item resolves, whether to
// sacrifice and which nontoken creature (CR 701.21a): an optional item
// (optionalOrderShows), so another item that shows a hidden card, or that
// decides something itself, keeps the prompt.
//
// THE SACRIFICE. Every nontoken creature an opponent controls may go to its
// owner's graveyard, so each is written. Every nontoken permanent an
// opponent controls is read: one another item makes a creature joins the
// choice. A nontoken creature another item puts onto the battlefield under
// an opponent, or a control change, joins it too
// (opponentNontokenSetGrowsLocked). A token can't be chosen, so a token
// entering under anyone (Hazel of the Rootbloom's copy, the audit's 161172
// T7 partner) is set aside. A static on the board that could change card
// types refuses the step.
//
// THE LOSS. The count of instant and sorcery cards in the controller's
// graveyard is read now (spellCountReads: an item that can change a
// graveyard keeps the prompt, a token's own entry doesn't), and each
// opponent is declared to lose N for each, the worst case, for the
// elimination rules.

// FootprintOpponentsSacrificeNontokenOrLose: each opponent may sacrifice a
// nontoken creature; each who doesn't loses N life for each instant and
// sorcery card in the item's controller's graveyard (Fandaniel, #10126).
// See opponents_sacrifice_or_lose_footprint_10126.go.
const FootprintOpponentsSacrificeNontokenOrLose FootprintKind = "opponents_sacrifice_nontoken_or_lose"

// addOpponentsSacrificeNontokenOrLoseLocked adds a
// FootprintOpponentsSacrificeNontokenOrLose step.
//
// Caller must hold g.mu.
func (g *Game) addOpponentsSacrificeNontokenOrLoseLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	if p == nil || p.Eliminated || g.Battlefield == nil || g.boardTypeChangesLocked().cardTypes {
		return false
	}
	spells := 0
	for _, c := range p.Graveyard.Cards {
		if c.IsInstant() || c.IsSorcery() {
			spells++
		}
	}
	loss := s.N * spells
	a.spellCountReads = true
	var leavers []uuid.UUID
	opponents := map[uuid.UUID]bool{}
	for _, o := range g.Seats {
		if o == nil || o.ID == you || o.Eliminated {
			continue
		}
		opponents[o.ID] = true
		if loss > 0 {
			a.life[o.ID] |= lifeDown
			a.lifeLoss[o.ID] += loss
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !opponents[c.Controller] || c.IsToken() {
			continue
		}
		a.reads[c.InstanceID] = true
		if !c.IsCreature() {
			continue
		}
		a.writes[c.InstanceID] = true
		a.cards[c.Owner] = true
		leavers = append(leavers, c.InstanceID)
	}
	a.traitReads = true
	a.opponentNontokenSetReads = true
	// Each opponent decides: an optional item.
	a.optional = true
	a.emit(EventOptionChosen, EventChangeLife)
	if len(leavers) > 0 {
		a.sacrificedNotNoncreatureToken = true
		a.leaversNamed, a.stepLeavers = true, leavers
		a.emit(EventCardsChosen, EventSacrifice, EventZoneMove, EventLTB, EventUnattach)
		a.sacrificedNotNoncreatureToken, a.leaversNamed, a.stepLeavers = false, false, nil
	}
	return true
}

// opponentNontokenSetGrowsLocked reports whether a can add a nontoken
// creature to what b's opponents choose among: a control change, an entry
// it doesn't describe, or a nontoken entering under one of b's opponents.
//
// Caller must hold g.mu.
func (g *Game) opponentNontokenSetGrowsLocked(a, b *triggerAccess) bool {
	if a.emits[EventControlChanged] || (a.emits[EventETB] && len(a.entries) == 0) {
		return true
	}
	for _, e := range g.entriesWithAddersLocked(a) {
		if e.controller != b.controller && !e.token {
			return true
		}
	}
	return false
}
