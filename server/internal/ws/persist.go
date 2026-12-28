package ws

// persist.go is the read half of game persistence — the half that
// never shipped.
//
// The crash-recovery dump has always written <dumpDir>/games/<id>.json
// on every Apply, and nothing has ever read it back, because it holds
// a protocol.GameView: a lossy projection built for a browser. It is
// forensics, not state.
//
// This file writes a second artifact alongside it —
// <dumpDir>/restore/<id>.json, a game.GameSnapshot — and reads it at
// boot. That is what lets a deploy cost the table a refresh instead
// of the game.
//
// THE RESTORE POINT RULE
//
// A snapshot is only written when game.GameSnapshot.Restorable() is
// true, i.e. when the game holds no live Go continuations (see the
// header of internal/game/snapshot.go). When a game IS holding one —
// mid-prompt, an ability on the stack, a Fog in the air — the write
// is SKIPPED and the previous file is left in place.
//
// So the file on disk is always the most recent state that can be
// rebuilt exactly. A restart rewinds the table to that point rather
// than resurrecting it subtly wrong, and as continuations become
// data-driven the rewind distance shrinks to nothing. Silently
// dropping a Fog would be worse than a rewind the players can see.
//
// The write is rate-limited (restore_rate.go, #3823): the newest
// restorable capture is written at most once per interval, and always
// at shutdown, so the file is still the last clean state, at most one
// interval late after a crash.

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// restorePointPath is the on-disk location of a game's restore point.
// Kept beside snapshotPath / replayPath so the artifact layout has one
// definition and the reaper cannot drift from the writer.
func restorePointPath(dumpDir string, id uuid.UUID) string {
	return filepath.Join(dumpDir, "restore", id.String()+".json")
}

// restorePointFile is the on-disk envelope: the game snapshot plus the
// room-level sequence number.
//
// Seq is here because the client resyncs by it. A restored room that
// restarted its counter at zero would hand reconnecting clients a seq
// lower than the one they already hold.
//
// Generation is the restore generation this file's Seq belongs to
// (#523, ADR 0044 decision 5): 0 for a room that has never been rebuilt
// from disk, else the one restoredGeneration gave the room when it last
// was, carried forward verbatim by every later write. A file with no
// Generation field decodes it as the Go zero value, 0, which is exactly
// right for every restore point ever written before this field existed:
// those rooms had never been restored. See TestRestorePointFileFields
// for the field-drift guard this struct sits outside of
// (snapshot_drift_test.go only covers game.GameSnapshot).
type restorePointFile struct {
	Seq        uint64             `json:"seq"`
	Generation uint64             `json:"generation"`
	Snapshot   *game.GameSnapshot `json:"snapshot"`
}

// EndedTableRetention is how long an ended table's restore point brings
// it back at boot (#2919). The players stay on an ended table, looking
// at the final board, the banner and the log, until they leave it, and
// a deploy in the meantime must not take it from them. Past this age
// the file is removed instead, so boots do not rebuild finished tables
// forever.
const EndedTableRetention = 7 * 24 * time.Hour

// RemoveRestorePoint deletes this room's restore point. Called when a
// game ends on a state that cannot be written as one, so the older file
// cannot bring the table back as a live game.
func (r *Room) RemoveRestorePoint() {
	if r.dumpDir == "" {
		return
	}
	if err := os.Remove(restorePointPath(r.dumpDir, r.Game.ID)); err != nil && !os.IsNotExist(err) {
		r.log.Warn("removing restore point failed", "game_id", r.Game.ID, "err", err)
	}
}

// writeFileAtomic publishes payload at path via CreateTemp + rename,
// the same way dumpSnapshotLocked does: a crash mid-write leaves the
// previous file intact rather than a truncated one. The file is the
// parts written one after another, so a caller that assembles a file
// from pieces (encodeRestorePointLocked) need not copy them into one.
func writeFileAtomic(path string, parts ...[]byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		if tmp != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()
	for _, part := range parts {
		if _, err := tmp.Write(part); err != nil {
			return fmt.Errorf("write tmp: %w", err)
		}
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close tmp: %w", err)
	}
	tmp = nil
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("publish %s: %w", path, err)
	}
	return nil
}

