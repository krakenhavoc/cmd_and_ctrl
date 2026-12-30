package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// alt_win.go is Config.PriceAltWins (#8277): a card that wins its
// controller the game (CR 104.2b) is priced by how near its win is.
//
// Before this the heuristic had no reading of an alternate win. In
// bot129's probe (develop c07379fcd, a four-seat view, every seat at 40)
// an opponent's Felidar Sovereign at 44 life, which wins at that seat's
// next upkeep, was priced as a 4/6 (7.12), and removal went at a Shivan
// Dragon (10.39).
//
// The card declares what its win counts (Purpose.WinsGame, a
// protocol.WinConditionView): life, its own counters, creature cards in
// the graveyard, permanents of a type, copies of its name, the cards in
// hand, a creature's power, devotion against the library, a draw from an
// empty library, or a second cast. The reader counts that from the view
// and grades it:
//
//   - met: the condition holds now. An upkeep win fires at its
//     controller's next upkeep, Thassa's Oracle cast on a library its
//     devotion covers wins as it enters, Laboratory Maniac on an empty
//     library wins at the next draw. Removal at the permanent, or a
//     counter at the spell, is priced at least AltWinMetFloor times
//     LethalClockFloor: it beats every seat, not only the bot.
//   - near: one step away, within AltWinNearShare of the threshold (at
//     least 1): Felidar Sovereign at 36, Simic Ascendancy at 18, a
//     library of one under Laboratory Maniac. Priced at least
//     LethalClockFloor, as a commander one hit from killing the bot is.
//   - far: no floor; the card keeps the price it had.
//
// An entering spell is counted as if on the battlefield (its own type,
// name, power and pips count), and its own counters are none. Thassa's
// Oracle and a second cast win as they resolve, so a permanent already
// on the battlefield reads far for them. "Cast from your hand" on
// Approach's second cast is not read: a second cast is taken as the win.
// The bot's own alternate wins are not priced here.

// altWinNearShare is Config.AltWinNearShare's default.
const altWinNearShare = 0.1

// altWinMetFloor is Config.AltWinMetFloor's default.
const altWinMetFloor = 1.5

// altWinGrade is how near a declared alternate win is.
type altWinGrade int

const (
	altWinFar altWinGrade = iota
	altWinNear
	altWinMet
)

// altWinFloor is the least removal of opposing card c, or a counter at
// it as a spell when entering, is worth for its alternate win: 0 when
// it declares none, it is the bot's, or the win is far.
func (st *state) altWinFloor(cfg Config, c *protocol.CardView, controller string, entering bool) float64 {
	if !cfg.PriceAltWins || c == nil || controller == "" || controller == st.me {
		return 0
	}
	switch st.altWinGradeOf(cfg, c, controller, entering) {
	case altWinMet:
		return max(cfg.AltWinMetFloor, 1) * cfg.LethalClockFloor
	case altWinNear:
		return cfg.LethalClockFloor
	}
	return 0
}

// altWinGradeOf grades card c's declared win for controller.
func (st *state) altWinGradeOf(cfg Config, c *protocol.CardView, controller string, entering bool) altWinGrade {
	if c.Purpose == nil || c.Purpose.WinsGame == nil || c.Unimplemented || c.FaceDown || st.view == nil {
		return altWinFar
	}
	seat := st.seatByID(controller)
	if seat == nil || seat.Eliminated {
		return altWinFar
	}
	w := c.Purpose.WinsGame
	switch w.Kind {
	case "life_at_least":
		return altWinBy(cfg, seat.Life, w.N)
	case "self_counters_at_least":
		if entering {
			return altWinBy(cfg, 0, w.N)
		}
		return altWinBy(cfg, c.Counters[w.Counter], w.N)
	case "graveyard_creatures_at_least":
		n := 0
		for i := range seat.Graveyard.Cards {
			if isCreature(&seat.Graveyard.Cards[i]) {
				n++
			}
		}
		return altWinBy(cfg, n, w.N)
	case "controls_at_least":
		match := func(x *protocol.CardView) bool { return hasTypeWord(x, w.Type) }
		return altWinBy(cfg, st.altWinControlled(c, controller, entering, match), w.N)
	case "controls_named_at_least":
		match := func(x *protocol.CardView) bool { return x.Name == c.Name }
		return altWinBy(cfg, st.altWinControlled(c, controller, entering, match), w.N)
	case "hand_exactly":
		switch d := seat.Hand.Count - w.N; {
		case d == 0:
			return altWinMet
		case d >= -1 && d <= 1:
			return altWinNear
		}
		return altWinFar
	case "power_at_least":
		best := 0
		for _, x := range st.bfCards() {
			if x.Controller == controller && isCreature(x) && x.InstanceID != c.InstanceID {
				best = max(best, combatPower(x))
			}
		}
		if (entering || st.bf[c.InstanceID] != nil) && isCreature(c) {
			best = max(best, combatPower(c))
		}
		return altWinBy(cfg, best, w.N)
	case "devotion_covers_library":
		if !entering {
			return altWinFar
		}
		gap := seat.Library.Count - st.devotionOf(controller, w.Color, c)
		switch {
		case gap <= 0:
			return altWinMet
		case gap <= 1:
			return altWinNear
		}
		return altWinFar
	case "draw_from_empty_library":
		switch n := seat.Library.Count; {
		case n <= 0:
			return altWinMet
		case n <= 1:
			return altWinNear
		}
		return altWinFar
	case "second_cast":
		// This cast is logged too, so a second cast is two.
		if entering && st.secondCasts[controller+"|"+c.InstanceID] >= 2 {
			return altWinMet
		}
		return altWinFar
	}
	return altWinFar
}

