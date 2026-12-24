package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// vote_players.go is #7774's Config.VotePlayersByThreat: a ballot over
// players (Mob Verdict, effects.VoteForPlayers) whose hints tie.
//
// Mob Verdict's hints give every opponent of the caster the same number
// (the caster wants a vote on any opponent; an opponent wants it on
// anyone but the caster, whom a vote only gives a card), so voteValue
// read every such option alike and the ballot went to the first one
// offered: seat order. Every bot at the table voted for the lowest
// seat it could, and the caster sent its 2 damage to each creature onto
// the one board that was helping it (seed 7951204 round 11: s0 at 30
// life voted on while s2 held 52 power).
//
// With the switch on, an option naming an opponent of the bot is
// leaned towards the seat the threat model (table_threat.go) reads as
// closest to winning, the same read choose_player.go gives a "choose an
// opponent" harm. The lean is ranked, and it stays below half the gap
// between two different hint values, so it only orders options the card
// rates alike: an opponent's vote for the caster stays below every vote
// for another opponent.

// votePlayerLeanShare is the share of the smallest hint gap the whole
// lean may take: under half, so a hinted-worse option never overtakes.
const votePlayerLeanShare = 0.4

// votePlayerLean is what option i of a player ballot adds for the seat
// it names: up to votePlayerLeanShare of gap for the opponent closest to
// winning, nothing for the furthest, and nothing for the bot itself or
// for an option that names no seat. gap is the value between two
// adjacent hint steps.
func (st *state) votePlayerLean(cfg Config, ch *protocol.PendingChoiceView, i int, gap float64) float64 {
	if !cfg.VotePlayersByThreat || ch == nil || i < 0 || i >= len(ch.PickOptions) {
		return 0
	}
	who := ch.PickOptions[i].Player
	if who == "" || who == st.me {
		return 0
	}
	t := st.table()
	if t.Of(who) == nil {
		return 0
	}
	// Rank among the opponents the ballot names: how many score below.
	below, opps := 0, 0
	score := t.Score(who)
	for _, o := range ch.PickOptions {
		if o.Player == "" || o.Player == st.me || t.Of(o.Player) == nil {
			continue
		}
		opps++
		if s := t.Score(o.Player); s < score {
			below++
		}
	}
	if opps < 2 {
		return 0
	}
	return votePlayerLeanShare * gap * float64(below) / float64(opps-1)
}
