package botarena

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// pressure_report.go sums Config.Pressure's per-game records (#8030)
// into the per-seat table `boteval pressure` prints. One contestant is
// the WATCHED seat (with --rotate it sits in every chair in turn); every
// other seat is named by its place after the watched one in turn order.

// PressureRow is one seat role's totals, per game.
type PressureRow struct {
	Role string `json:"role"`
	// Seats is how many seat-games the row sums.
	Seats int `json:"seats"`
	// Per seat-game: attackers declared at it, life lost to damage from
	// opponents' sources, all life lost to opponents' sources, its
	// LifeLoss is life lost to opponents' sources other than by damage
	// (drains). Removed counts its permanents removed by opponents' effects, and the times opponents'
	// spells and abilities targeted it or its permanents.
	Attacks, Damage, LifeLoss, Removed, Targeted float64
	// Turns is the turns it was in the game; TableLeader the share of
	// them TableThreat ranked it first over the whole table; ThreatLeader
	// the share of (opponent, turn) pairs where it topped that
	// opponent's Weights.Threat (the seat leaderBoost and the attack focus
	// start from); PremiumLeader the share where it topped it ONLY
	// because of the life-lost premium (it would not without it).
	Turns         int
	TableLeader   float64
	ThreatLeader  float64
	PremiumLeader float64
	// Wins is the games it won.
	Wins int
}

// PressureBucket is the turns whose TableThreat leader led the second
// seat by a ratio in [Lo, Hi): how much of the table's harm that turn
// went at the leader, against the leader's part of the table's Score.
type PressureBucket struct {
	Lo, Hi float64
	Turns  int
	// ScoreShare is the leader's mean share of the live seats' Score;
	// HarmShare its share of the harm aimed that turn (attacks +
	// removals + targetings, each one unit) over the turns with any;
	// DamageShare its share of the opponent-dealt life loss.
	ScoreShare, HarmShare, DamageShare float64
	harmTurns, dmgTurns                int
}

// Dogpile is a round in which three or more seats attacked and every one
// of them attacked only one seat.
type Dogpile struct {
	Seed       uint64  `json:"seed"`
	Round      int     `json:"round"`
	Victim     string  `json:"victim"`
	Attackers  int     `json:"attackers"`
	Attacks    int     `json:"attacks"`
	Damage     int     `json:"damage"`
	Life       int     `json:"life"`
	ScoreShare float64 `json:"score_share"`
	Leader     bool    `json:"table_leader"`
}

// FewestCreatures is #10048's row: the rounds with all four seats alive
// in which exactly one seat held the fewest creatures at the round's
// first turn. It names that seat each round, so it reads an all-heuristic
// table, where no contestant is the weak seat throughout. Life lost is
// to opponents' sources (damage and drains), as the dogpile rounds count
// it.
type FewestCreatures struct {
	Rounds int `json:"rounds"`
	// Lost is the fewest-creature seat's life lost a round, OthersLost an
	// average other seat's; Excess is their difference a round, with a
	// 95% interval half-width ExcessCI.
	Lost       float64 `json:"life_lost"`
	OthersLost float64 `json:"others_life_lost"`
	Excess     float64 `json:"excess"`
	ExcessCI   float64 `json:"excess_ci"`
	// HitBy2 is the rounds in which two or more other seats attacked the
	// fewest-creature seat; OthersHitBy2 the (other seat, round) pairs in
	// which that happened to another seat, of 3 × Rounds.
	HitBy2       int `json:"hit_by_2"`
	OthersHitBy2 int `json:"others_hit_by_2"`
	excessSq     float64
}