// altWinBy grades have against threshold need: met at need or more, near
// within AltWinNearShare of it (at least 1).
func altWinBy(cfg Config, have, need int) altWinGrade {
	if need <= 0 {
		return altWinFar
	}
	if have >= need {
		return altWinMet
	}
	gap := max(1, int(math.Ceil(float64(need)*cfg.AltWinNearShare)))
	if need-have <= gap {
		return altWinNear
	}
	return altWinFar
}

// altWinControlled counts the permanents controller controls that match,
// with c itself when it is entering.
func (st *state) altWinControlled(c *protocol.CardView, controller string, entering bool, match func(*protocol.CardView) bool) int {
	n := 0
	for _, x := range st.bfCards() {
		if x.Controller == controller && x.InstanceID != c.InstanceID && match(x) {
			n++
		}
	}
	if (entering || st.bf[c.InstanceID] != nil) && match(c) {
		n++
	}
	return n
}

// devotionOf is devotion (god_devotion.go) for any seat: CR 700.5's
// devotion of controller to the colour letters, over its permanents'
// mana costs and extra's, the card about to enter.
func (st *state) devotionOf(controller, colors string, extra *protocol.CardView) int {
	n := pipsOf(extra, colors)
	for _, c := range st.bfCards() {
		if c.Controller != controller || c.FaceDown || (extra != nil && c.InstanceID == extra.InstanceID) {
			continue
		}
		n += pipsOf(c, colors)
	}
	return n
}

// secondCastMemo is the casts of second-cast win cards the policy has
// read in the log this game (Policy.secondCasts).
type secondCastMemo struct {
	game string
	// seq is the last log entry read.
	seq uint64
	// casts is by "seat|card instance". The map is replaced, never
	// written in place, so a state holding the old one reads it safely.
	casts map[string]int
}

// noteSecondCasts reads the log's new cast entries for cards that
// declare a second_cast win (Approach of the Second Sun). The log holds
// the last protocol.PublicLogMax events, so the first cast is recorded
// as it is seen, on the stack, and kept for the game. Commander decks
// hold one copy, and a card keeps its instance across zones, so the
// count is by instance. Called with p.mu held.
func (p *Policy) noteSecondCasts(st *state) {
	if !p.cfg.PriceAltWins || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	m := p.secondCasts
	if m == nil || m.game != game {
		m = &secondCastMemo{game: game}
		p.secondCasts = m
	}
	var next map[string]int
	for i := range st.view.Log {
		e := &st.view.Log[i]
		if e.Seq <= m.seq && m.seq != 0 {
			continue
		}
		if e.Seq > m.seq {
			m.seq = e.Seq
		}
		if e.Kind != protocol.LogCast || e.CardID == "" {
			continue
		}
		c := st.loggedCard(e.CardID)
		if c == nil || c.Purpose == nil || c.Purpose.WinsGame == nil || c.Purpose.WinsGame.Kind != "second_cast" {
			continue
		}
		seat := ""
		for j := range st.view.Seats {
			if st.view.Seats[j].Seat == e.Seat {
				seat = st.view.Seats[j].ID
			}
		}
		if seat == "" {
			continue
		}
		if next == nil {
			next = make(map[string]int, len(m.casts)+1)
			for k, v := range m.casts {
				next[k] = v
			}
		}
		next[seat+"|"+e.CardID]++
	}
	if next != nil {
		m.casts = next
	}
	st.secondCasts = m.casts
}