// RestoreOutcome describes what happened to one restore-point file.
// Returned so the boot path can log a per-game verdict and the lobby
// can rebuild metadata only for the games that actually came back.
type RestoreOutcome struct {
	GameID  uuid.UUID
	Room    *Room // nil unless Restored
	Skipped string
	Err     error

	// Deferred is set on a game the restore pass chose NOT to bring
	// back this boot because the table-load cap was full (ADR 0148,
	// #2977). Its restore point is left on disk exactly as it was, so a
	// later boot, or the same boot with a raised cap, restores it. It is
	// neither Restored nor an error, and not Skipped (that is an ended
	// game whose file was removed).
	Deferred bool

	// Quarantined is set on a game left on disk, unread, because it was
	// busy in recent crashes (ADR 0244, crash_record.go). Like Deferred,
	// its file and its rows are untouched; unlike it, no later pass
	// brings it back until ReleaseQuarantine.
	Quarantined bool

	// Reason categorises Err for LogRestoreSummary's tally (#524), so
	// an operator can see AT A GLANCE how many abandonments were a
	// rollback (schema_too_new — expected, rolls forward and comes
	// back) versus something that needs attention. Empty unless Err
	// is set.
	Reason string

	// RestoredSeq and RestorePointAt are the seq and capture time of
	// the restore point a Restored game came back from: what the
	// previous process's shutdown record is compared against to say how
	// far the table rewound (deploy_cost.go).
	RestoredSeq    uint64
	RestorePointAt time.Time

	// AbilityShortfalls are the cards this game came back with fewer
	// catalog abilities than its restore point recorded (#522). The
	// game is restored anyway and each card is flagged as not
	// automated; this is the census of them the summary line counts.
	AbilityShortfalls []game.AbilityShortfall

	// LostStackAbilities are the abilities on this game's stack whose
	// catalog row this binary no longer has (ADR 0041 P9, the owner's
	// answer to Q3, #1497). The game is restored anyway: each item stays
	// on the stack as a manual one and its source card is flagged.
	LostStackAbilities []game.LostStackAbility
}

// Restore-abandonment reasons. See RestoreOutcome.Reason.
const (
	ReasonReadError = "read_error"
	// ReasonListError is the restore directory itself failing to list.
	// Its one outcome names no game and stands for all of them: the pass
	// learned nothing about any table.
	ReasonListError         = "list_error"
	ReasonDecodeError       = "decode_error"
	ReasonEmptySnapshot     = "empty_snapshot"
	ReasonSchemaTooNew      = "schema_too_new"
	ReasonSchemaUnsupported = "schema_unsupported"
	ReasonNotRestorable     = "not_restorable"
	ReasonUnknownEffectKey  = "unknown_effect_key"
	ReasonOther             = "other"
	// ReasonPanic is a restore that panicked (ADR 0244).
	ReasonPanic = "panic"
	// ReasonOverCapacity tags a Deferred outcome (ADR 0148).
	ReasonOverCapacity = "over_capacity"
	// ReasonQuarantined tags a Quarantined outcome (ADR 0244).
	ReasonQuarantined = "quarantined"
)

// Restored reports whether this game is live again.
func (o RestoreOutcome) Restored() bool { return o.Room != nil }

