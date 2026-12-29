package game

import (
	"errors"

	"github.com/google/uuid"
)

// team.go is the team seam (ADR 0248): the Two-Headed Giant table option
// (CR 810) and the shared life total and poison counters it gives a team.
// Emperor (#8523) and Archenemy (ADR 0231 slice 2b, #10028) reuse it.
//
// The rules, from the pinned text (CR 2026-09-25):
//
//	102.3   In a multiplayer game between teams, a player's teammates are
//	        the other players on their team, and the player's opponents
//	        are all players not on their team.
//	103.4a  In a Two-Headed Giant game, each team's starting life total
//	        is 30.
//	810.1   Two-Headed Giant games are played with two teams of two
//	        players each.
//	810.4   Each team has a shared life total, which starts at 30 life.
//	810.8a  Players win and lose the game only as a team.
//	810.8b  If a player concedes, their team leaves the game immediately.
//	810.8c  A team at 0 or less life loses (704.6a).
//	810.8d  A team with fifteen or more poison counters loses (704.6b).
//	810.9   Damage, loss of life, and gaining life happen to each player
//	        individually. The result is applied to the team's shared
//	        life total.
//	810.9a  An individual player's life total is the team's.
//	810.10  Poison counters are given to each player individually and
//	        shared by the team; 810.10a reads a player's count as the
//	        team's.
//
// # One number, written on both seats
//
// Every teammate's Player.Life (and poison) always equals the team's
// total, so each of the engine's many readers of p.Life already reads
// CR 810.9a's answer. The engine keeps writing a change to the one player
// it happened to (CR 810.9), and syncTeamTotalsLocked folds it in: the
// team's new total is its last synced total plus the sum of every
// member's change since, and that total is written back to each member.
// Two teammates who each lost 3 since the last sync leave the team 6
// lower; a sync with nothing new changes nothing. Team is plain data, so
// the closure ratchet does not move.

// TeamPoisonLethal is CR 704.6b / 810.8d's fifteen poison counters.
const TeamPoisonLethal = 15

// TwoHeadedGiantLife is CR 103.4a / 810.4's thirty life.
const TwoHeadedGiantLife = 30

// TwoHeadedGiantSeats is CR 810.1's two teams of two.
const TwoHeadedGiantSeats = 4

// SettingTwoHeadedGiant is the settings key for TableSettings.TwoHeadedGiant.
const SettingTwoHeadedGiant = "two_headed_giant"

var (
	// ErrTwoHeadedGiantLocked refuses a TwoHeadedGiant change after Start.
	ErrTwoHeadedGiantLocked = errors.New("game: two-headed giant can't change once the game has started")
	// ErrTwoHeadedGiantSeats refuses Start unless exactly four seats are
	// filled (CR 810.1).
	ErrTwoHeadedGiantSeats = errors.New("game: two-headed giant needs exactly four players, two teams of two")
	// ErrTwoHeadedGiantArchenemy refuses Two-Headed Giant with Archenemy:
	// they seat the table in two different ways.
	ErrTwoHeadedGiantArchenemy = errors.New("game: two-headed giant can't be played with archenemy")
	// ErrTwoHeadedGiantFormat refuses Two-Headed Giant in a format that
	// seats two.
	ErrTwoHeadedGiantFormat = errors.New("game: two-headed giant needs a multiplayer format")
	// ErrTwoHeadedGiantNotOffered is the lobby's refusal while the option
	// is built in the engine but not yet offered (ADR 0248 §7): shared
	// team turns and the client land first.
	ErrTwoHeadedGiantNotOffered = errors.New("game: two-headed giant is not offered on this server yet")
)

// TurnsOnTwoHeadedGiant reports whether the patch asks for the option on.
func (p SettingsPatch) TurnsOnTwoHeadedGiant() bool {
	return p.TwoHeadedGiant != nil && *p.TwoHeadedGiant
}

// TeamTotals is one team's shared totals as of the last sync (ADR 0248
// §3): the base the next sync adds its members' changes to. The members'
// own fields carry the same numbers between syncs.
type TeamTotals struct {
	// ID is the team, 1 or 2: Player.Team of its members.
	ID int `json:"id"`
	// Life is the shared life total (CR 810.4).
	Life int `json:"life"`
	// Poison is the shared poison count (CR 810.10).
	Poison int `json:"poison,omitempty"`
}