// add sums one round: life lost to opponents and the round's attacks
// matrix (attacks[s][d], attackers s declared at d).
func (f *FewestCreatures) add(fewest int, lost []int, attacks [][]int) {
	n := len(lost)
	others := 0.0
	for d := 0; d < n; d++ {
		hitBy := 0
		for s := 0; s < n; s++ {
			if s != d && attacks[s][d] > 0 {
				hitBy++
			}
		}
		if d == fewest {
			if hitBy >= 2 {
				f.HitBy2++
			}
			continue
		}
		others += float64(lost[d])
		if hitBy >= 2 {
			f.OthersHitBy2++
		}
	}
	others /= float64(n - 1)
	f.Rounds++
	f.Lost += float64(lost[fewest])
	f.OthersLost += others
	x := float64(lost[fewest]) - others
	f.Excess += x
	f.excessSq += x * x
}

// finish turns the sums into means and the interval.
func (f *FewestCreatures) finish() {
	if f.Rounds == 0 {
		return
	}
	k := float64(f.Rounds)
	f.Lost /= k
	f.OthersLost /= k
	sum := f.Excess
	f.Excess = sum / k
	if f.Rounds > 1 {
		v := (f.excessSq - sum*sum/k) / (k - 1)
		f.ExcessCI = 1.96 * math.Sqrt(max(v, 0)/k)
	}
}

// fewestSeat is the one position holding the fewest creatures, or -1 on
// a tie or with no count recorded.
func fewestSeat(creatures []int, n int) int {
	if len(creatures) != n {
		return -1
	}
	best, at := -1, -1
	for p, c := range creatures {
		switch {
		case best < 0 || c < best:
			best, at = c, p
		case c == best:
			at = -1
		}
	}
	return at
}

// PressureSummary is the whole run.
type PressureSummary struct {
	Games   int              `json:"games"`
	Watched string           `json:"watched"`
	Rows    []PressureRow    `json:"rows"`
	Buckets []PressureBucket `json:"buckets"`
	// AttackAtThreatLeader / AttackAtTableLeader: of every attacker
	// declared, the share aimed at the attacker's own Weights.Threat
	// leader, and at the opponent TableThreat ranks first for it.
	AttackAtThreatLeader, AttackAtTableLeader float64
	// PremiumFlips is the (seat, turn) pairs whose Weights.Threat
	// leader was another seat than it would be with no life-lost
	// premium, of Pairs.
	PremiumFlips, Pairs int
	Dogpiles            []Dogpile `json:"dogpiles"`
	// Reasons / Tags are the attackers declared at each role (indexed as
	// Rows) by the attack decision's reason head and tags; Unnamed the
	// unattributed harm events by kind.
	Reasons map[string][]int `json:"reasons"`
	Tags    map[string][]int `json:"tags"`
	Unnamed map[string]int   `json:"unnamed,omitempty"`
	// Rounds is the rounds with all four seats alive and three or more
	// attacking; DogpileRounds those that were a dogpile.
	Rounds, DogpileRounds int
	Unattributed          int
	// OtherSizes is the games skipped because they didn't seat four:
	// the roles are a four-seat table's (an Emperor table seats six or
	// more; TeamFire reads those, #9048).
	OtherSizes int `json:"other_sizes,omitempty"`
	// Fewest is the fewest-creature seat's row (#10048).
	Fewest FewestCreatures `json:"fewest_creatures"`
	// Excess is the pile-on number on the watched seat, beside the even
	// split's (pressure_excess.go): every four-alive round, then those
	// where no seat falls and those where one does.
	Excess []PressureExcess `json:"excess,omitempty"`
	// Choice is the attacks chosen against the attacks available
	// (pressure_choice.go).
	Choice PressureChoice `json:"choice"`
}

var pressureRoles = []string{"watched", "watched+1", "watched+2", "watched+3"}