// RestoreRooms reads every restore point under the manager's dumpDir,
// rebuilds the games, and registers the resulting rooms.
//
// VERSION-SKEW POLICY, as implemented here: a file this binary does
// not understand is ABANDONED — logged loudly, left on disk, and its
// game simply does not come back. It is neither guessed at nor
// allowed to block the boot.
//
// The alternatives were considered and rejected:
//
//   - Blocking the deploy on an unreadable game makes correctness of
//     a card change hostage to whatever one table happens to be
//     holding. It converts "one game rewinds" into "nobody ships".
//   - Freezing the game read-only needs a whole second lifecycle
//     state (and a UI for it) to avoid being a table that looks live
//     and silently refuses every action.
//
// Abandonment is the honest one: the players see "game not found",
// which is exactly what they see today on every single restart, so
// the worst case of this feature is the current behaviour. The file
// is deliberately NOT deleted, so an operator can roll the binary
// back and get the game returned.
//
// Errors are never fatal: a broken restore point must not stop the
// server from starting.
func (m *RoomManager) RestoreRooms() []RestoreOutcome {
	return m.RestoreRoomsAdmitting(nil)
}

// RestoreCandidate is what the restore pass knows about a readable
// restore point before it rebuilds the game: enough for the lobby to
// decide whether the table fits under the load cap (ADR 0148).
type RestoreCandidate struct {
	GameID uuid.UUID
	State  game.State
	// TakenAt is when the restore point was captured, which is when the
	// table last committed a move: "most recently active".
	TakenAt time.Time
	// Humans and Bots count the seats (an agent's seat is a human's).
	Humans, Bots int
}

// RestoreAdmission decides which candidates the pass leaves on disk. It
// is handed every readable restore point at once, so it can rank them,
// and returns the ids to DEFER. Nil admits everything.
type RestoreAdmission func(cands []RestoreCandidate) (deferred map[uuid.UUID]bool)

// RestoreRoomsAdmitting is RestoreRooms with an admission step between
// reading the restore points and rebuilding them. A file that cannot
// be read or decoded yields its error outcome exactly as before and is
// never offered to admit. A deferred game's file is not opened again,
// not modified and not removed: that is the whole contract, because the
// alternative (ending the table) throws away a game the server simply
// had no room for yet.
func (m *RoomManager) RestoreRoomsAdmitting(admit RestoreAdmission) []RestoreOutcome {
	bm := m.takeBootMeasurement()
	out := m.restoreRoomsAdmitting(admit)
	if bm != nil {
		m.observeBoot(bm, out)
	}
	return out
}

func (m *RoomManager) restoreRoomsAdmitting(admit RestoreAdmission) []RestoreOutcome {
	if m.dumpDir == "" {
		return nil
	}
	dir := filepath.Join(m.dumpDir, "restore")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // nothing was ever written: an empty directory
		}
		m.log.Error("reading the restore directory failed; no game restored (files kept, a restart or POST /admin/capacity/restore-deferred tries again)",
			"dir", dir, "err", err)
		return []RestoreOutcome{{Err: fmt.Errorf("list %s: %w", dir, err), Reason: ReasonListError}}
	}

	type loaded struct {
		path string
		file *restorePointFile
	}
	var out []RestoreOutcome
	var files []loaded
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(dir, name)
		// The file is named after its game; a name that is not an id
		// leaves it Nil, and the contents say which game it is.
		id, _ := uuid.Parse(strings.TrimSuffix(name, ".json"))
		if m.Quarantined(id) {
			m.log.Error("restore point left on disk: the table was busy in recent crashes (look at the crash, then POST /admin/games/{id}/release-quarantine)",
				"game_id", id, "path", path)
			out = append(out, RestoreOutcome{GameID: id, Quarantined: true, Reason: ReasonQuarantined})
			continue
		}
		var file *restorePointFile
		bad := m.containRestore(id, path, func() (res RestoreOutcome) {
			file, res = m.readRestorePoint(path)
			return res
		})
		if file == nil {
			out = append(out, bad)
			continue
		}
		// A table that already has a room is live: its restore point is
		// the one it keeps writing, not a table waiting to come back. At
		// boot nothing is registered, so this only matters for the hot
		// pass (lobby.RestoreDeferred, ADR 0148's 2026-10-13 amendment),
		// where rebuilding it would replace a running room with its own
		// older self.
		if m.Get(file.Snapshot.ID) != nil {
			continue
		}
		files = append(files, loaded{path, file})
	}

	var deferred map[uuid.UUID]bool
	if admit != nil && len(files) > 0 {
		cands := make([]RestoreCandidate, 0, len(files))
		for _, f := range files {
			c := RestoreCandidate{GameID: f.file.Snapshot.ID, State: f.file.Snapshot.State, TakenAt: f.file.Snapshot.TakenAt}
			for _, seat := range f.file.Snapshot.Seats {
				if seat.IsBot {
					c.Bots++
				} else {
					c.Humans++
				}
			}
			cands = append(cands, c)
		}
		deferred = admit(cands)
	}

	for _, f := range files {
		id := f.file.Snapshot.ID
		if deferred[id] {
			m.log.Warn("restore point left on disk: the table-load cap is full (free tables and POST /admin/capacity/restore-deferred, or raise the cap and restart)",
				"game_id", id, "path", f.path, "restore_point_age", time.Since(f.file.Snapshot.TakenAt).Round(time.Second).String())
			out = append(out, RestoreOutcome{GameID: id, Deferred: true, Reason: ReasonOverCapacity})
			continue
		}
		out = append(out, m.containRestore(id, f.path, func() RestoreOutcome { return m.restoreFile(f.path, f.file) }))
	}
	return out
}

