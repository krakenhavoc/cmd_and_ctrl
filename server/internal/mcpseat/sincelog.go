package mcpseat

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sincelog.go is the public log as an answer shows it. A window opens after
// up to three other seats' turns, which is more than a hundred entries, and
// a cut to the newest thirty kept step changes and trigger chains and lost
// the spell that swept the board (#3615). So steps shrink to one line a
// turn, repeats to one copy, and what is still cut is what matters least
// first.

// maxLogCycle is the longest repeating run of lines collapseLog folds. Two
// permanents feeding each other write six lines a time round.
const maxLogCycle = 12

// maxPendingLog bounds what the seat holds between two answers.
const maxPendingLog = 2000

// sinceLog is the public log since the last decision as an answer shows it:
// the lines, how many entries each stands for (weights), how much each
// matters (ranks) and how many entries were cut (dropped), which the answer
// says rather than hiding (#2791).
type sinceLog struct {
	lines   []string
	weights []int
	ranks   []logRank
	dropped int
}

// logRank is how much a line matters when the log has to be cut.
type logRank uint8

const (
	// rankRoutine: the board shows the result, or the cause has a line of
	// its own.
	rankRoutine logRank = iota
	rankOrdinary
	// rankKey: what a player did and what it did to the seat. A long turn
	// can hold more bounces and token lines than an answer shows, and
	// without its casts none of them make sense.
	rankKey
)

func (l *sinceLog) add(line string, weight int, rank logRank) {
	l.lines = append(l.lines, line)
	l.weights = append(l.weights, weight)
	l.ranks = append(l.ranks, rank)
}

// keepLast cuts the log to n lines, counting what it cut.
func (l *sinceLog) keepLast(n int) {
	for len(l.lines) > n {
		l.dropOne()
	}
}

// dropOne cuts the oldest of the lines that matter least. It copies: a
// caller may hold the same log.
func (l *sinceLog) dropOne() {
	i := slices.Index(l.ranks, slices.Min(l.ranks))
	l.dropped += l.weights[i]
	l.lines = slices.Delete(slices.Clone(l.lines), i, i+1)
	l.weights = slices.Delete(slices.Clone(l.weights), i, i+1)
	l.ranks = slices.Delete(slices.Clone(l.ranks), i, i+1)
}

// entryRank is an entry's rank. The seat's own life is always key.
func entryRank(e protocol.LogEvent, mySeat int) logRank {
	switch e.Kind {
	case protocol.LogLife:
		if e.Seat == mySeat {
			return rankKey
		}
		return rankRoutine
	case protocol.LogDraw, protocol.LogResolve, protocol.LogTrigger, protocol.LogNoBlocks,
		protocol.LogTriggersOrdered, protocol.LogAutoAnswer:
		return rankRoutine
	case protocol.LogZone:
		if e.NewZone == "" {
			// A token or a spell copy ceasing to exist: the line before
			// says where it went.
			return rankRoutine
		}
	case protocol.LogStep, protocol.LogCast, protocol.LogCounter, protocol.LogAttack,
		protocol.LogEliminated, protocol.LogGameOver:
		return rankKey
	}
	return rankOrdinary
}

// tidyLog turns entries into lines. Step entries become one line where a
// turn starts; turn is the one the reader was last shown. They are not
// counted as cut: nothing happened in them.
func tidyLog(entries []protocol.LogEvent, turn, mySeat int, nw nameWrapper) sinceLog {
	var raw sinceLog
	for _, e := range entries {
		if e.Kind == protocol.LogStep {
			if e.Turn == turn {
				continue
			}
			turn = e.Turn
			if i := strings.LastIndex(e.Text, " · "); i > 0 {
				e.Text = e.Text[:i]
			}
		}
		raw.add(logLine(e, nw), 1, entryRank(e, mySeat))
	}
	return foldCycles(foldRuns(raw))
}

// collapseLog folds the repeats out of plain lines.
func collapseLog(lines []string) sinceLog {
	var raw sinceLog
	for _, line := range lines {
		raw.add(line, 1, rankOrdinary)
	}
	return foldCycles(foldRuns(raw))
}

// foldRuns folds each run of identical consecutive lines into one, marked
// "(xN)": a mass counter or token effect writes one line per object (#2791).
func foldRuns(in sinceLog) sinceLog {
	var out sinceLog
	for i := 0; i < len(in.lines); {
		j, weight, rank := i, 0, rankRoutine
		for ; j < len(in.lines) && in.lines[j] == in.lines[i]; j++ {
			weight += in.weights[j]
			rank = max(rank, in.ranks[j])
		}
		line := in.lines[i]
		if j-i > 1 {
			line += fmt.Sprintf(" (x%d)", j-i)
		}
		out.add(line, weight, rank)
		i = j
	}
	return out
}

