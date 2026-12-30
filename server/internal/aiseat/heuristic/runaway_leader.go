package heuristic

// runaway_leader.go is Config.RunawayLeaderFocus (#9057): the table
// leaves the seat that is winning alone. In focus1's pressure setup a
// seat 15 or more ahead lost 0.95 life a turn against 2.34 for the
// others and won 53%, because the seats behind it traded 2 or 3 damage
// among themselves at threat x0.46-0.80 while the leader's blockers made
// attacking it a bad trade.
//
// With the switch on, when one opponent's Score leads every other live
// seat's, the bot's own included, by runawayLeaderLead or more (the
// issue's ">= 15" row), an ordinary attack's damage at any other
// opponent is worth
// runawayTrailerScale of what threatDamageScale makes it. The bot then
// holds its creatures home or points them at the leader rather than
// at a seat that is losing too. A kill is not scaled (the lethal checks
// don't read threatDamageScale), and the leader's own price is
// unchanged.
//
// Off by default: whether a trailing seat should stop hitting the other
// trailing seats is the owner's call on #9057.

const (
	// runawayLeaderLead is how far the leader's Score must lead every
	// other seat's (TableThreat.Margin).
	runawayLeaderLead = 15.0
	// runawayTrailerScale is the share of its price an attack at a seat
	// that isn't the runaway leader keeps.
	runawayTrailerScale = 0.5
)

// runawayLeader is the opponent whose Score leads every other live
// seat's by runawayLeaderLead or more, or "" when there is none, the bot
// leads, or fewer than three seats are alive.
func (st *state) runawayLeader() string {
	t := st.table()
	l := t.Leader()
	if l == nil || l.ID == st.me || len(t.Ranked) < 2 || t.Margin(l.ID) < runawayLeaderLead {
		return ""
	}
	return l.ID
}