// readRestorePoint reads and decodes one restore point. It returns the
// file, or nil and the outcome that records why it could not.
func (m *RoomManager) readRestorePoint(path string) (*restorePointFile, RestoreOutcome) {
	var res RestoreOutcome

	raw, err := os.ReadFile(path)
	if err != nil {
		res.Err = fmt.Errorf("read %s: %w", path, err)
		res.Reason = ReasonReadError
		m.log.Error("restore point unreadable; game abandoned", "path", path, "err", err)
		return nil, res
	}
	var file restorePointFile
	if err := json.Unmarshal(raw, &file); err != nil {
		res.Err = fmt.Errorf("decode %s: %w", path, err)
		res.Reason = ReasonDecodeError
		m.log.Error("restore point undecodable; game abandoned", "path", path, "err", err)
		return nil, res
	}
	if file.Snapshot == nil {
		res.Err = fmt.Errorf("%s: no snapshot in file", path)
		res.Reason = ReasonEmptySnapshot
		m.log.Error("restore point empty; game abandoned", "path", path)
		return nil, res
	}
	return &file, res
}

// restoreFile rebuilds one game from a restore point already read and
// decoded by readRestorePoint, and registers its room.
func (m *RoomManager) restoreFile(path string, file *restorePointFile) RestoreOutcome {
	var res RestoreOutcome
	res.GameID = file.Snapshot.ID

	// An ended table comes back for EndedTableRetention, so the seats
	// still on it keep it across a deploy (#2919). An older one is not
	// worth rebuilding; drop the file so the next boot does not
	// reconsider it.
	if file.Snapshot.State == game.StateEnded && time.Since(file.Snapshot.TakenAt) > EndedTableRetention {
		res.Skipped = "game already ended"
		_ = os.Remove(path)
		return res
	}

	g, err := file.Snapshot.RestoreStrict()
	if err != nil {
		res.Err = err
		switch {
		case errors.Is(err, game.ErrSchemaTooNew):
			// A rollback, or a mixed-version fleet. The file stays
			// put: roll the binary forward again and the game
			// returns.
			res.Reason = ReasonSchemaTooNew
			m.log.Error("restore point written by a newer server; game abandoned (file kept for roll-forward)",
				"game_id", res.GameID, "path", path, "err", err)
		case errors.Is(err, game.ErrUnknownEffectKey):
			// ADR 0041 P4 (#1497): the file names an effect this
			// binary cannot interpret, which only a newer binary can
			// have written. The rollback case, so ErrSchemaTooNew's
			// answer: keep the file for the roll-forward.
			res.Reason = ReasonUnknownEffectKey
			m.log.Error("restore point names an effect this build cannot interpret; game abandoned (file kept for roll-forward)",
				"game_id", res.GameID, "path", path, "err", err)
		case errors.Is(err, game.ErrSchemaUnsupported):
			res.Reason = ReasonSchemaUnsupported
			m.log.Error("restore point too old to migrate; game abandoned",
				"game_id", res.GameID, "path", path, "err", err)
		case errors.Is(err, game.ErrSnapshotNotRestorable):
			// Should not happen — the writer only publishes
			// restorable captures — so this means the file predates
			// a census counter that this binary added. Loud, because
			// it is the shape of bug this whole design exists to
			// make visible.
			res.Reason = ReasonNotRestorable
			m.log.Error("restore point holds continuations this build cannot rebuild; game abandoned",
				"game_id", res.GameID, "path", path, "continuations", file.Snapshot.Continuations.Labels)
		default:
			res.Reason = ReasonOther
			m.log.Error("restore failed; game abandoned", "game_id", res.GameID, "path", path, "err", err)
		}
		return res
	}

	// A restore point can hold a hand-size discard whose number the hand
	// no longer matches, which no answer could meet. It follows the hand
	// from here, before anyone sees the table.
	g.SettleHandSizeDiscard()

	// #522: the rebuilt-parity check. A card whose catalog entry this
	// binary no longer has in full comes back anyway — the owner's
	// call on #515 is to restore the table and say so loudly, not to
	// abandon it — and restore has already flagged it as not
	// automated. Each one is an ERROR, because it is a card that will
	// silently stop doing something mid-game unless somebody looks.
	res.AbilityShortfalls = file.Snapshot.AbilityShortfalls()
	for _, sf := range res.AbilityShortfalls {
		m.log.Error("restored card has fewer catalog abilities than its restore point recorded; flagged manual for this game",
			"game_id", res.GameID,
			"card_id", sf.CardID,
			"card", sf.Name,
			"oracle_id", sf.OracleID,
			"token_key", sf.TokenKey,
			"zone", sf.Zone,
			"entry_missing", sf.EntryMissing,
			"captured", sf.Captured,
			"restored", sf.Restored,
		)
	}

	// ADR 0041 P9 / Q3 (#1497): an ability waiting on the stack whose
	// catalog row this binary cannot find. Restored as a manual item,
	// its source flagged — and one ERROR line each, naming the game,
	// the card and the row, because it will not resolve by itself.
	res.LostStackAbilities = file.Snapshot.LostStackAbilities()
	for _, la := range res.LostStackAbilities {
		m.log.Error("restored stack ability has no catalog row in this build; left on the stack to resolve by hand",
			"game_id", res.GameID,
			"item_id", la.ItemID,
			"card_id", la.CardID,
			"card", la.Card,
			"label", la.Label,
			"ability_key", la.Ref.Key,
			"ability_slot", la.Ref.Slot,
			"ability_ref", la.Ref.Ref,
			"ability_name", la.Ref.Name,
		)
	}

	room := NewRoom(g, m.log, m.dumpDir)
	room.restoreEvery = m.restorePointInterval()
	room.seq = file.Seq
	// This IS a restore: the room this process is about to serve is of a
	// later generation than the file recorded, whether the file's own
	// Generation is a real prior value or the zero-valued "never restored
	// before" default (#523, ADR 0044 decision 5). Every client dialling in gets this generation on its first
	// snapshot frame, and any client that already held a HIGHER seq
	// under a lower generation number knows — from the generation
	// change alone — that it just got rewound.
	room.generation = restoredGeneration(file.Generation, time.Now())
	room.restoredSeq = file.Seq
	// Seed the bookkeeping this restore point itself represents (#524)
	// — nothing has run yet, so the room's own last-written restore
	// point IS this file, and its age is read straight off the
	// snapshot's own capture time rather than invented.
	room.lastRestorePoint = restorePointRecord{Seq: file.Seq, At: file.Snapshot.TakenAt}
	m.Register(room)
	res.Room = room
	res.RestoredSeq = file.Seq
	res.RestorePointAt = file.Snapshot.TakenAt
	restorePointAge := time.Since(file.Snapshot.TakenAt)
	m.log.Info("game restored",
		"game_id", g.ID,
		"seq", file.Seq,
		"generation", room.generation,
		"state", file.Snapshot.State,
		"turn", file.Snapshot.Turn.Round,
		"seats", len(file.Snapshot.Seats),
		"captured_at", file.Snapshot.TakenAt,
		"restore_point_age", restorePointAge.Round(time.Second).String(),
	)
	return res
}