// foldCycles shows a repeating run of several lines once and says how often
// it happened. The count sits on the run's last line, which ranks with the
// run's highest, so a cut never keeps the run and loses the count.
func foldCycles(in sinceLog) sinceLog {
	var out sinceLog
	for i := 0; i < len(in.lines); {
		size, times := 1, 1
		for p := 2; p <= maxLogCycle && i+2*p <= len(in.lines); p++ {
			n := 1
			for i+(n+1)*p <= len(in.lines) && slices.Equal(in.lines[i:i+p], in.lines[i+n*p:i+(n+1)*p]) {
				n++
			}
			if n > 1 && n*p > size*times {
				size, times = p, n
			}
		}
		for k := range size {
			line, weight, rank := in.lines[i+k], 0, in.ranks[i+k]
			for n := range times {
				weight += in.weights[i+n*size+k]
			}
			if times > 1 && k == size-1 {
				line += fmt.Sprintf(" [these %d lines happened %d times in a row]", size, times)
				rank = max(rankOrdinary, slices.Max(in.ranks[i:i+size]))
			}
			out.add(line, weight, rank)
		}
		i += size * times
	}
	return out
}

// --- what the seat holds between answers --------------------------------

// noteViewLocked keeps what a later frame may no longer carry: log entries
// not shown yet (the wire's log holds the newest 200, and one round of a
// busy table writes more), the entry that put this seat out, and every
// commander's name.
func (s *Seat) noteViewLocked(v *protocol.GameView, rewound bool) {
	if rewound {
		s.logPending, s.out, s.toldOut = nil, nil, false
	}
	if len(v.Log) > 0 {
		// The frame's own copy wins: an entry can still grow.
		first := v.Log[0].Seq
		keep := s.logPending[:0]
		for _, e := range s.logPending {
			if e.Seq < first && e.Seq > s.logSeqShown {
				keep = append(keep, e)
			}
		}
		s.logPending = append(keep, v.Log...)
		if n := len(s.logPending) - maxPendingLog; n > 0 {
			s.logPending = s.logPending[n:]
		}
	}
	if self := s.selfLocked(); self != nil {
		for i := range v.Log {
			if e := v.Log[i]; e.Kind == protocol.LogEliminated && e.Seat == self.Seat {
				s.out = &e
			}
		}
	}
	if s.commanders == nil {
		s.commanders = map[string]protocol.CardView{}
	}
	note := func(cards []protocol.CardView, all bool) {
		for i := range cards {
			if c := &cards[i]; c.Name != "" && (all || c.IsCommander) {
				s.commanders[c.InstanceID] = protocol.CardView{InstanceID: c.InstanceID, Name: c.Name, Owner: c.Owner}
			}
		}
	}
	for i := range v.Seats {
		note(v.Seats[i].Command.Cards, false)
	}
	note(v.Battlefield.Cards, false)
	note(v.Stack.Cards, false)
}

// takeLogLocked is the log not shown yet, up to the entry upTo (0: all of
// it), held to the size an answer shows, and marks it shown.
func (s *Seat) takeLogLocked(upTo uint64) sinceLog {
	since, last := s.unshownLogLocked(upTo)
	if last.Seq > s.logSeqShown {
		s.logSeqShown, s.logTurnShown = last.Seq, last.Turn
	}
	return since
}

func (s *Seat) unshownLogLocked(upTo uint64) (since sinceLog, last protocol.LogEvent) {
	var entries []protocol.LogEvent
	for _, e := range s.logPending {
		if e.Seq > s.logSeqShown && (upTo == 0 || e.Seq <= upTo) {
			entries = append(entries, e)
			if e.Seq > last.Seq {
				last = e
			}
		}
	}
	seat := protocol.NoSeat
	if self := s.selfLocked(); self != nil {
		seat = self.Seat
	}
	since = tidyLog(entries, s.logTurnShown, seat, newViewerNameWrapper(s.view, s.sess.PlayerID.String()))
	since.keepLast(sinceLogLines)
	return since, last
}

// outLineLocked says what put this seat out, or "" when no entry told it.
func (s *Seat) outLineLocked() string {
	if s.out == nil {
		return ""
	}
	return fmt.Sprintf("your elimination (turn %d): %s", s.out.Turn, logLine(*s.out, newViewerNameWrapper(s.view, s.sess.PlayerID.String())))
}

// eliminatedLocked tells the seat once that it is out, with what led to it.
// Entries after that wait for the game-over answer.
func (s *Seat) eliminatedLocked() Result {
	s.toldOut = true
	var upTo uint64
	lines := []string{"status: eliminated"}
	if s.out != nil {
		upTo = s.out.Seq
		lines = append(lines, s.outLineLocked())
	}
	lines = append(lines, "Your seat is out of the game; the others play on. Call leave to disconnect, or keep calling wait_for_decision, which now answers waiting until game_over.")
	if block := compactLogBlock(s.takeLogLocked(upTo)); block != "" {
		lines = append(lines, "", untrustedNote, strings.TrimSuffix(block, "\n"))
	}
	return textResult(lines...)
}
