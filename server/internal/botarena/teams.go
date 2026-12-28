package botarena

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// teams.go — Two-Headed Giant tables in the arena (#8521, ADR 0248).
//
// ADR 0248 seats a 2HG table by seat: seats 0 and 1 are team 1, seats 2
// and 3 team 2. The arena adds players in position order, so a
// position's team is position/2 + 1. TeamOrder rotates whole teams
// instead of single chairs, so the two specs a run seats as a team stay
// teammates in every game: a head to head of a switch is then two seats
// with it against two without, as the bot-change process asks, and each
// pair plays both sides of the table and both chairs within its team.
//
// TeamFire is the measurement a team-aware bot owes: what one team's
// seats aimed at each other, off Config.Pressure's per-turn record.
// Attacks at a teammate (or at a planeswalker or battle of theirs) and
// removal of a teammate's permanents are the bot's own choices and must
// be 0; Damage and LifeLoss also count a symmetric effect (a Pestilence,
// "each player loses 1"), which a team-aware bot may still choose when it
// pays.

// TwoHeadedGiantSeats is the table size a Two-Headed Giant game needs
// (CR 810.1: two teams of two players each).
const TwoHeadedGiantSeats = game.TwoHeadedGiantSeats

// TeamOfPosition is position p's team at a Two-Headed Giant table, 1 or
// 2 (ADR 0248's seating).
func TeamOfPosition(p int) int { return p/2 + 1 }

// TeamOfPositionAt is position p's team at a team table of `seats`
// seats: TeamOfPosition at four, and at an Emperor table's six (ADR
// 0250) p/3 + 1.
func TeamOfPositionAt(p, seats int) int {
	if seats == EmperorSeats {
		return p/game.EmperorTeamSize + 1
	}
	return TeamOfPosition(p)
}

// EmperorSeats is the table size an Emperor game needs (CR 809.1: two
// teams of three).
const EmperorSeats = game.EmperorSeats

// EmperorTeamOrder is TeamOrder for an Emperor run (ADR 0250): cfg.Seats
// [0..2] are always one team and [3..5] the other. Over six games each
// team sits on each side three times, and each spec of a team takes the
// middle chair, the emperor's, once on each side. Without rotate it is
// the identity.
func EmperorTeamOrder(game int, rotate bool) []int {
	return EmperorTeamOrderOf(game, rotate, defaultEmperorTeamSize, 2)
}

// defaultEmperorTeamSize is CR 809.1's team size.
const defaultEmperorTeamSize = game.EmperorTeamSize

// EmperorTeamOrderOf is EmperorTeamOrder for any layout (CR 809.6, ADR
// 0250 §12): cfg.Seats is dealt to `teams` teams in runs of `size`, and
// each run stays one team. Game i turns the teams i%teams places round
// the table and each team's chairs (i/teams)%size places, so over
// size×teams games every team sits in every place and every spec takes
// its team's emperor chair once in each. For three and two it is
// EmperorTeamOrder's six-game cycle exactly.
func EmperorTeamOrderOf(game int, rotate bool, size, teams int) []int {
	n := size * teams
	out := make([]int, 0, n)
	if !rotate {
		for k := 0; k < n; k++ {
			out = append(out, k)
		}
		return out
	}
	period := n
	g := ((game % period) + period) % period
	teamShift := g % teams
	chairShift := (g / teams) % size
	for t := 0; t < teams; t++ {
		src := (t + teamShift) % teams
		for c := 0; c < size; c++ {
			out = append(out, src*size+(c+chairShift)%size)
		}
	}
	return out
}

// EmperorChairCounts is ChairCounts for an Emperor run's EmperorTeamOrder.
func EmperorChairCounts(games int, rotate bool) [][]int {
	return EmperorChairCountsOf(games, rotate, defaultEmperorTeamSize, 2)
}

// EmperorChairCountsOf is EmperorChairCounts for any layout.
func EmperorChairCountsOf(games int, rotate bool, size, teams int) [][]int {
	if games <= 0 {
		return nil
	}
	n := size * teams
	out := make([][]int, n)
	for k := range out {
		out[k] = make([]int, n)
	}
	for i := 0; i < games; i++ {
		for pos, k := range EmperorTeamOrderOf(i, rotate, size, teams) {
			out[k][pos]++
		}
	}
	return out
}

// emperorSettings is the layout half of an Emperor run's table settings.
func (c Config) emperorSettings() game.TableSettings {
	return game.TableSettings{Emperor: c.Emperor, EmperorTeamSize: c.EmperorTeamSize, EmperorTeams: c.EmperorTeams}
}

// teamOfResult is position p's team in r: by its Emperor team size when
// it has one (ADR 0250 §12), else TeamOfPositionAt.
func teamOfResult(r GameResult, p int) int {
	if r.TeamSize > 0 {
		return p/r.TeamSize + 1
	}
	return TeamOfPositionAt(p, len(r.Seats))
}