// teamOfSeat is the team a seat is on at a Two-Headed Giant table (ADR
// 0248 §2): seats 0 and 1 are team 1, seats 2 and 3 team 2, so teammates
// sit together (CR 805.1, 810.3).
func teamOfSeat(seat int) int { return seat/2 + 1 }

// teamsInPlayLocked reports whether this game has teams: a Two-Headed
// Giant table (ADR 0248), an Emperor table (ADR 0250) or an Archenemy
// table (ADR 0231 slice 2b).
//
// Caller must hold g.mu.
func (g *Game) teamsInPlayLocked() bool {
	return g.sharedTeamLocked() || g.emperorInPlayLocked() || g.archenemyTeamsInPlayLocked()
}

// Archenemy teams (ADR 0231 slice 2b, #10028; owner answer Q4(b)). The
// archenemy is team ArchenemyTeamID, alone, and every other player is on
// ArchenemyOpponentsTeamID, so the archenemy is a team member's only
// opponent (CR 102.3). The teams share no life, poison or turns (ADR 0231
// §6), and each player loses alone (CR 800.4a): the team leaves only when
// its last member does. So the game ends when the archenemy loses (the
// team wins, CR 104.2c) or when every team member has lost.
const (
	ArchenemyTeamID          = 1
	ArchenemyOpponentsTeamID = 2
)

// archenemyTeamsInPlayLocked reports whether this is an Archenemy game
// under way: the option is on and Start has seated the teams.
//
// Caller must hold g.mu.
func (g *Game) archenemyTeamsInPlayLocked() bool {
	return g.Settings.Archenemy != 0 && g.State != StateLobby
}

// sharedTeamLocked reports whether this game's teams share a life total,
// poison counters and turns (Two-Headed Giant, CR 810.2, 810.4, 810.10;
// ADR 0248). Emperor teams have teams but share none of these (CR 809.7,
// ADR 0250 §2), so every shared-team rule asks this, not teamsInPlay.
//
// Caller must hold g.mu.
func (g *Game) sharedTeamLocked() bool { return len(g.Teams) > 0 }

// TeamsInPlay reports whether this game has teams (ADR 0248, ADR 0250).
// Caller must hold g.mu (read or write).
func (g *Game) TeamsInPlay() bool { return g.teamsInPlayLocked() }

// SharesTeamTurns reports whether the teams share life, poison and turns
// (Two-Headed Giant; CR 805, 810). False at an Emperor table, whose
// players take their own turns (CR 809.4). Caller must hold g.mu (read
// or write).
func (g *Game) SharesTeamTurns() bool { return g.sharedTeamLocked() }

// DefendsWith reports whether `seat` may block for `defender`: it is the
// defending player or, under shared team turns, that player's teammate
// (CR 805.10d). At an Emperor table only the attacked player blocks (CR
// 802.4a). Caller must hold g.mu (read or write).
func (g *Game) DefendsWith(defender, seat uuid.UUID) bool {
	if defender == uuid.Nil {
		return false
	}
	return defender == seat || (g.sharedTeamLocked() && g.AreTeammates(defender, seat))
}

// AreTeammates reports whether a and b are different players on the same
// team (CR 102.3). Always false at a table without teams. Caller must
// hold g.mu (read or write).
func (g *Game) AreTeammates(a, b uuid.UUID) bool {
	if a == b || !g.teamsInPlayLocked() {
		return false
	}
	pa, pb := g.playerByIDLocked(a), g.playerByIDLocked(b)
	return pa != nil && pb != nil && pa.Team != 0 && pa.Team == pb.Team
}

// IsOpponent is CR 102.3: b is a's opponent when b is another player who
// is not on a's team. At a free-for-all table every other player is an
// opponent. It reads seats, not who is still in the game. Caller must
// hold g.mu (read or write).
func (g *Game) IsOpponent(a, b uuid.UUID) bool {
	return a != b && !g.AreTeammates(a, b)
}

// opponentsOrNoGame is IsOpponent for a reader that may hold no game (the
// exported CanBeTargetedBy asks through a nil one): without teams to read,
// every other player is an opponent.
func opponentsOrNoGame(g *Game, a, b uuid.UUID) bool {
	if g == nil {
		return a != b
	}
	return g.IsOpponent(a, b)
}

