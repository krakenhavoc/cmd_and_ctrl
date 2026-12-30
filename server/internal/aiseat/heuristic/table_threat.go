package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// table_threat.go is the shared multiplayer threat model (#3615): one
// read, per decision, of who is winning a four-player table, which any
// decision that has to pick between opponents can consult instead of
// keeping its own idea of "the leader".
//
// It answers three questions:
//
//   - Who leads? Each live seat gets a Score: how close it is to
//     winning, in the board evaluation's units. It reads what a player
//     at the table can see: the seat's permanents (SeatEval.Board, which
//     already prices engines, planeswalkers and mana), its cards in
//     hand, the power it can swing with and how much of that power
//     flies or tramples over blockers, the commander damage it has
//     already dealt, and its life as staying power. Ranked lists the
//     opponents by it.
//   - How far ahead? Margin is a seat's Score less the best other
//     seat's, and Share its part of the whole table's. A seat far ahead
//     of the rest is the one to pressure; a seat level with two others
//     is not worth singling out.
//   - Am I the archenemy? Archenemy reports that the bot itself leads by
//     at least TableWeights.ArchenemyMargin: the table's other three
//     seats will (and, if they play well, should) point everything at
//     it, so it plays defensively.
//
// It is deliberately not Weights.Threat. That function ranks a seat as
// a place to point damage, and adds a premium for life already lost, so
// a seat at 8 with an empty board ranks above a seat at 40 with a 30
// power board. The model here is about who wins, and a seat's life is
// its staying power: the seat at 8 is the one LEAST likely to win.
// "Who can I kill" is a separate question with its own answers (the
// lethal push, the finishing bonus for damage at a player).
//
// Everything comes off protocol.GameView and the SeatEvals the policy
// already computed; it never reads internal/game (ADR 0033 §3). Seat
// order breaks every tie, and no map order reaches a result.

// TableWeights are the threat model's constants. The units are the
// board evaluation's, so a Score is comparable to SeatEval.Board.
type TableWeights struct {
	// Hand is per card in hand: unseen cards are the threat a player
	// has not shown yet.
	Hand float64
	// Power is per point of combat power the seat's creatures carry,
	// tapped or not, on top of what their bodies add to Board: power is
	// how a seat takes the other players' life.
	Power float64
	// Evasive is per point of that power that flies, has menace or
	// trample, or can't be blocked, on top of Power: it reaches a life
	// total through a board of blockers.
	Evasive float64
	// CommanderDamage is per point of combat damage one of the seat's
	// commanders has dealt a single live opponent (the most, over its
	// commanders and their victims). At 21 that opponent is dead
	// (CR 903.10a), whatever its life.
	CommanderDamage float64
	// Life is per point of life: staying power. Small, because 40 life
	// without a board wins nothing.
	Life float64
	// ArchenemyMargin is how far the bot's own Score must lead every
	// opponent's before Archenemy reports true.
	ArchenemyMargin float64
}

// DefaultTableWeights is the shipped tuning.
func DefaultTableWeights() TableWeights {
	return TableWeights{
		Hand:            0.80,
		Power:           0.50,
		Evasive:         0.50,
		CommanderDamage: 0.40,
		Life:            0.10,
		ArchenemyMargin: 8,
	}
}

// SeatThreat is one live seat's read in the threat model.
type SeatThreat struct {
	ID   string
	Seat int
	Life int
	// Hand is the number of cards in its hand.
	Hand int
	// Mana is the number of its untapped mana-producing permanents.
	Mana int
	// Power is the combat power of all its creatures, tapped or not.
	Power int
	// EvasivePower is the part of Power on creatures with flying,
	// menace, trample, shadow or horsemanship, or that can't be blocked.
	EvasivePower int
	// CommanderDamage is the most combat damage one of its commanders
	// has dealt one live opponent (CR 903.10a).
	CommanderDamage int
	// Board is SeatEval.Board: every permanent it controls, priced.
	Board float64
	// Clock is how many of its combat steps, at today's Power and with
	// nothing blocked, the live opponent with the least life survives:
	// ceil(life / Power). Zero when it has no power.
	Clock int
	// Score is how close the seat is to winning: the higher, the more
	// the table should worry about it.
	Score float64
}

// TableThreat is the threat model for one decision.
type TableThreat struct {
	// Me is the deciding seat.
	Me string
	// Seats holds every live seat, the bot's own included.
	Seats map[string]*SeatThreat
	// Ranked is the live opponents, highest Score first, seat order
	// breaking ties.
	Ranked []*SeatThreat
	// margin is TableWeights.ArchenemyMargin, kept for Archenemy.
	margin float64
}