// TeamOrder is the seating for game i of a Two-Headed Giant run: like
// Order, TeamOrder(i, rotate)[p] is the spec in chair p, but cfg.Seats[0]
// and [1] are always one team and [2] and [3] the other. Over four games
// each team sits on each side once with each chair order. Without rotate
// it is the identity.
func TeamOrder(game int, rotate bool) []int {
	out := []int{0, 1, 2, 3}
	if !rotate {
		return out
	}
	g := ((game % 4) + 4) % 4
	if g&1 == 1 { // the teams change sides
		out = []int{2, 3, 0, 1}
	}
	if g&2 == 2 { // the teammates change chairs
		out[0], out[1], out[2], out[3] = out[1], out[0], out[3], out[2]
	}
	return out
}

// TeamFire is the harm one game's teammates aimed at each other, summed
// over both teams and every turn of Config.Pressure's record.
type TeamFire struct {
	Attacks  int `json:"attacks"`
	Damage   int `json:"damage"`
	LifeLoss int `json:"life_loss"`
	Removed  int `json:"removed"`
	// RemovedTargeted is the part of Removed that a teammate's spell or
	// ability had targeted (PressureTurn.RemovedTargeted): removal aimed
	// at a teammate's permanent, which a team-aware bot owes 0 of. The
	// rest of Removed is sweepers, edicts and other effects that reach a
	// teammate's board with the table's.
	RemovedTargeted int `json:"removed_targeted"`
}

// Any reports whether a teammate chose to harm a teammate: an attack or
// a removal. Damage and life loss may be a symmetric effect's.
func (f TeamFire) Any() bool { return f.Attacks > 0 || f.Removed > 0 }

// TeamFireOf sums r's Pressure record between teammates. Zero when the
// game recorded no pressure.
func TeamFireOf(r GameResult) TeamFire {
	var f TeamFire
	if r.Pressure == nil {
		return f
	}
	mate := func(a, b int) bool { return a != b && teamOfResult(r, a) == teamOfResult(r, b) }
	sum := func(m [][]int) int {
		n := 0
		for a := range m {
			for d := range m[a] {
				if mate(a, d) {
					n += m[a][d]
				}
			}
		}
		return n
	}
	for _, t := range r.Pressure.Turns {
		f.Attacks += sum(t.Attacks)
		f.Damage += sum(t.Damage)
		f.LifeLoss += sum(t.LifeLoss)
		f.Removed += sum(t.Removed)
		f.RemovedTargeted += sum(t.RemovedTargeted)
	}
	return f
}

// TeamWinner is the team that won r, 1 or 2, or 0 for none: every
// winning position is on one team.
func TeamWinner(r GameResult) int {
	ws := r.Winners
	if r.Winner >= 0 {
		ws = []int{r.Winner}
	}
	team := 0
	for _, w := range ws {
		t := teamOfResult(r, w)
		if team != 0 && t != team {
			return 0
		}
		team = t
	}
	return team
}

// teamLabel is team's spec labels joined with " + ", in position order:
// every member, not only the survivors. At an Emperor table a general who
// loses leaves alone (CR 809.5b), so the winners alone named one team
// under several labels (#9048).
func teamLabel(r GameResult, team int) string {
	var names []string
	for p := range len(r.Seats) {
		if teamOfResult(r, p) != team {
			continue
		}
		for _, s := range r.Seats {
			if s.Position == p {
				names = append(names, s.Spec.Label())
			}
		}
	}
	return strings.Join(names, " + ")
}

// TeamSummary is a Two-Headed Giant run's team tally.
type TeamSummary struct {
	Games int `json:"games"`
	// Wins is keyed by the winning team's spec labels joined with " + "
	// (teamLabel, every member), which stay one team under TeamOrder;
	// NoWinner counts the games no team won.
	Wins     map[string]int `json:"wins"`
	NoWinner int            `json:"no_winner"`
	// Fire sums every game's TeamFire; FireGames counts the games where
	// a teammate attacked or removed a teammate's permanent.
	Fire      TeamFire `json:"fire"`
	FireGames int      `json:"fire_games"`
}

// add folds one game into t, allocating it on first use.
func (t *TeamSummary) add(r GameResult) *TeamSummary {
	if t == nil {
		t = &TeamSummary{Wins: map[string]int{}}
	}
	t.Games++
	if w := TeamWinner(r); w == 0 {
		t.NoWinner++
	} else {
		t.Wins[teamLabel(r, w)]++
	}
	f := TeamFireOf(r)
	t.Fire.Attacks += f.Attacks
	t.Fire.Damage += f.Damage
	t.Fire.LifeLoss += f.LifeLoss
	t.Fire.Removed += f.Removed
	t.Fire.RemovedTargeted += f.RemovedTargeted
	if f.Any() {
		t.FireGames++
	}
	return t
}

// TeamChairCounts is ChairCounts for a Two-Headed Giant run's TeamOrder.
func TeamChairCounts(games int, rotate bool) [][]int {
	if games <= 0 {
		return nil
	}
	out := make([][]int, TwoHeadedGiantSeats)
	for k := range out {
		out[k] = make([]int, TwoHeadedGiantSeats)
	}
	for i := 0; i < games; i++ {
		for pos, k := range TeamOrder(i, rotate) {
			out[k][pos]++
		}
	}
	return out
}