// TeammatesLocked are p's teammates in seat order, those who have left
// included; nil at a table without teams.
//
// Caller must hold g.mu.
func (g *Game) TeammatesLocked(p *Player) []*Player {
	if p == nil || p.Team == 0 || !g.teamsInPlayLocked() {
		return nil
	}
	var out []*Player
	for _, q := range g.Seats {
		if q != nil && q != p && q.Team == p.Team {
			out = append(out, q)
		}
	}
	return out
}

// sharedTeammatesLocked is TeammatesLocked under shared team rules (Two-
// Headed Giant), and nil at an Emperor table: there one player's "can't
// lose", "can't win" and turn are their own (CR 809.5, 809.7; ADR 0250).
//
// Caller must hold g.mu.
func (g *Game) sharedTeammatesLocked(p *Player) []*Player {
	if !g.sharedTeamLocked() {
		return nil
	}
	return g.TeammatesLocked(p)
}

// teamMembersLocked is every seat on team `team`, in seat order.
//
// Caller must hold g.mu.
func (g *Game) teamMembersLocked(team int) []*Player {
	var out []*Player
	for _, q := range g.Seats {
		if q != nil && q.Team == team {
			out = append(out, q)
		}
	}
	return out
}

// PrimaryPlayerLocked is the team's primary player (CR 805.2): ADR 0248
// §2 takes the team's first seat. uuid.Nil for no such team.
//
// Caller must hold g.mu.
func (g *Game) PrimaryPlayerLocked(team int) uuid.UUID {
	for _, q := range g.Seats {
		if q != nil && q.Team == team {
			return q.ID
		}
	}
	return uuid.Nil
}

// assignTeamsLocked seats the teams as a Two-Headed Giant, Emperor or
// Archenemy game starts, and clears them at any other table. Start has already refused a table of the
// wrong size.
//
// Caller must hold g.mu.
func (g *Game) assignTeamsLocked() {
	g.Teams = nil
	for i, p := range g.Seats {
		if p == nil {
			continue
		}
		p.Team = 0
		switch {
		case g.Settings.TwoHeadedGiant:
			p.Team = teamOfSeat(i)
		case g.Settings.Emperor:
			// ADR 0250 §2: three seats a team (or the table's larger
			// teams, §12), the emperor in the middle.
			p.Team = g.Settings.emperorTeamOfSeat(i)
		case g.Settings.Archenemy != 0:
			// ADR 0231 slice 2b: the archenemy against one team of
			// everyone else. Start has picked the archenemy already.
			p.Team = ArchenemyOpponentsTeamID
			if p.Archenemy {
				p.Team = ArchenemyTeamID
			}
		}
	}
	if !g.Settings.TwoHeadedGiant {
		return
	}
	for id := 1; id <= TwoHeadedGiantSeats/2; id++ {
		g.Teams = append(g.Teams, TeamTotals{ID: id})
	}
}

// checkTwoHeadedGiantStartLocked is the Start check: four seats (CR
// 810.1), and not with Archenemy.
//
// Caller must hold g.mu.
func (g *Game) checkTwoHeadedGiantStartLocked() error {
	if !g.Settings.TwoHeadedGiant {
		return nil
	}
	if g.Settings.Archenemy != 0 {
		return ErrTwoHeadedGiantArchenemy
	}
	n := 0
	for _, p := range g.Seats {
		if p != nil {
			n++
		}
	}
	if n != TwoHeadedGiantSeats || len(g.Seats) != TwoHeadedGiantSeats {
		return ErrTwoHeadedGiantSeats
	}
	return nil
}

// EffectiveStartingLife is what a player starts at with these settings
// (CR 103.4): StartingLife, or at a Two-Headed Giant table CR 103.4a's 30
// until the host sets a number (ADR 0248 §3). A StartingLife that isn't
// the format's own can only be the host's; one that is counts only with
// StartingLifeChosen.
func (s TableSettings) EffectiveStartingLife() int {
	if s.TwoHeadedGiant && !s.StartingLifeChosen &&
		(s.StartingLife <= 0 || s.StartingLife == s.FormatSpec().StartingLife) {
		return TwoHeadedGiantLife
	}
	return s.StartingLife
}

// withStartingLife is s with the host's starting life n. At a Two-Headed
// Giant table 30 is stored as the format's own number, not chosen, which
// is what turning the option off goes back to; choosing the format's own
// number is recorded, so the teams start there.
func (s TableSettings) withStartingLife(n int, chosen bool) TableSettings {
	s.StartingLife, s.StartingLifeChosen = n, false
	if own := s.FormatSpec().StartingLife; s.TwoHeadedGiant {
		if n == TwoHeadedGiantLife {
			s.StartingLife = own
		}
		s.StartingLifeChosen = n == own && chosen
	}
	return s
}