// SummarizePressure sums the games' Pressure records with contestant
// `watched` (an index into the run's seats, GameResult.Order's values)
// as the watched seat. Games with no record are skipped.
func SummarizePressure(games []GameResult, watched int, name string) PressureSummary {
	sum := PressureSummary{Watched: name, Reasons: map[string][]int{}, Tags: map[string][]int{}, Unnamed: map[string]int{}}
	rows := make([]PressureRow, len(pressureRoles))
	for i := range rows {
		rows[i].Role = pressureRoles[i]
	}
	buckets := []PressureBucket{{Lo: 1, Hi: 1.1}, {Lo: 1.1, Hi: 1.5}, {Lo: 1.5, Hi: 2}, {Lo: 2, Hi: 1e9}}
	var atkTotal, atkThreat, atkTable int
	var excess []excessRound
	var choices []choiceGame
	for _, g := range games {
		pr := g.Pressure
		if pr == nil {
			continue
		}
		n := len(g.Order)
		wpos := -1
		for p, k := range g.Order {
			if k == watched {
				wpos = p
			}
		}
		if wpos < 0 || n == 0 {
			continue
		}
		if n != len(pressureRoles) {
			sum.OtherSizes++
			continue
		}
		sum.Games++
		sum.Unattributed += pr.Unattributed
		excess = append(excess, excessRounds(pr.Turns, wpos, finalLife(g, n))...)
		choices = append(choices, choiceGame{wpos: wpos, choices: pr.Choices})
		role := func(p int) int { return ((p-wpos)%n + n) % n }
		for into, from := range map[*map[string][]int]map[string][]int{&sum.Reasons: pr.AttackReasons, &sum.Tags: pr.AttackTags} {
			for k, per := range from {
				if into == &sum.Reasons {
					k = attackReason(k)
				}
				if (*into)[k] == nil {
					(*into)[k] = make([]int, len(pressureRoles))
				}
				for p, c := range per {
					if p < n && role(p) < len(pressureRoles) {
						(*into)[k][role(p)] += c
					}
				}
			}
		}
		for k, c := range pr.Unnamed {
			sum.Unnamed[k] += c
		}
		for p := 0; p < n && role(p) < len(rows); p++ {
			rows[role(p)].Seats++
			if g.Winner == p {
				rows[role(p)].Wins++
			}
		}
		rounds := map[int][][]int{}
		dmgRound := map[int][]int{}
		firstTurn := map[int]*PressureTurn{}
		for ti := range pr.Turns {
			t := &pr.Turns[ti]
			if len(t.Attacks) != n {
				continue
			}
			alive := 0
			var scoreSum float64
			for p := 0; p < n; p++ {
				if t.Threat[p] >= 0 {
					alive++
					scoreSum += max(t.TableScore[p], 0)
				}
			}
			for d := 0; d < n; d++ {
				r := &rows[role(d)]
				for s := 0; s < n; s++ {
					if s == d {
						continue
					}
					r.Attacks += float64(t.Attacks[s][d])
					r.Damage += float64(t.Damage[s][d])
					r.LifeLoss += float64(t.LifeLoss[s][d])
					r.Removed += float64(t.Removed[s][d])
					r.Targeted += float64(t.Targeted[s][d])
				}
				if t.Threat[d] < 0 || t.TableLeader < 0 {
					continue
				}
				r.Turns++
				if t.TableLeader == d {
					r.TableLeader++
				}
			}
			for me := 0; me < n; me++ {
				if t.Threat[me] < 0 || t.ThreatLeader[me] < 0 {
					continue
				}
				sum.Pairs++
				lead := t.ThreatLeader[me]
				rows[role(lead)].ThreatLeader++
				bare := -1
				for o := 0; o < n; o++ {
					if o == me || t.Threat[o] < 0 {
						continue
					}
					if bare < 0 || t.Threat[o]-t.ThreatLife[o] > t.Threat[bare]-t.ThreatLife[bare] {
						bare = o
					}
				}
				tableLead := -1
				for o := 0; o < n; o++ {
					if o != me && t.Threat[o] >= 0 && (tableLead < 0 || t.TableScore[o] > t.TableScore[tableLead]) {
						tableLead = o
					}
				}
				if bare != lead {
					sum.PremiumFlips++
					rows[role(lead)].PremiumLeader++
				}
				for d := 0; d < n; d++ {
					a := t.Attacks[me][d]
					atkTotal += a
					if d == lead {
						atkThreat += a
					}
					if d == tableLead {
						atkTable += a
					}
				}
			}
			// The leader's lead, and its share of the turn's harm.
			if alive >= 3 && t.TableLeader >= 0 && scoreSum > 0 {
				l := t.TableLeader
				second := 0.0
				for p := 0; p < n; p++ {
					if p != l && t.Threat[p] >= 0 && t.TableScore[p] > second {
						second = t.TableScore[p]
					}
				}
				ratio := 1e9
				if second > 0 {
					ratio = t.TableScore[l] / second
				}
				var harm, harmL, dmg, dmgL int
				for s := 0; s < n; s++ {
					for d := 0; d < n; d++ {
						if s == d {
							continue
						}
						h := t.Attacks[s][d] + t.Removed[s][d] + t.Targeted[s][d]
						harm += h
						dmg += t.Damage[s][d] + t.LifeLoss[s][d]
						if d == l {
							harmL += h
							dmgL += t.Damage[s][d] + t.LifeLoss[s][d]
						}
					}
				}
				for bi := range buckets {
					b := &buckets[bi]
					if ratio < b.Lo || ratio >= b.Hi {
						continue
					}
					b.Turns++
					b.ScoreShare += max(t.TableScore[l], 0) / scoreSum
					if harm > 0 {
						b.harmTurns++
						b.HarmShare += float64(harmL) / float64(harm)
					}
					if dmg > 0 {
						b.dmgTurns++
						b.DamageShare += float64(dmgL) / float64(dmg)
					}
				}
			}
			// Rounds, for the dogpile count.
			if rounds[t.Round] == nil {
				rounds[t.Round] = square(n)
				dmgRound[t.Round] = make([]int, n)
				if alive == n {
					firstTurn[t.Round] = t
				}
			}
			for s := 0; s < n; s++ {
				for d := 0; d < n; d++ {
					rounds[t.Round][s][d] += t.Attacks[s][d]
					if s != d {
						dmgRound[t.Round][d] += t.Damage[s][d] + t.LifeLoss[s][d]
					}
				}
			}
		}
		keys := make([]int, 0, len(rounds))
		for k := range rounds {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		for _, rd := range keys {
			first := firstTurn[rd]
			if first == nil {
				continue
			}
			m := rounds[rd]
			if f := fewestSeat(first.Creatures, n); f >= 0 {
				sum.Fewest.add(f, dmgRound[rd], m)
			}
			attackers, victim, single, total := 0, -1, true, 0
			for s := 0; s < n; s++ {
				tgt := -1
				for d := 0; d < n; d++ {
					if m[s][d] == 0 {
						continue
					}
					total += m[s][d]
					if tgt >= 0 && tgt != d {
						single = false
					}
					tgt = d
				}
				if tgt < 0 {
					continue
				}
				attackers++
				if victim >= 0 && victim != tgt {
					single = false
				}
				victim = tgt
			}
			if attackers < 3 {
				continue
			}
			sum.Rounds++
			if !single {
				continue
			}
			sum.DogpileRounds++
			var ss float64
			for p := 0; p < n; p++ {
				ss += max(first.TableScore[p], 0)
			}
			share := 0.0
			if ss > 0 {
				share = max(first.TableScore[victim], 0) / ss
			}
			sum.Dogpiles = append(sum.Dogpiles, Dogpile{
				Seed: g.Seed, Round: rd, Victim: pressureRoles[role(victim)], Attackers: attackers,
				Attacks: total, Damage: dmgRound[rd][victim], Life: first.Life[victim],
				ScoreShare: share, Leader: first.TableLeader == victim,
			})
		}
	}
	for i := range rows {
		r := &rows[i]
		if r.Seats > 0 {
			f := float64(r.Seats)
			r.Attacks /= f
			r.Damage /= f
			r.LifeLoss /= f
			r.Removed /= f
			r.Targeted /= f
		}
		if r.Turns > 0 {
			r.TableLeader /= float64(r.Turns)
		}
		if sum.Pairs > 0 {
			r.ThreatLeader /= float64(sum.Pairs)
			r.PremiumLeader /= float64(sum.Pairs)
		}
	}
	for i := range buckets {
		b := &buckets[i]
		if b.Turns > 0 {
			b.ScoreShare /= float64(b.Turns)
		}
		if b.harmTurns > 0 {
			b.HarmShare /= float64(b.harmTurns)
		}
		if b.dmgTurns > 0 {
			b.DamageShare /= float64(b.dmgTurns)
		}
	}
	if atkTotal > 0 {
		sum.AttackAtThreatLeader = float64(atkThreat) / float64(atkTotal)
		sum.AttackAtTableLeader = float64(atkTable) / float64(atkTotal)
	}
	sum.Fewest.finish()
	sum.Rows, sum.Buckets = rows, buckets
	sum.Excess = summarizeExcess(excess)
	sum.Choice = summarizeChoices(choices)
	return sum
}

// PressureMarkdown is the summary as the tables #8030's write-up
// quotes.
func PressureMarkdown(s PressureSummary) string {
	var b strings.Builder
	w := &b
	fmt.Fprintf(w, "### Pressure (%d games, watched seat: %s)\n\n", s.Games, s.Watched)
	fmt.Fprintln(w, "Per seat-game. `watched+k` is the seat k places after the watched seat in turn order. Leader columns: TableThreat leader share of its turns; Weights.Threat leader share of (opponent, turn) pairs (what leaderBoost and the attack focus aim at), and the part of that due only to the life-lost premium.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| seat | games | wins | attackers at it | damage taken | other life lost | removed | targeted | TableThreat leader | Threat leader | premium-only leader |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|---|---|")
	for _, r := range s.Rows {
		fmt.Fprintf(w, "| %s | %d | %d | %.1f | %.1f | %.1f | %.2f | %.2f | %.0f%% | %.0f%% | %.1f%% |\n",
			r.Role, r.Seats, r.Wins, r.Attacks, r.Damage, r.LifeLoss, r.Removed, r.Targeted,
			100*r.TableLeader, 100*r.ThreatLeader, 100*r.PremiumLeader)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Attackers aimed at the attacker's own Threat leader: %.0f%%; at its TableThreat leader: %.0f%%. The life-lost premium changed a seat's Threat leader in %d of %d (seat, turn) pairs (%.1f%%).\n\n",
		100*s.AttackAtThreatLeader, 100*s.AttackAtTableLeader, s.PremiumFlips, s.Pairs, ratioPct(s.PremiumFlips, s.Pairs))
	writeExcess(w, s.Excess)
	writeChoice(w, s.Choice)
	fmt.Fprintln(w, "Is the leader's harm proportional to its lead? Turns with three or more seats alive, by the TableThreat leader's Score over the second seat's:")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| leader / second | turns | leader's Score share | leader's harm share | leader's life-loss share |")
	fmt.Fprintln(w, "|---|---|---|---|---|")
	for _, b := range s.Buckets {
		hi := fmt.Sprintf("%.1f", b.Hi)
		if b.Hi > 1e8 {
			hi = "∞"
		}
		fmt.Fprintf(w, "| [%.1f, %s) | %d | %.0f%% | %.0f%% | %.0f%% |\n", b.Lo, hi, b.Turns, 100*b.ScoreShare, 100*b.HarmShare, 100*b.DamageShare)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Dogpiles (a round with all four alive in which three or more seats attacked, every one at the same seat): %d of %d such rounds (%.0f%%).\n\n", s.DogpileRounds, s.Rounds, ratioPct(s.DogpileRounds, s.Rounds))
	if len(s.Dogpiles) > 0 {
		victims := map[string]int{}
		leaders := 0
		for _, d := range s.Dogpiles {
			victims[d.Victim]++
			if d.Leader {
				leaders++
			}
		}
		fmt.Fprintf(w, "Dogpile victims: watched %d, watched+1 %d, watched+2 %d, watched+3 %d; the TableThreat leader in %d.\n\n",
			victims["watched"], victims["watched+1"], victims["watched+2"], victims["watched+3"], leaders)
		fmt.Fprintln(w, "| seed | round | victim | attackers | attacks | life lost that round | life at round start | Score share | TableThreat leader |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
		for _, d := range s.Dogpiles {
			fmt.Fprintf(w, "| %d | %d | %s | %d | %d | %d | %d | %.0f%% | %t |\n", d.Seed, d.Round, d.Victim, d.Attackers, d.Attacks, d.Damage, d.Life, 100*d.ScoreShare, d.Leader)
		}
		fmt.Fprintln(w)
	}
	if f := s.Fewest; f.Rounds > 0 {
		fmt.Fprintf(w, "Fewest-creature seat (#10048): in %d rounds with all four alive and one seat holding the fewest creatures at the round's first turn, that seat lost %.2f life a round to opponents against %.2f for an average other seat (%.2f×), an excess of %+.2f ± %.2f. Two or more seats attacked it in %.1f%% of those rounds, and each other seat in %.1f%%.\n\n",
			f.Rounds, f.Lost, f.OthersLost, safeRatio(f.Lost, f.OthersLost), f.Excess, f.ExcessCI,
			ratioPct(f.HitBy2, f.Rounds), ratioPct(f.OthersHitBy2, 3*f.Rounds))
	}
	writeReasons(w, "Attackers declared at each seat, by the attack decision's reason (the words before its first tag):", s.Reasons, 12)
	writeReasons(w, "The same attackers by tag: `focus` the attack focus's bonus (the attacker's Weights.Threat leader), `threat` ThreatWeightedAttacks' scale, `runaway leader` #6985's override:", s.Tags, 0)
	if s.Unattributed > 0 {
		keys := make([]string, 0, len(s.Unnamed))
		for k := range s.Unnamed {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s %d", k, s.Unnamed[k]))
		}
		fmt.Fprintf(w, "%d harm events could not be tied to a seat and are left out (%s).\n", s.Unattributed, strings.Join(parts, ", "))
	}
	return b.String()
}

// writeReasons prints a count-by-role table, the largest rows first; a
// limit above zero folds the rest into "(other)".
func writeReasons(w *strings.Builder, title string, m map[string][]int, limit int) {
	if len(m) == 0 {
		return
	}
	type row struct {
		k   string
		per []int
		sum int
	}
	rows := make([]row, 0, len(m))
	for k, per := range m {
		r := row{k: k, per: per}
		for _, c := range per {
			r.sum += c
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].sum != rows[j].sum {
			return rows[i].sum > rows[j].sum
		}
		return rows[i].k < rows[j].k
	})
	if limit > 0 && len(rows) > limit {
		rest := row{k: "(other)", per: make([]int, len(pressureRoles))}
		for _, r := range rows[limit:] {
			for i, c := range r.per {
				rest.per[i] += c
			}
			rest.sum += r.sum
		}
		rows = append(rows[:limit], rest)
	}
	fmt.Fprintln(w, title)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| reason | at watched | at watched+1 | at watched+2 | at watched+3 | total |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	for _, r := range rows {
		fmt.Fprintf(w, "| %s |", r.k)
		for i := range pressureRoles {
			c := 0
			if i < len(r.per) {
				c = r.per[i]
			}
			fmt.Fprintf(w, " %d |", c)
		}
		fmt.Fprintf(w, " %d |\n", r.sum)
	}
	fmt.Fprintln(w)
}

func safeRatio(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func ratioPct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}
