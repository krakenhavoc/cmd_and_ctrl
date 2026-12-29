package game

import (
	"github.com/google/uuid"
)

// redistribute_life.go — "Redistribute any number of players' life
// totals." (Reverse the Sands, #5537). The caster chooses any number of
// players and hands that multiset of life totals back out among them, one
// each (the reminder text: "Each of those players gets one life total
// back").
//
// The answer is one permutation over every player still in the game:
// life_from[i] names the player whose life total the prompt's i-th player
// (PendingChoice.ChoosePlayers, in seat order) receives. A player who
// gets their own total back is a player not chosen, since choosing them
// and giving them their own total changes nothing (no zero-life event,
// CR 119.9), so "any number of players" and "a permutation of all of
// them" are the same answer space. The identity is always an answer.
//
// Each new total is set as CR 119.5 sets one: the player gains or loses
// the difference, through the CR 614 window, so every life-gain and
// life-loss payoff at the table sees the change. As with an exchange of
// life totals (effects_life_exchange.go) the changes are made one after
// another, in seat order, not as one event; no card in the catalog reads
// the difference.
//
// CR 119.7 and 119.8: a player who can't gain life can't receive a higher
// total, and one who can't lose life a lower one; a player whose life
// total can't change receives nothing else. An answer that would do any of
// those is refused (RedistributeLifeAllowedForEffect), so the chooser picks
// again; the identity always passes.
//
// CR 810.9f: "If an effect instructs a player to redistribute any number
// of players' life totals, that player may not affect more than one
// member of each team this way." At a Two-Headed Giant table an answer
// that gives more than one member of a team a total other than their own
// is refused the same way. Teammates' totals are always equal (CR 810.9a),
// so one member per team already reaches every total at the table.

// PendingChoiceRedistributeLife is "redistribute any number of players'
// life totals". The chooser is the caster; ChoosePlayers is every player
// in the game, in seat order; ChooseSuggested is the engine's recommended
// answer, in the same shape as the answer. Answered with {life_from},
// naming each of ChoosePlayers exactly once.
const PendingChoiceRedistributeLife PendingChoiceKind = "redistribute_life"

// AskRedistributeLifeForEffect queues the redistribution prompt for
// `chooser` over every player still in the game. Fewer than two players
// have nothing to redistribute, so nothing is asked. Returns the choice's
// ID, or uuid.Nil when nothing was queued.
//
// Caller must hold g.mu in write mode.
func (g *Game) AskRedistributeLifeForEffect(chooser, source uuid.UUID, reason string) uuid.UUID {
	if !g.playerInGameLocked(chooser) {
		return uuid.Nil
	}
	var players []uuid.UUID
	for _, p := range g.Seats {
		if !p.Eliminated {
			players = append(players, p.ID)
		}
	}
	if len(players) < 2 {
		return uuid.Nil
	}
	if reason == "" {
		reason = "Redistribute any number of players' life totals"
	}
	return g.QueueChoiceForEffect(PendingChoice{
		Kind:            PendingChoiceRedistributeLife,
		Chooser:         chooser,
		FromPlayer:      chooser,
		Source:          source,
		Reason:          reason,
		Count:           len(players),
		ChoosePlayers:   players,
		ChooseSuggested: g.redistributeLifeSuggestionLocked(chooser, players),
	})
}