// checkSeatingOptions refuses a change to a Two-Headed Giant table that
// could never start: a format that seats two (CR 810.1), or a second
// option that seats the table its own way (CR 800.2). A table saved with
// such a pair keeps it, so its other settings still change and the pair
// can be undone.
func checkSeatingOptions(old, next TableSettings) error {
	twoSeats := func(s TableSettings) bool {
		return s.TwoHeadedGiant && s.FormatSpec().MaxSeats < TwoHeadedGiantSeats
	}
	switch {
	case twoSeats(next) && !twoSeats(old):
		return ErrTwoHeadedGiantFormat
	case next.TwoHeadedGiant && next.Emperor && !(old.TwoHeadedGiant && old.Emperor):
		return ErrEmperorVariant
	case next.TwoHeadedGiant && next.Star && !(old.TwoHeadedGiant && old.Star):
		return ErrStarVariant
	}
	return nil
}

// setUpTeamLifeLocked gives each team its starting life and no poison, and
// writes it on every member (CR 103.4a, 810.4). beginPregameLocked runs it
// after each seat's own starting life, so it also runs on a restart (CR
// 727) and a new game of a match.
//
// Caller must hold g.mu.
func (g *Game) setUpTeamLifeLocked() {
	life := g.Settings.EffectiveStartingLife()
	for i := range g.Teams {
		t := &g.Teams[i]
		t.Life, t.Poison = life, 0
		for _, p := range g.teamMembersLocked(t.ID) {
			p.Life = life
			p.StartingLife = life
			p.Poison = 0
			if p.Counters != nil {
				delete(p.Counters, CounterPoison)
			}
		}
	}
}

// playerPoisonLocked is p's own poison count: the Counters map, or the
// legacy field when it reads higher (sbaLossCauseLocked's rule).
func playerPoisonLocked(p *Player) int {
	n := 0
	if p.Counters != nil {
		n = p.Counters[CounterPoison]
	}
	if n < p.Poison {
		n = p.Poison
	}
	return n
}

// setPlayerPoisonLocked writes n into both of p's poison fields.
func setPlayerPoisonLocked(p *Player, n int) {
	if n <= 0 {
		n = 0
		if p.Counters != nil {
			delete(p.Counters, CounterPoison)
		}
	} else {
		if p.Counters == nil {
			p.Counters = map[string]int{}
		}
		p.Counters[CounterPoison] = n
	}
	p.Poison = n
}

// syncTeamTotalsLocked folds each member's life and poison change since
// the last sync into the team's shared totals and writes them back to
// every member (CR 810.9, 810.10; ADR 0248 §3). A teammate's change is
// recorded in their own LifeHistory, so the log shows what moved.
// Reports whether anything changed. A no-op at a table without teams.
//
// Every life change runs it (damage_tail.go, life_tail.go), every player
// counter placement, and the state-based-action loop before it reads a
// life total, which catches a write made anywhere else.
//
// Caller must hold g.mu.
func (g *Game) syncTeamTotalsLocked() bool {
	if !g.teamsInPlayLocked() {
		return false
	}
	changed := false
	for i := range g.Teams {
		t := &g.Teams[i]
		members := g.teamMembersLocked(t.ID)
		life, poison := t.Life, t.Poison
		for _, p := range members {
			life += p.Life - t.Life
			poison += playerPoisonLocked(p) - t.Poison
		}
		if poison < 0 {
			poison = 0
		}
		if life != t.Life || poison != t.Poison {
			changed = true
		}
		t.Life, t.Poison = life, poison
		for _, p := range members {
			if p.Life != life {
				p.ChangeLife(life - p.Life)
				changed = true
			}
			if playerPoisonLocked(p) != poison {
				setPlayerPoisonLocked(p, poison)
				changed = true
			}
		}
	}
	if changed {
		g.invalidateLayersForLifeChangeLocked()
	}
	return changed
}

// poisonLethalLocked is the poison count that loses p the game: CR
// 704.5c's ten, or at a Two-Headed Giant table CR 704.6b's fifteen for
// the team (704.5c is ignored there).
//
// Caller must hold g.mu.
func (g *Game) poisonLethalLocked(p *Player) int {
	if p != nil && p.Team != 0 && g.sharedTeamLocked() {
		return TeamPoisonLethal
	}
	return PoisonLethal
}