// Of is a live seat's read, or nil for an eliminated or unknown seat.
func (t *TableThreat) Of(seat string) *SeatThreat {
	if t == nil {
		return nil
	}
	return t.Seats[seat]
}

// Score is a live seat's Score, or 0 for an eliminated or unknown seat.
func (t *TableThreat) Score(seat string) float64 {
	if s := t.Of(seat); s != nil {
		return s.Score
	}
	return 0
}

// Leader is the most threatening live opponent, or nil when none is
// left.
func (t *TableThreat) Leader() *SeatThreat {
	if t == nil || len(t.Ranked) == 0 {
		return nil
	}
	return t.Ranked[0]
}

// Margin is how far a live seat's Score leads the best other live
// seat's, the bot's own included: negative when someone else is ahead
// of it. Zero for a seat that is the only one left, or unknown.
func (t *TableThreat) Margin(seat string) float64 {
	s := t.Of(seat)
	if s == nil {
		return 0
	}
	best, any := 0.0, false
	for _, o := range t.sorted() {
		if o.ID == seat {
			continue
		}
		if !any || o.Score > best {
			best, any = o.Score, true
		}
	}
	if !any {
		return 0
	}
	return s.Score - best
}

// Share is a live seat's part of the table's total Score, from 0 to 1.
// Scores below zero count as zero. A table where every Score is zero
// shares it evenly.
func (t *TableThreat) Share(seat string) float64 {
	s := t.Of(seat)
	if s == nil {
		return 0
	}
	var sum float64
	n := 0
	for _, o := range t.sorted() {
		sum += max(o.Score, 0)
		n++
	}
	if sum <= 0 {
		return 1 / float64(n)
	}
	return max(s.Score, 0) / sum
}

// Archenemy reports whether the bot itself leads every live opponent
// by at least TableWeights.ArchenemyMargin, with two or more opponents
// left. With one it is false: in a duel the seat ahead has nobody to
// be ganged up on by, and should press its lead.
func (t *TableThreat) Archenemy() bool {
	if t == nil || len(t.Ranked) < 2 || t.Of(t.Me) == nil {
		return false
	}
	return t.Margin(t.Me) >= t.margin
}

// sorted is every live seat in seat order, so a sum over them is the
// same in every run (#2730).
func (t *TableThreat) sorted() []*SeatThreat {
	out := make([]*SeatThreat, 0, len(t.Seats))
	for _, s := range t.Seats {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seat < out[j].Seat })
	return out
}

// table is the threat model for this decision, built on first use
// from the view and the SeatEvals newState already made.
func (st *state) table() *TableThreat {
	if st.threat == nil {
		// Config.TeamAware (teams.go): st.mates is nil with it off.
		st.threat = st.w.Table.assess(st.view, st.evals, st.me, st.teams)
	}
	return st.threat
}

// threatDamageScale is what a point of damage at opponent `def` is
// worth, as a multiple of the flat DamageToOpponent
// (Config.ThreatWeightedAttacks): the opponents' count times def's part
// of their total Score, from threatScaleMin to threatScaleMax. Three
// level opponents are 1 each; a leader with two thirds of the
// opponents' threat is 2, and a seat with a twelfth of it 0.25. With
// one opponent left, or nothing scored, it is 1.
//
// The clamp was [0.5, 1.5] until #8030: at a four-seat table a seat
// far behind still drew half-price damage and a runaway leader at a
// 55% Score share drew only 22–39% of the harm, so the owner widened it.
func (st *state) threatDamageScale(def string) float64 {
	if st.teamOpponents() {
		// #8521 (teams_play.go): damage at either opponent comes off one
		// life (CR 810.9).
		return 1
	}
	t := st.table()
	if len(t.Ranked) < 2 {
		return 1
	}
	var sum float64
	for _, o := range t.Ranked {
		sum += max(o.Score, 0)
	}
	if sum <= 0 {
		return 1
	}
	f := float64(len(t.Ranked)) * max(t.Score(def), 0) / sum
	f = min(max(f, threatScaleMin), threatScaleMax)
	if st.runawayFocus {
		// #9057 (runaway_leader.go): a seat losing to the same leader.
		if l := st.runawayLeader(); l != "" && l != def {
			f *= runawayTrailerScale
		}
	}
	return f
}