// redistributeLifeSuggestionLocked is the answer the engine recommends to
// the chooser: they take the highest life total an opponent holds, and
// the opponent who had it takes theirs; everyone else keeps their own.
// When no opponent's total is higher than the chooser's, or that swap is
// not allowed (CR 119.7, 119.8), it is the identity.
//
// A teammate is never the one swapped (#9982). At an Emperor table teams
// don't share life (CR 809.7: a team's resources are not shared), so a
// general whose own emperor held the highest total would otherwise be
// offered their emperor's life, and the team loses with its emperor
// (CR 809.5b). At a Two-Headed Giant table teammates' totals are equal
// (CR 810.9a), so leaving them out changes nothing there; at a
// free-for-all table every other player is an opponent (CR 102.3).
func (g *Game) redistributeLifeSuggestionLocked(chooser uuid.UUID, players []uuid.UUID) []uuid.UUID {
	from := append([]uuid.UUID(nil), players...)
	me, best := -1, -1
	for i, id := range players {
		p := g.playerByIDLocked(id)
		if p == nil {
			continue
		}
		if id == chooser {
			me = i
			continue
		}
		if !g.IsOpponent(chooser, id) {
			continue
		}
		if best < 0 || p.Life > g.playerByIDLocked(players[best]).Life {
			best = i
		}
	}
	if me < 0 || best < 0 || best == me || g.playerByIDLocked(players[best]).Life <= g.playerByIDLocked(chooser).Life {
		return from
	}
	from[me], from[best] = players[best], players[me]
	if !g.redistributeLifeAllowedLocked(players, from) {
		return append([]uuid.UUID(nil), players...)
	}
	return from
}

// RedistributeLifeAllowedForEffect reports whether `from` answers a
// redistribution over `players`: a permutation of them (each named once)
// that gives no player a total CR 119.7 or 119.8 forbids them. The resolver
// and the legal-move enumerator both ask it, so the enumerator never
// offers an answer the engine refuses.
//
// Caller must hold g.mu (read or write).
func (g *Game) RedistributeLifeAllowedForEffect(players, from []uuid.UUID) bool {
	return g.redistributeLifeAllowedLocked(players, from)
}

func (g *Game) redistributeLifeAllowedLocked(players, from []uuid.UUID) bool {
	if len(from) != len(players) {
		return false
	}
	listed := make(map[uuid.UUID]bool, len(players))
	for _, id := range players {
		listed[id] = true
	}
	seen := make(map[uuid.UUID]bool, len(from))
	for _, id := range from {
		if !listed[id] || seen[id] {
			return false
		}
		seen[id] = true
	}
	if g.sharedTeamLocked() {
		// CR 810.9f: one member of each team at most.
		affected := map[int]bool{}
		for i, id := range players {
			p := g.playerByIDLocked(id)
			if p == nil || p.Team == 0 || from[i] == id {
				continue
			}
			if affected[p.Team] {
				return false
			}
			affected[p.Team] = true
		}
	}
	for i, id := range players {
		p, src := g.playerByIDLocked(id), g.playerByIDLocked(from[i])
		if p == nil || src == nil || p.Eliminated || src.Eliminated || src.Life == p.Life {
			continue
		}
		if !g.LifeTotalCanBecomeLocked(p, src.Life) {
			return false
		}
	}
	return true
}

// ResolveRedistributeLife answers a PendingChoiceRedistributeLife.
// `from[i]` is the player whose life total the prompt's i-th player
// receives. An answer that is not a permutation of the prompt's players,
// or that CR 119.7 or 119.8 forbids, is refused before the prompt is
// consumed, so the chooser can try again.
//
// Every total is read before any is written. A player who has left the
// game since the prompt was asked neither gives nor receives a total
// (CR 800.4a): the others keep the totals they had for those slots.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveRedistributeLife(choiceID, chooserID uuid.UUID, from []uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx, choice := g.findChoiceLocked(choiceID)
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	if choice.Kind != PendingChoiceRedistributeLife {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	players := append([]uuid.UUID(nil), choice.ChoosePlayers...)
	if !g.redistributeLifeAllowedLocked(players, from) {
		return ErrInvalidParam
	}
	source := choice.Source
	before := make(map[uuid.UUID]int, len(players))
	for _, id := range players {
		if p := g.playerByIDLocked(id); p != nil && !p.Eliminated {
			before[id] = p.Life
		}
	}
	g.dequeueChoiceLocked(idx)
	for i, id := range players {
		old, ok := before[id]
		total, srcOK := before[from[i]]
		if !ok || !srcOK || total == old {
			continue
		}
		p := g.playerByIDLocked(id)
		if p == nil {
			continue
		}
		if err := g.ChangePlayerLifeForEffect(source, id, total-p.Life); err != nil {
			return err
		}
	}
	// A player at 0 or less loses now (CR 704.5a), and every life
	// trigger the changes caused goes on the stack.
	g.runStateChecksLocked()
	return nil
}