// poisonLossAtLocked is the poison count p loses the game at right now:
// poisonLethalLocked's, plus every Poison Tolerance they control.
//
// Caller must hold g.mu.
func (g *Game) poisonLossAtLocked(p *Player) int {
	return g.poisonLethalLocked(p) + g.poisonToleranceLocked(p)
}

// teamLeavesWithLocked takes p's teammates out of the game with them (CR
// 810.8a: if either player on a team loses, the team loses; 810.8b: a
// concession takes the team out). The gate was read for the whole team
// before p left (canLoseLocked), so nothing is read again here.
//
// They leave with the cause LossTeam, never p's own (#9351): they did not
// concede, or draw from an empty library. Two exceptions: a teammate with
// a loss of their own in the same batch (both are at 0 life when the team
// is) keeps it, and an emperor's draw is a draw for their team (CR
// 809.5c).
//
// Caller must hold g.mu.
func (g *Game) teamLeavesWithLocked(p *Player, d departure) {
	// CR 809.5b (ADR 0250 §5): at an Emperor table the team loses only
	// when its emperor loses. A general who loses or concedes leaves
	// alone (CR 800.4a).
	if !g.sharedTeamLocked() && !g.IsEmperorLocked(p) {
		return
	}
	for _, q := range g.TeammatesLocked(p) {
		if q.Eliminated {
			continue
		}
		if own, ok := d.batch[q.ID]; ok {
			g.leaveGameAsLocked(q, departure{cause: own, source: d.source, batch: d.batch})
		} else if d.cause == LeftInADraw {
			g.leaveGameAsLocked(q, departure{cause: LeftInADraw, source: d.source})
		} else {
			g.leaveGameAsLocked(q, departure{cause: LossTeam, with: p.ID, batch: d.batch})
		}
	}
}

// survivingSidesLocked counts the sides still in the game: each team with
// a member left, and each teamless player left. At a free-for-all table
// it is survivingSeatsLocked.
//
// Caller must hold g.mu.
func (g *Game) survivingSidesLocked() int {
	if !g.teamsInPlayLocked() {
		return g.survivingSeatsLocked()
	}
	n := 0
	seen := map[int]bool{}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if p.Team == 0 {
			n++
			continue
		}
		if !seen[p.Team] {
			seen[p.Team] = true
			n++
		}
	}
	return n
}

// lastTeamStandingLocked ends the game when every player left is on one
// team. Every player on that team wins, "even if one or more of those
// players had previously lost that game" (CR 104.2c): a general who was
// out before their Emperor team won is a winner (#9350). Reports whether
// it did.
//
// Caller must hold g.mu.
func (g *Game) lastTeamStandingLocked() bool {
	if !g.teamsInPlayLocked() || g.survivingSidesLocked() != 1 {
		return false
	}
	team := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			team = p.Team
		}
	}
	if team == 0 {
		return false
	}
	g.endGameLocked(GameOutcome{Kind: OutcomeWin, Cause: OutcomeCauseLastStanding}.withWinners(g.teamMembersLocked(team)))
	return true
}

// gameGoesOnWithoutLocked reports whether the game goes on once p (and,
// at a team table, p's team) has left: more than one side is left. The
// departure that ends the game keeps the final board (ADR 0060 Decision
// 5), so leaveGameLocked strips objects only when this holds. At a
// free-for-all table it is survivingSeatsLocked() > 1, read after p has
// been marked out.
//
// Caller must hold g.mu.
func (g *Game) gameGoesOnWithoutLocked(p *Player) bool {
	// ADR 0252 §3: at a Star table the departure that completes a
	// player's pair of enemies ends the game.
	if g.starQualifiesLocked() {
		return false
	}
	if p == nil || p.Team == 0 || !g.teamsInPlayLocked() {
		return g.survivingSeatsLocked() > 1
	}
	if !g.sharedTeamLocked() && !g.IsEmperorLocked(p) {
		// An Emperor general leaves alone (CR 809.5b): their team is
		// still in the game, so count sides with p already out.
		return g.survivingSidesLocked() > 1
	}
	n := 0
	seen := map[int]bool{}
	for _, q := range g.Seats {
		if q == nil || q.Eliminated || q.Team == p.Team {
			continue
		}
		if q.Team == 0 {
			n++
		} else if !seen[q.Team] {
			seen[q.Team] = true
			n++
		}
	}
	return n > 1
}