// threatScaleMin and threatScaleMax bound threatDamageScale (#8030).
const (
	threatScaleMin = 0.25
	threatScaleMax = 2.0
)

// evasiveKeywords are the keywords that get power past a board of
// ordinary blockers.
var evasiveKeywords = []string{"flying", "menace", "trample", "shadow", "horsemanship"}

// AssessTable builds the threat model for `me` from the view and the
// SeatEvals Evaluate made of it.
//
// At a team table (PlayerView.Team, or an Archenemy table's teams:
// tableTeams, teams.go) a seat's teammates are not
// its opponents (CR 102.3): Ranked leaves out me's teammates, a seat's
// Clock is against the other team, and a commander's damage to a
// teammate of its owner is not counted.
func (tw TableWeights) AssessTable(v *protocol.GameView, evals map[string]*SeatEval, me string) *TableThreat {
	teams, _ := tableTeams(v, true)
	return tw.assess(v, evals, me, teams)
}

// assess is AssessTable under the team map teams (seat ID to team, nil
// at a free-for-all table or with Config.TeamAware off).
func (tw TableWeights) assess(v *protocol.GameView, evals map[string]*SeatEval, me string, teams map[string]int) *TableThreat {
	t := &TableThreat{Me: me, Seats: map[string]*SeatThreat{}, margin: tw.ArchenemyMargin}
	if v == nil {
		return t
	}
	team := teams
	// mates reports whether a and b are different seats of one team.
	mates := func(a, b string) bool {
		return a != b && team[a] != 0 && team[a] == team[b]
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		e := evals[s.ID]
		if s.Eliminated || e == nil || e.Eliminated {
			continue
		}
		t.Seats[s.ID] = &SeatThreat{
			ID: s.ID, Seat: s.Seat, Life: s.Life, Hand: s.Hand.Count,
			Mana: e.UntappedMana, Board: e.Board,
		}
	}
	// Who owns each commander, wherever the view shows it.
	commanderOwner := map[string]string{}
	for i := range v.Seats {
		s := &v.Seats[i]
		for j := range s.Command.Cards {
			commanderOwner[s.Command.Cards[j].InstanceID] = s.ID
		}
	}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.IsCommander {
			commanderOwner[c.InstanceID] = c.Owner
		}
		st := t.Seats[c.Controller]
		if st == nil || !isCreature(c) {
			continue
		}
		p := combatPower(c)
		if p <= 0 {
			continue
		}
		st.Power += p
		if evasive(c) {
			st.EvasivePower += p
		}
	}
	for i := range v.Seats {
		victim := &v.Seats[i]
		if t.Seats[victim.ID] == nil {
			continue
		}
		for id, n := range victim.CommanderDamage {
			src := t.Seats[commanderOwner[id]]
			if src != nil && src.ID != victim.ID && !mates(src.ID, victim.ID) && n > src.CommanderDamage {
				src.CommanderDamage = n
			}
		}
	}
	for _, s := range t.Seats {
		minLife := 0
		for _, o := range t.Seats {
			if o.ID != s.ID && !mates(o.ID, s.ID) && (minLife == 0 || max(o.Life, 1) < minLife) {
				minLife = max(o.Life, 1)
			}
		}
		if s.Power > 0 && minLife > 0 {
			s.Clock = (minLife + s.Power - 1) / s.Power
		}
		s.Score = s.Board +
			tw.Hand*float64(s.Hand) +
			tw.Power*float64(s.Power) +
			tw.Evasive*float64(s.EvasivePower) +
			tw.CommanderDamage*float64(s.CommanderDamage) +
			tw.Life*float64(max(s.Life, 0))
		// star.go (ADR 0252 §6): at a Star table an enemy's threat counts
		// StarEnemyWeight times for the bot, an ally's less.
		if e := evals[s.ID]; e != nil && e.StarWeight > 0 {
			s.Score *= e.StarWeight
		}
	}
	for _, s := range t.sorted() {
		if s.ID != me && !mates(s.ID, me) {
			t.Ranked = append(t.Ranked, s)
		}
	}
	sort.SliceStable(t.Ranked, func(i, j int) bool { return t.Ranked[i].Score > t.Ranked[j].Score })
	return t
}

// evasive reports whether a creature's power gets past ordinary
// blockers: an evasion keyword, or a "can't be blocked" restriction.
func evasive(c *protocol.CardView) bool {
	for _, kw := range evasiveKeywords {
		if hasKeyword(c, kw) {
			return true
		}
	}
	return hasRestriction(c, "cant_be_blocked")
}