// restoredGeneration is the generation of a room rebuilt at `now` from a
// file of generation `file`: the time of the restore in microseconds, and
// always past the file's. The file alone cannot give it (#9638): a server
// that dies before it writes a new restore point leaves the old file, and
// the next restore would hand out the same number for a different line of
// play. Counting in the file would cost a write per table at start-up, and
// a disk that refuses it would repeat the number anyway.
//
// A client compares it as a JavaScript number, which is exact far past
// any date (2^53 microseconds is the year 2255).
func restoredGeneration(file uint64, now time.Time) uint64 {
	return max(file+1, uint64(max(now.UnixMicro(), 0)))
}

// LogRestoreSummary writes one line an operator can read after a
// deploy: how many tables came back, how many did not, and — for the
// ones that didn't — WHY, so a fleet of ordinary schema_too_new
// rollback games doesn't read the same as a fleet of decode failures
// that need attention (#524).
//
// It also sets the boot restore gauges (ADR 0123 §3,
// cmdctrl_boot_restore_games and cmdctrl_boot_restore_degraded_cards)
// from the same tally, zeros included when there was nothing to
// restore. The boot calls it once, so they are set once.
func LogRestoreSummary(log *slog.Logger, outcomes []RestoreOutcome) {
	var restored, ended, failed, deferred, quarantined, degradedGames, degradedCards int
	defer func() {
		metrics.SetBootRestore(restored, ended, failed, degradedCards)
		metrics.SetBootRestoreDeferred(deferred)
		metrics.SetBootRestoreQuarantined(quarantined)
	}()
	if len(outcomes) == 0 {
		return
	}
	reasons := map[string]int{}
	for _, o := range outcomes {
		switch {
		case o.Restored():
			restored++
		case o.Deferred:
			deferred++
		case o.Quarantined:
			quarantined++
		case o.Skipped != "":
			ended++
		default:
			failed++
			reason := o.Reason
			if reason == "" {
				reason = ReasonOther
			}
			reasons[reason]++
		}
		if n := len(o.AbilityShortfalls) + len(o.LostStackAbilities); n > 0 {
			degradedGames++
			degradedCards += n
		}
	}
	attrs := []any{"restored", restored, "ended", ended, "abandoned", failed}
	if deferred > 0 {
		attrs = append(attrs, "deferred_over_capacity", deferred)
	}
	if quarantined > 0 {
		attrs = append(attrs, "quarantined", quarantined)
	}
	if failed > 0 {
		attrs = append(attrs, "abandoned_reasons", reasons)
	}
	// #522: a restore that stripped abilities from a card is a
	// restored table, not an abandoned one, so it is counted beside
	// the verdicts rather than as one — and escalated to ERROR,
	// because each per-card line above it is one.
	if degradedCards > 0 {
		attrs = append(attrs, "games_with_lost_abilities", degradedGames, "cards_with_lost_abilities", degradedCards)
		log.Error("restore pass complete; some cards came back with fewer abilities than captured", attrs...)
		return
	}
	log.Info("restore pass complete", attrs...)
}
