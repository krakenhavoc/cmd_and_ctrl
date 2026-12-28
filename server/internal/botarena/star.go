package botarena

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// star.go — arena runs at a Star table (ADR 0252, #8524, Config.Star).
//
// Five seats, added in position order, so position p's enemies are
// positions p+2 and p+3 (mod 5) and its allies p+1 and p+4. Order
// rotates the five specs round the table, so over five games each sits
// in each chair. The Summary's Star tally reports how the games ended
// (a Star win, last standing, an effect, none) and what the seats aimed
// at their enemies against their allies.

// StarSeats is the Star table's five seats.
const StarSeats = game.StarSeats

// setStar applies Config.Star to a new game before any seat is added:
// the option raises the seat cap to five. Off changes nothing.
func setStar(g *game.Game, on bool) error {
	if !on {
		return nil
	}
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Star: &on}); err != nil {
		return fmt.Errorf("botarena: star: %w", err)
	}
	return nil
}

// starEnemyPosition reports whether position d is one of position a's
// enemies at a five-seat Star table.
func starEnemyPosition(a, d int) bool {
	e := game.StarEnemySeats(a)
	return d == e[0] || d == e[1]
}

// StarFire is what one game's seats aimed at their enemies and at their
// allies, summed over Config.Pressure's record.
type StarFire struct {
	EnemyAttacks int `json:"enemy_attacks"`
	AllyAttacks  int `json:"ally_attacks"`
	EnemyRemoved int `json:"enemy_removed"`
	AllyRemoved  int `json:"ally_removed"`
}

// StarFireOf sums r's Pressure record by enemy and ally. Zero when the
// game recorded no pressure or did not seat five.
func StarFireOf(r GameResult) StarFire {
	var f StarFire
	if r.Pressure == nil || len(r.Seats) != StarSeats {
		return f
	}
	sum := func(m [][]int, enemy bool) int {
		n := 0
		for a := range m {
			for d := range m[a] {
				if a != d && starEnemyPosition(a, d) == enemy {
					n += m[a][d]
				}
			}
		}
		return n
	}
	for _, t := range r.Pressure.Turns {
		f.EnemyAttacks += sum(t.Attacks, true)
		f.AllyAttacks += sum(t.Attacks, false)
		f.EnemyRemoved += sum(t.Removed, true)
		f.AllyRemoved += sum(t.Removed, false)
	}
	return f
}

// StarSummary is a Star run's tally.
type StarSummary struct {
	Games int `json:"games"`
	// ByCause counts the games by how they ended: the outcome's cause
	// (game.OutcomeCauseStarEnemiesOut, last_standing, effect, ...), or
	// "none" for a game the arena stopped (turn budget, wall, stall).
	ByCause map[string]int `json:"by_cause"`
	Fire    StarFire       `json:"fire"`
}

// add folds one game into s, allocating it on first use.
func (s *StarSummary) add(r GameResult) *StarSummary {
	if s == nil {
		s = &StarSummary{ByCause: map[string]int{}}
	}
	s.Games++
	cause := r.Cause
	if cause == "" {
		cause = "none"
	}
	s.ByCause[cause]++
	f := StarFireOf(r)
	s.Fire.EnemyAttacks += f.EnemyAttacks
	s.Fire.AllyAttacks += f.AllyAttacks
	s.Fire.EnemyRemoved += f.EnemyRemoved
	s.Fire.AllyRemoved += f.AllyRemoved
	return s
}
