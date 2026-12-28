package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// star.go — the bot at a Star table (ADR 0252 §6, #8524,
// Config.StarAware).
//
// Five players; each player's enemies are the two not seated next to
// them, fixed by the starting seats, and a player wins once both of
// their enemies have left the game (PlayerView.star_enemies). Every
// other player is still an opponent (Star is not a team game), so the
// bot keeps its free-for-all rules and only changes whom it weighs:
//
//   - its two enemies are its targets: their strength counts
//     StarEnemyWeight times in ScoreEval and their threat the same in
//     the opponent ranking, so the focus of its attacks and removal is an
//     enemy whenever one is in the game. The threat model is fixed by the
//     seats, not by who leads the table.
//   - its two allies are allies of convenience: taking one out wins the
//     bot nothing, so their strength and threat count StarAllyWeight.
//   - except an ally one elimination from winning: an ally whose own
//     first enemy is already out ends the bot's game if it takes out the
//     second, so it counts StarRacingAllyWeight.
//   - the opponent ranking (threat.go) puts the enemies and a racing
//     ally above every other ally, whatever their boards, so the focus
//     is an enemy whenever one is in the game.
//
// Everything here reads protocol.GameView; nothing imports
// internal/game (AGENTS.md §5).

const (
	// StarEnemyWeight is how much an enemy's strength and threat count:
	// the bot wins only by their departure.
	StarEnemyWeight = 2.0
	// StarAllyWeight is how much an ally's count: an opponent whose
	// departure wins the bot nothing.
	StarAllyWeight = 0.5
	// StarRacingAllyWeight is an ally's weight once one of the ally's own
	// enemies is out: it is one departure from ending the bot's game.
	StarRacingAllyWeight = 1.5
)

// starWeights is how much each other player counts for `me` at a Star
// table (nil elsewhere, or when the bot's seat lists no enemies).
func starWeights(v *protocol.GameView, me string) map[string]float64 {
	mi := seatIndex(v, me)
	if mi < 0 || len(v.Seats[mi].StarEnemies) == 0 {
		return nil
	}
	out := map[string]bool{}
	for i := range v.Seats {
		out[v.Seats[i].ID] = v.Seats[i].Eliminated
	}
	enemy := map[string]bool{}
	for _, id := range v.Seats[mi].StarEnemies {
		enemy[id] = true
	}
	w := make(map[string]float64, len(v.Seats))
	for i := range v.Seats {
		s := &v.Seats[i]
		if s.ID == me {
			continue
		}
		if enemy[s.ID] {
			w[s.ID] = StarEnemyWeight
			continue
		}
		w[s.ID] = StarAllyWeight
		for _, e := range s.StarEnemies {
			if out[e] {
				w[s.ID] = StarRacingAllyWeight
				break
			}
		}
	}
	return w
}

// withStarWeights is evals with each other player's entry copied and
// given its Star weight (the map and the bot's own entry are shared with
// the caller's).
func withStarWeights(evals map[string]*SeatEval, v *protocol.GameView, me string) map[string]*SeatEval {
	w := starWeights(v, me)
	if w == nil {
		return evals
	}
	res := make(map[string]*SeatEval, len(evals))
	for id, e := range evals {
		if x, ok := w[id]; ok && e != nil {
			cp := *e
			cp.StarWeight = x
			e = &cp
		}
		res[id] = e
	}
	return res
}

// starAllyOfConvenience reports whether e is an ally at a Star table
// that is not about to win: the opponents the ranking puts last.
func starAllyOfConvenience(e *SeatEval) bool {
	return e != nil && e.StarWeight > 0 && e.StarWeight < 1
}
