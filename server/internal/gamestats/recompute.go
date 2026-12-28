package gamestats

// Recomputed is what replaces old when the backfill computed rec for the
// same game from its replay. A replay holds less than the live log did
// (ADR 0217 §1), so what only the live record could know is carried
// over from old:
//
//   - a combo found by the loop breaker, whose log entry never reaches a
//     replay, and the way each seat left in it;
//   - the counts, when one action logged more than a replay's log window
//     and the replay therefore has a hole. The results are not counts:
//     a draw this version found, and a match's places, replace old ones;
//   - a deck hash, when this run had no card index to compute it with.
func Recomputed(old, rec Game) Game {
	was := make(map[int]*Seat, len(old.Seats))
	for i := range old.Seats {
		was[old.Seats[i].Seat] = &old.Seats[i]
	}
	live := old.Source == SourceLive && old.LogComplete && len(old.Seats) == len(rec.Seats)
	if live && old.ComboRule == ComboLoop {
		rec.WinKind, rec.WinTurn, rec.ComboRule = old.WinKind, old.WinTurn, old.ComboRule
	}
	for i := range rec.Seats {
		s, o := &rec.Seats[i], was[rec.Seats[i].Seat]
		if o == nil {
			continue
		}
		if s.DeckHash == "" {
			s.DeckHash = o.DeckHash
		}
		if live && o.OutKind == KindCombo {
			s.OutKind = o.OutKind
		}
	}
	// A version-1 record has no version-2 columns to keep.
	if !live || rec.LogComplete || old.Version < 2 {
		return rec
	}

	// The live record stands, with what this version adds to it.
	out := old
	out.Version, out.ComputedAt, out.MatchGames = rec.Version, rec.ComputedAt, rec.MatchGames
	if out.WinKind == "" {
		out.WinKind, out.WinTurn, out.ComboRule = rec.WinKind, rec.WinTurn, rec.ComboRule
	}
	out.Seats = append([]Seat(nil), old.Seats...)
	for i := range out.Seats {
		s := &out.Seats[i]
		var n *Seat
		for j := range rec.Seats {
			if rec.Seats[j].Seat == s.Seat {
				n = &rec.Seats[j]
			}
		}
		if n == nil {
			continue
		}
		if len(rec.MatchGames) > 0 || (n.Result == ResultDraw && s.Result == ResultLoss) {
			s.Result, s.Place = n.Result, n.Place
		}
		s.DeckHash, s.CommanderDamageDealt = n.DeckHash, n.CommanderDamageDealt
		if len(s.Commanders) == 0 {
			// The seat had left with its cards: its names were lost.
			s.Commanders, s.Cards, s.CommanderFirstCastTurn = n.Commanders, n.Cards, n.CommanderFirstCastTurn
			if s.Play != nil && n.Play != nil {
				s.Play.Seen = n.Play.Seen
			}
		}
		s.Targets = append([]TargetStat(nil), s.Targets...)
		for j := range s.Targets {
			for _, t := range n.Targets {
				if t.TargetSeat == s.Targets[j].TargetSeat {
					s.Targets[j].CommanderDamage = t.CommanderDamage
				}
			}
		}
	}
	return out
}
