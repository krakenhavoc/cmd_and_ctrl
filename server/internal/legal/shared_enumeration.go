package legal

import (
	"slices"
	"sync"
	"weak"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// shared_enumeration.go — one enumeration per seat per game state for a
// room's game (#3615, perf3).
//
// After every commit the room rebuilds its view, and the view
// enumerates every seat's moves (protocol.enumerateLegalMoves). Then
// every bot seat at the table is woken and asks the same question again
// (aiseat's runner: "has this seat a decision at all?"), of the same
// state, with the same zero Options. On a four-seat table of big boards
// that second enumeration was a tenth of a bot window, every one of
// them a repeat of an answer the view had just computed.
//
// A game the room shares (ShareEnumerations) keeps the last
// generation's default enumerations: the moves, and the cuts when the
// enumeration was a report. A read of the same game at the same write
// generation (game.ReadGenLocked) is the same state, so it is answered
// from the kept list. A list is only kept or answered under a READ
// lock; a writer's generation does not name its state.
//
// Only the default enumeration is kept (EnumerateFor and the view's
// EnumerateReportDefaultLocked): an ordered enumeration (Options with a
// policy's hooks) is a different list and always runs. A non-report
// enumeration's moves are the report's moves (the report only counts
// what the caps cut: cuts.go), so a kept report answers both, and a
// kept plain list answers a plain ask.
//
// Every answer is a copy of the slices; the moves' Params bytes are
// shared, read-only, as the room's views share theirs.
//
// The games are held weakly, so a finished table's game is collected as
// it always was; a dead entry is swept when the table grows.

type sharedSeat struct {
	moves  []Move
	cuts   []Cut
	report bool
}

type sharedGame struct {
	gen   uint64
	seats map[uuid.UUID]sharedSeat
}

var shared struct {
	mu    sync.Mutex
	games map[weak.Pointer[game.Game]]*sharedGame
}

// sharedSweepAt is the table size at which dead games are swept out.
const sharedSweepAt = 64

// ShareEnumerations makes g's default enumerations shared across the
// readers of one game state (see the file comment). ws.NewRoom calls it
// for the room's game. Idempotent.
func ShareEnumerations(g *game.Game) {
	if g == nil {
		return
	}
	k := weak.Make(g)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.games == nil {
		shared.games = map[weak.Pointer[game.Game]]*sharedGame{}
	}
	if _, ok := shared.games[k]; ok {
		return
	}
	if len(shared.games) >= sharedSweepAt {
		for key := range shared.games {
			if key.Value() == nil {
				delete(shared.games, key)
			}
		}
	}
	shared.games[k] = &sharedGame{}
}

// sharedLookup is the kept default enumeration of seat at g's current
// state, if there is one. wantReport asks for one that carries its
// cuts. Caller holds g.mu.
func sharedLookup(g *game.Game, seat uuid.UUID, wantReport bool) (Report, bool) {
	gen, ok := g.ReadGenLocked()
	if !ok {
		return Report{}, false
	}
	shared.mu.Lock()
	defer shared.mu.Unlock()
	sg := shared.games[weak.Make(g)]
	if sg == nil || sg.gen != gen {
		return Report{}, false
	}
	s, ok := sg.seats[seat]
	if !ok || (wantReport && !s.report) {
		return Report{}, false
	}
	return Report{Moves: slices.Clone(s.moves), Cuts: slices.Clone(s.cuts)}, true
}

// sharedKeep keeps rep as seat's default enumeration at g's current
// state, for a shared game. Caller holds g.mu.
func sharedKeep(g *game.Game, seat uuid.UUID, rep Report, report bool) {
	gen, ok := g.ReadGenLocked()
	if !ok {
		return
	}
	shared.mu.Lock()
	defer shared.mu.Unlock()
	sg := shared.games[weak.Make(g)]
	if sg == nil {
		return
	}
	if sg.gen != gen || sg.seats == nil {
		sg.gen, sg.seats = gen, make(map[uuid.UUID]sharedSeat, len(g.Seats))
	}
	if have, ok := sg.seats[seat]; ok && have.report && !report {
		return
	}
	sg.seats[seat] = sharedSeat{moves: slices.Clone(rep.Moves), cuts: slices.Clone(rep.Cuts), report: report}
}

// enumerateDefaultLocked is the default enumeration (zero Options) of
// seat, answered from the shared list when g is shared and one is kept
// for this state. Caller holds g.mu.
func enumerateDefaultLocked(g *game.Game, seat uuid.UUID, report bool) Report {
	if rep, ok := sharedLookup(g, seat, report); ok {
		if !report {
			rep.Cuts = nil
		}
		return rep
	}
	var rep Report
	if report {
		rep = enumerateReportLocked(g, seat, Options{}.withDefaults())
	} else {
		rep.Moves = enumerateLocked(g, seat, Options{}.withDefaults())
	}
	sharedKeep(g, seat, rep, report)
	return rep
}

// EnumerateReportDefaultLocked is EnumerateReportLocked with the zero
// Options, for a caller that holds g's read lock: the view's
// enumeration of every seat. On a shared game (ShareEnumerations) it is
// kept for the other readers of the same state.
func EnumerateReportDefaultLocked(g *game.Game, seat uuid.UUID) Report {
	if g == nil || seat == uuid.Nil {
		return Report{}
	}
	return enumerateDefaultLocked(g, seat, true)
}

// EnumerateReportViewLocked is EnumerateReportDefaultLocked for the
// view, which keeps at most foldOver moves of one kind from one source
// (#9310): a trigger_order prompt offering more orders than foldOver is
// offered only its first, and Report.Folded names the players it did
// that for. A kept default report answers it, since the view caps that
// as it caps its own. A folded report is never kept: the bot's and the
// other readers' default enumeration still offers every order. Caller
// holds g's read lock.
func EnumerateReportViewLocked(g *game.Game, seat uuid.UUID, foldOver int) Report {
	if g == nil || seat == uuid.Nil {
		return Report{}
	}
	if rep, ok := sharedLookup(g, seat, true); ok {
		return rep
	}
	rep := enumerateReportLocked(g, seat, Options{foldTriggerOrdersOver: foldOver}.withDefaults())
	if len(rep.Folded) == 0 {
		sharedKeep(g, seat, rep, true)
	}
	return rep
}
