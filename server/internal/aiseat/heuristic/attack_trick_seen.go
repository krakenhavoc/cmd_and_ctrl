package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_trick_seen.go is Config.AttackTrickSeen (#9545, #8362
// look-ahead): Config.AttackTrickRisk's pump chance read from the tricks
// a seat has shown this game, as counter_wary.go reads counterspells.
//
// AttackTrickRisk (attack_trick.go) gave every defender that could hold a
// pump the same AttackTrickShare (0.25): a green, white, red or black seat
// with a card in hand and a land open. In 288 curated games that flat
// guess lost a few Elo (#9451): most decks hold few combat tricks, and
// the window came up 2,572 times in 48 games.
//
// With AttackTrickSeen, the chance is per seat and per card in hand, as
// counterChance prices a counter:
//
//	q      = AttackTrickCardShare + AttackTrickSeenShare·min(seen, AttackTrickSeenMax)
//	chance = 1 − (1 − q)^hand
//
// where seen is the tricks the seat has shown this game: instants whose
// purpose, or one of whose modes, is a pump or a protection grant until
// end of turn on a creature (a target's benefit with a Pump, or a
// TeamPump). They are read from every graveyard, by owner, and from the
// stack, by caster (a modal spell declares its modes only there): a cast
// trick counts as it is cast, and a milled or discarded one counts too,
// since either shows what the deck holds. An instance id is one card
// from the stack to the graveyard, so a trick counts once. The memo
// (Policy.trickSeen) keeps them once a card leaves the graveyard.
//
// The base share is low on purpose. The 44 arena decks (curated, wide and
// precon) hold 7 such instants in 4,400 cards: Boros Charm, Akroma's
// Will, Return of the Wildspeaker (three decks), Courageous Resolve and
// Eldritch Immunity. A seat that has shown one is a deck that runs them. The gates of mayHoldPump stay: a card in
// hand, mana open, an open source of a pump colour the deck can hold.
//
// Fair play (ADR 0247 §3): graveyards are public. It reads no hand and no
// library.

// trickMemo is the tricks each seat has shown this game.
type trickMemo struct {
	game string
	// bySeat is, per owner, the instance ids of its tricks seen.
	bySeat map[string]map[string]bool
}

// noteTricks reads every graveyard's tricks into the policy's per-game
// memo. Called with p.mu held, on every decision.
func (p *Policy) noteTricks(st *state) {
	// #9626: the block side reads the same memo (block_trick_seen.go).
	if !(p.cfg.AttackTrickRisk && p.cfg.AttackTrickSeen) && !(p.cfg.BlockTradeCosts && p.cfg.BlockTrickSeen) || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	m := p.trickSeen
	if m == nil || m.game != game {
		m = &trickMemo{game: game, bySeat: map[string]map[string]bool{}}
		p.trickSeen = m
	}
	note := func(owner string, c *protocol.CardView) {
		if owner == "" || !isCombatTrick(c) {
			return
		}
		if m.bySeat[owner] == nil {
			m.bySeat[owner] = map[string]bool{}
		}
		m.bySeat[owner][c.InstanceID] = true
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		for j := range s.Graveyard.Cards {
			c := &s.Graveyard.Cards[j]
			owner := c.Owner
			if owner == "" {
				owner = s.ID
			}
			note(owner, c)
		}
	}
	// A spell on the stack: its caster. A modal trick (Boros Charm) says
	// its modes only here.
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		note(c.Controller, c)
	}
}

// tricksSeenBy is how many tricks seat has shown this game.
func (p *Policy) tricksSeenBy(seat string) int {
	if p.trickSeen == nil {
		return 0
	}
	return len(p.trickSeen.bySeat[seat])
}

// isCombatTrick reports whether c is an instant that pumps or protects a
// creature until end of turn.
func isCombatTrick(c *protocol.CardView) bool {
	if c == nil || !isType(c, "instant") {
		return false
	}
	if trickPurpose(c.Purpose) {
		return true
	}
	if c.Modes != nil {
		for i := range c.Modes.Options {
			if trickPurpose(c.Modes.Options[i].Purpose) {
				return true
			}
		}
	}
	return false
}

// trickPurpose reports whether pu pumps or protects a creature until end
// of turn: a target's benefit with a Pump that adds toughness or a
// keyword, or a TeamPump that does.
func trickPurpose(pu *protocol.PurposeView) bool {
	if pu == nil {
		return false
	}
	if pu.TeamPump != nil && (pu.TeamPump.Toughness > 0 || len(pu.TeamPump.Keywords) > 0) {
		return true
	}
	if pu.Targets == nil {
		return false
	}
	for _, e := range *pu.Targets {
		if e.UntilEndOfTurn != targetBenefit || e.Pump == nil {
			continue
		}
		if e.Pump.Toughness > 0 || len(e.Pump.Keywords) > 0 || len(e.Pump.OneOf) > 0 {
			return true
		}
	}
	return false
}

// attackTrickShare is the chance AttackTrickRisk gives def's pump:
// AttackTrickShare, or with AttackTrickSeen the chance read from its
// hand and the tricks it has shown (see the file comment).
func (p *Policy) attackTrickShare(def *SeatEval) float64 {
	if !p.cfg.AttackTrickSeen || def == nil {
		return p.cfg.AttackTrickShare
	}
	return p.seenTrickChance(def.ID, def.Hand)
}

// seenTrickChance is 1 − (1 − q)^hand, where q is one card's chance of
// being a trick for seat: AttackTrickCardShare plus AttackTrickSeenShare
// per trick it has shown (to AttackTrickSeenMax).
func (p *Policy) seenTrickChance(seat string, hand int) float64 {
	seen := min(p.tricksSeenBy(seat), p.cfg.AttackTrickSeenMax)
	q := p.cfg.AttackTrickCardShare + p.cfg.AttackTrickSeenShare*float64(seen)
	if q <= 0 || hand <= 0 {
		return 0
	}
	return 1 - math.Pow(1-min(q, 1), float64(hand))
}
