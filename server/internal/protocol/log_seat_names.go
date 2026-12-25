package protocol

import (
	"slices"
	"strconv"
	"strings"
)

// log_seat_names.go finds the players' names in a STORED log line, for
// account deletion (ADR 0149, #7969). A stored entry has its seat indexes
// and its finished text, but not the names and card names the text was
// made from, so the line is rendered again with markers in their place and
// the text is read back against that. A name is then found by where it
// stands and never by looking for it: "Al" in "Al cast Alms Beast", either
// of two players called Sam, and a player called Island are all told apart.

const (
	seatMark = "\x01" // seatMark + index + seatMark: the name of that seat
	freeMark = "\x02" // a card's name, which the entry does not hold
)

// SeatNames is how one seat is named: Was, every name the text may have it
// under, and Now, the name to print instead.
type SeatNames struct {
	Was []string
	Now string
}

// RenameSeatsInLogText rewrites e.Text with each seat's Now. was is the
// entry as stored; now is the same entry with any name in its free fields
// (Label, Choice, Votes) already replaced. cardText judges the parts of
// the text that must be card names, text[from:to], and refuses one that
// may hold a player's name after all.
//
// It returns false when the text does not read as a line this version
// writes for the entry, or cardText refused every reading of it.
func RenameSeatsInLogText(was, now LogEvent, seats []SeatNames, cardText func(text string, from, to int) bool) (string, bool) {
	for v := range logTextVariants {
		tmpl := logTextTemplate(was, len(seats), v)
		spans, ok := readLogText(tmpl, was.Text, seats)
		if !ok {
			continue
		}
		var free []string
		for i, part := range tmpl {
			if part.kind != partFree {
				continue
			}
			from, to := spans[i], spans[i+1]
			if !cardText(was.Text, from, to) {
				ok = false
				break
			}
			free = append(free, was.Text[from:to])
		}
		if !ok {
			continue
		}
		var b strings.Builder
		for _, part := range logTextTemplate(now, len(seats), v) {
			switch part.kind {
			case partLiteral:
				b.WriteString(part.text)
			case partSeat:
				b.WriteString(seats[part.seat].Now)
			case partFree:
				if len(free) == 0 {
					return "", false
				}
				b.WriteString(free[0])
				free = free[1:]
			}
		}
		return b.String(), len(free) == 0
	}
	return "", false
}

// SeatNameInLogText reads back the name e.Text gives its actor, from the
// kinds of line that hold no other free text, so the reading is certain.
func SeatNameInLogText(e LogEvent, seats int) (string, bool) {
	switch e.Kind {
	case LogStep, LogDraw, LogLife:
	default:
		return "", false
	}
	tmpl := logTextTemplate(e, seats, 0)
	at := slices.IndexFunc(tmpl, func(p logTextPart) bool { return p.kind == partSeat })
	if at < 0 || at > 1 || len(tmpl) > at+2 {
		return "", false
	}
	name, ok := e.Text, true
	if at == 1 {
		name, ok = strings.CutPrefix(name, tmpl[0].text)
	}
	if ok && len(tmpl) == at+2 {
		name, ok = strings.CutSuffix(name, tmpl[at+1].text)
	}
	return name, ok && name != ""
}

type logTextPartKind int

const (
	partLiteral logTextPartKind = iota
	partSeat
	partFree
)

type logTextPart struct {
	kind logTextPartKind
	text string // partLiteral
	seat int    // partSeat
}

// logTextVariants counts the ways an entry may have been rendered that its
// stored fields do not say: whether each name was known, whether it is
// about an ability, whether a reveal was a fetch.
const logTextVariants = 1 << 5

func logTextTemplate(e LogEvent, seats, variant int) []logTextPart {
	mark := func(i int) string {
		if i < 0 || i >= seats {
			return ""
		}
		return seatMark + strconv.Itoa(i) + seatMark
	}
	e.actorName = mark(e.Seat)
	if e.TargetSeat != nil {
		e.targetSeatName = mark(*e.TargetSeat)
	}
	e.seatNames = make([]string, len(e.Seats))
	for i, s := range e.Seats {
		e.seatNames[i] = mark(s)
	}
	card, target := freeMark, freeMark
	if variant&1 != 0 {
		card = ""
	}
	if variant&2 != 0 {
		target = ""
	}
	// Only the ability path puts a label on these kinds (LogEvent.ability).
	e.ability = e.Label != ""
	if variant&4 != 0 {
		e.ability = !e.ability
	}
	if variant&8 == 0 {
		e.revealNames = slices.Repeat([]string{freeMark}, min(max(e.Amount, 1), logRevealNamesMax))
	}
	if variant&16 != 0 {
		e.revealTo = "battlefield"
	}

	text := renderLogText(e, card, target)
	var parts []logTextPart
	for text != "" {
		i := strings.IndexAny(text, seatMark+freeMark)
		if i != 0 {
			if i < 0 {
				i = len(text)
			}
			parts = append(parts, logTextPart{text: text[:i]})
			text = text[i:]
			continue
		}
		if strings.HasPrefix(text, freeMark) {
			parts = append(parts, logTextPart{kind: partFree})
			text = text[1:]
			continue
		}
		num, rest, ok := strings.Cut(text[1:], seatMark)
		seat, err := strconv.Atoi(num)
		if !ok || err != nil {
			return []logTextPart{{text: text}} // not ours: a mark in the data
		}
		parts = append(parts, logTextPart{kind: partSeat, seat: seat})
		text = rest
	}
	return parts
}

// readLogText matches text against tmpl and returns where each part starts,
// with the end of the text last.
func readLogText(tmpl []logTextPart, text string, seats []SeatNames) ([]int, bool) {
	spans := make([]int, len(tmpl)+1)
	dead := map[[2]int]bool{} // (part, offset) pairs that lead nowhere
	var read func(part, at int) bool
	read = func(part, at int) bool {
		spans[part] = at
		if part == len(tmpl) {
			return at == len(text)
		}
		if dead[[2]int{part, at}] {
			return false
		}
		switch p := tmpl[part]; p.kind {
		case partLiteral:
			if strings.HasPrefix(text[at:], p.text) && read(part+1, at+len(p.text)) {
				return true
			}
		case partSeat:
			for _, name := range seats[p.seat].Was {
				if name != "" && strings.HasPrefix(text[at:], name) && read(part+1, at+len(name)) {
					return true
				}
			}
		case partFree:
			for end := at + 1; end <= len(text); end++ {
				if read(part+1, end) {
					return true
				}
			}
		}
		dead[[2]int{part, at}] = true
		return false
	}
	if !read(0, 0) {
		return nil, false
	}
	return spans, true
}
