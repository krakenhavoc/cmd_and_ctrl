package lobby

// persist.go keeps the lobby's half of a game where a restart can find
// it, so that a restored game.Game is actually reachable.
//
// The engine snapshot (internal/game/snapshot.go) rebuilds the table.
// It does not rebuild the INVITE, and without one a restored game is a
// room nobody can open. Signed sessions survive a restart
// (auth.HMACAuthenticator, #517), but a player whose token is gone —
// cleared storage, a new device, an expired TTL, or a server running
// without CMDCTRL_SESSION_KEY — re-authenticates through the invite
// link, so that link has to keep working.
//
// Until S34 that half lived in <dumpDir>/lobby/<id>.json (ADR 0041).
// ADR 0051 decision 4 moved it into the games / seats / invites tables
// behind the Store seam (store.go); the engine's own files —
// restore/, replays/, games/ — stay on disk and are not touched here.
//
// What the rows do NOT hold is the invite plaintext. invites keeps the
// SHA-256 of each token. The plaintext lives in the gameEntry of the
// process that minted it, so the create response and GET /games/{id}
// (admin, seated players) can still show the link. After a restart
// only the hash is left: every link keeps working, and the tokens are
// no longer displayable (docs/lobby.md).
//
// Write failures are logged, never returned, except at Create: losing
// a seat row costs a stale seat list after the next deploy, while
// failing the player's join costs them the game. Create is different
// because an invite that never reached the store cannot be redeemed at
// all, even in the same process.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// storeTimeout bounds one store call. The store is a local SQLite file
// (or a map), so this only matters if the disk has stopped answering.
const storeTimeout = 5 * time.Second

func storeCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), storeTimeout)
}

// legacyMetaPath is where ADR 0041 kept one game's lobby metadata.
// Read only by the importer (import.go) and reaped by Delete.
func legacyMetaPath(dumpDir string, id uuid.UUID) string {
	return filepath.Join(dumpDir, "lobby", id.String()+".json")
}

// dumpDir returns the data root, or "" when persistence is disabled.
// Sourced from the RoomManager so there is exactly one knob
// (CMDCTRL_DATA_DIR) rather than two that can disagree.
func (l *Lobby) dumpDir() string {
	if l.mgr == nil {
		return ""
	}
	return l.mgr.DumpDir()
}

// seatRecords projects the seat list onto seats rows.
func seatRecords(seats []SeatInfo) []SeatRecord {
	out := make([]SeatRecord, 0, len(seats))
	for _, s := range seats {
		rec := SeatRecord{
			Seat:      s.Seat,
			PlayerID:  s.PlayerID,
			UserID:    s.UserID,
			GuestName: s.Name,
			DeckID:    s.DeckID,
			DeckName:  s.deckNameOnRecord(),
			DeckPower: s.DeckPower,
		}
		// A Discord seat with no users row yet (no database when it
		// was claimed, or a seat imported from lobby/*.json) waits on
		// its snowflake. A linked seat never does: the two columns are
		// never both set.
		if s.UserID == "" {
			rec.PendingDiscordID = s.DiscordID
		}
		if s.IsBot {
			rec.BotTier = s.BotTier
			// ADR 0182: whose own model key the seat runs on, so a
			// restart brings it back on the same key.
			if s.BotKeyOwner != uuid.Nil {
				rec.BotKeyUserID = s.BotKeyOwner.String()
				rec.BotKeyModel = s.BotKeyModel
			}
		}
		// ADR 0124 §6: the agent badge gets a column, so a table whose
		// restore point is gone still shows its agent seat as one.
		// NormalizeAgentClient is idempotent, and turns an empty name
		// into "unknown": an agent's column is never empty.
		if s.IsAgent {
			rec.AgentClient = NormalizeAgentClient(s.AgentClient)
		}
		// ADR 0177 §4: a bot standing in for an away player comes back
		// after a restart with the table's other bots.
		if s.StandIn != "" {
			rec.StandIn = s.StandIn
			rec.StandInSince = s.StandInSince
		}
		out = append(out, rec)
	}
	return out
}

// gameRecordLocked projects an entry onto its games row. Callers hold
// l.mu.
func gameRecordLocked(entry *gameEntry) GameRecord {
	rec := GameRecord{
		ID:         entry.meta.ID,
		Name:       entry.meta.Name,
		CreatedBy:  entry.createdBy,
		State:      entry.meta.State,
		CreatedAt:  entry.meta.CreatedAt,
		StartedAt:  entry.startedAt,
		EndedAt:    entry.endedAt,
		ArchivedAt: entry.meta.ArchivedAt,
		WinnerSeat: entry.winnerSeat,
		Outcome:    entry.outcome,
		// ADR 0075 §2.1. syncHostLocked keeps HostPlayerID equal to the
		// room's effective host before any write that matters.
		HostPlayerID:  entry.meta.HostPlayerID,
		HostDiscordID: entry.meta.HostDiscordID,
		// ADR 0159 §5.
		VoiceRoom:      entry.meta.VoiceRoom,
		VoiceChannelID: entry.voiceChannelID,
		// ADR 0161 §6.
		LFG:          entry.meta.LFG,
		LFGMessageID: entry.lfgMessageID,
		// ADR 0174 §1.
		Results: entry.meta.Results,
		// ADR 0213 §8.
		FriendsJoin:  entry.meta.FriendsJoin,
		FriendsWatch: entry.meta.FriendsWatch,
		// ADR 0211 §1, §4. A nil LastActiveAt leaves the stored one.
		LastActiveAt: entry.lastActiveStored,
		ClosedReason: entry.closedReason,
	}
	return rec
}

// persistSeatsLocked writes the entry's seat list. Called from the
// mutations that change it: Join, SetDeck, AddBot, RemoveBot.
//
// It runs under l.mu, like the file write it replaces: a handful of
// small writes over a game's whole lifetime, and deferring it would
// mean threading a thunk through every call site for no gain.
func (l *Lobby) persistSeatsLocked(entry *gameEntry) {
	if entry.practice {
		return // practice.go: a practice table has no rows
	}
	l.voiceChangedLocked(entry)
	l.lfgChangedLocked(entry)
	ctx, cancel := storeCtx()
	defer cancel()
	if err := l.store.ReplaceSeats(ctx, entry.meta.ID, seatRecords(entry.meta.Players)); err != nil {
		slog.Default().Warn("persist lobby seats failed", "game_id", entry.meta.ID, "err", err)
	}
}

// persistGameLocked writes the entry's games row. Called when the
// lifecycle columns change: Start, archive/unarchive, and whenever
// syncStateLocked observes a transition.
func (l *Lobby) persistGameLocked(entry *gameEntry) {
	if entry.practice {
		return // practice.go: a practice table has no rows
	}
	l.voiceChangedLocked(entry)
	l.lfgChangedLocked(entry)
	ctx, cancel := storeCtx()
	defer cancel()
	if err := l.store.UpdateGame(ctx, gameRecordLocked(entry)); err != nil {
		slog.Default().Warn("persist lobby game failed", "game_id", entry.meta.ID, "err", err)
	}
}

// persistGameLocked is also how the host columns (ADR 0075 §2.1) are
// written: by syncHostLocked when hosting moves, and by Join /
// TransferHost when a pending named host is spent.
//
// syncStateLocked copies the engine's lifecycle state onto the entry
// and, when it moved, onto the games row: started_at on the first
// sight of active, ended_at, winner_seat and outcome on the first
// sight of ended. The engine is authoritative; meta.State is a cache of it.
//
// The lobby sees a transition wherever it already reads the live
// state — Start, Get, List, restore — and through watchEnd, which is
// how a game that ends over the WebSocket (concede, a state-based
// loss) gets its ended_at without anybody opening the lobby.
func (l *Lobby) syncStateLocked(entry *gameEntry) {
	if entry.room.ClosedByPanic() {
		// ADR 0244: the game stopped half way through a change. What it
		// says now is not recorded; the row stays as it was.
		return
	}
	// The format rides the engine's settings, which a restart restores
	// from the snapshot; the meta's copy is refreshed wherever the
	// state is (ADR 0222 §1).
	syncFormatLocked(entry)
	if closeGapsLocked(entry) {
		l.persistSeatsLocked(entry)
	}
	// The count is read before the state: an undo between the two is
	// seen by the next sync, which its commit wakes watchEnd for.
	reopens := entry.room.Reopens()
	live := entry.room.Game.CurrentState()
	cleared := false
	if entry.endedAt != nil && (reopens != entry.reopens || live != game.StateEnded) {
		l.clearEndLocked(entry)
		cleared = true
	}
	entry.reopens = reopens
	if !cleared && string(live) == entry.meta.State && (live != game.StateEnded || entry.endedAt != nil) {
		return
	}
	now := time.Now().UTC()
	entry.meta.State = string(live)
	if (live == game.StateActive || live == game.StateEnded) && entry.startedAt == nil && entry.startedKnown {
		entry.startedAt = &now
		l.recordStartLocked(entry)
	}
	if live == game.StateEnded && entry.endedAt == nil {
		entry.endedAt = &now
		if seat, ok := entry.room.Game.WinnerSeat(); ok {
			entry.winnerSeat = &seat
		}
		entry.outcome = entry.room.Game.OutcomeKind()
		l.recordEndLocked(entry, metrics.EndOutcome(entry.outcome), now)
		l.armRematchReleaseLocked(entry)
		// The row must carry its outcome before the record that
		// references it is written (ADR 0165 §2).
		l.persistGameLocked(entry)
		l.recordStatsLocked(entry)
		// ADR 0163 §5: after the row has its outcome, so the push
		// counts this game.
		l.linkedRolesEndedLocked(entry)
		return
	}
	l.persistGameLocked(entry)
}

// clearEndLocked forgets a recorded ending the admin undid (ADR 0057,
// amended by #7897): the columns, the statistics and, in Discord, the
// posted result. The next ending is then recorded like a first one. Its
// caller writes the row. Callers hold l.mu.
func (l *Lobby) clearEndLocked(entry *gameEntry) {
	entry.endedAt, entry.winnerSeat, entry.outcome = nil, nil, ""
	if entry.rematchTimer != nil {
		// The kept decks are released after the ending that stands.
		entry.rematchTimer.Stop()
		entry.rematchTimer = nil
	}
	l.withdrawStatsLocked(entry)
}

// watchEnd follows one room and records its game's end. It rides
// Room.Subscribe, the wake the bot runners already use, and exits when
// the entry is dropped (stop is closed). It outlives the end, because the
// admin can undo past it and the game can then end again. Started for every game that becomes active in this process
// or comes back active from a restore point.
//
// It is also the between-games timer of a table playing a match (ADR
// 0222 §3): while the sideboarding window is open it sleeps no longer
// than the window's deadline, and begins the next game when that
// comes. A table that came back from a restore point in the middle of
// sideboarding is given time for its players to come back first.
func (l *Lobby) watchEnd(entry *gameEntry) {
	wake, unsubscribe := entry.room.Subscribe()
	defer unsubscribe()
	entry.room.Game.ExtendSideboarding(time.Now())
	var reopens int64
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		if entry.room.ClosedByPanic() {
			return
		}
		if n := entry.room.Reopens(); n != reopens || entry.room.Game.CurrentState() == game.StateEnded {
			reopens = n
			l.syncState(entry)
		}
		var due <-chan time.Time
		if deadline, open := entry.room.Game.SideboardingDeadline(); open {
			// A zero deadline is a window everyone is ready for (two
			// bot seats), which ends now.
			wait := time.Duration(0)
			if !deadline.IsZero() {
				wait = time.Until(deadline)
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(max(wait, 0))
			due = timer.C
		}
		select {
		case <-wake:
		case <-due:
			l.advanceMatch(entry)
		case <-entry.stop:
			return
		}
	}
}

// syncState is syncStateLocked for an entry still in the registry.
func (l *Lobby) syncState(entry *gameEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.games[entry.meta.ID] == entry {
		l.syncStateLocked(entry)
	}
}

// errMatchNotDue stops advanceMatch's commit when the sideboarding
// window is not over after all: a player readied up, or took it back,
// while the timer fired.
var errMatchNotDue = errors.New("lobby: the next game of the match is not due")

// advanceMatch begins the next game of a table's match once its
// sideboarding window is over (ADR 0222 §3), and sends the new game to
// everyone at the table. The start of a game is not taken back, so the
// commit mints no undo entry.
func (l *Lobby) advanceMatch(entry *gameEntry) {
	view, seq, err := entry.room.ApplyExternal(func() error {
		if !entry.room.Game.AdvanceMatch(time.Now()) {
			return errMatchNotDue
		}
		return nil
	})
	if err != nil {
		return
	}
	l.mu.Lock()
	b := l.broadcast
	l.mu.Unlock()
	if b != nil {
		b.BroadcastState(entry.meta.ID, seq, view)
	}
}

// startWatchLocked launches watchEnd once per entry. Callers hold l.mu.
func (l *Lobby) startWatchLocked(entry *gameEntry) {
	if entry.watching {
		return
	}
	entry.watching = true
	done := make(chan struct{})
	entry.watchDone = done
	go func() {
		defer close(done)
		l.watchContained(entry, func() { l.watchEnd(entry) })
	}()
}

// dropEntryLocked removes an entry from the registry and stops its
// watcher. Callers hold l.mu.
func (l *Lobby) dropEntryLocked(id uuid.UUID) {
	if e, ok := l.games[id]; ok {
		close(e.stop)
		delete(l.games, id)
		// ADR 0159 §2: a deleted table's room goes with it.
		if l.voice != nil && !e.practice {
			l.voice.notify(id)
		}
		// ADR 0161 §4: and its #lfg post.
		l.lfgChangedLocked(e)
	}
}

// removeLegacyMeta reaps a deleted game's ADR 0041 file and the
// importer's renamed copy of it. Only Delete does this; the importer
// itself never removes a file.
func (l *Lobby) removeLegacyMeta(id uuid.UUID) {
	dir := l.dumpDir()
	if dir == "" {
		return
	}
	base := legacyMetaPath(dir, id)
	for _, p := range []string{base, base + importedSuffix} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			slog.Default().Warn("removing legacy lobby metadata failed", "path", p, "err", err)
		}
	}
}

// legacyImporter is implemented by a Store that can take in ADR 0041's
// lobby/*.json files. SQLStore does; the memory store has nowhere to
// put them.
type legacyImporter interface {
	ImportLegacyLobby(ctx context.Context, dumpDir string, log *slog.Logger) (ImportResult, error)
}

// RestoreFromDisk rebuilds the lobby from what the last process left
// behind. Call it once at boot, before the server starts serving.
//
// Order:
//
//  1. Import any ADR 0041 lobby/*.json into the store (import.go), so
//     the first boot of this binary finds metadata for games the old
//     one was running.
//  2. RoomManager.RestoreRoomsAdmitting decides WHICH games come back,
//     applying the version-skew policy (see ws/persist.go) and the
//     table-load cap (restore_capacity.go, ADR 0148): a table there is
//     no room for is DEFERRED, its restore point and rows left exactly
//     as they were, so a boot after a crash cannot rebuild the load that
//     caused it.
//  3. Each restored room is paired with its games and seats rows. A
//     room with no row is dropped and unregistered — a game nobody
//     can produce an invite for is not a game. A room whose rows could
//     not be READ is only set aside: its files and rows stay for the
//     next pass.
//  4. Any unfinished row still without a room is marked ended.
//
// Rows whose game did not come back are kept, and so is a finished
// game's: it has no restore point by design (ws.Room drops it at the
// end) and its row is the history "my games" reads (ADR 0051 decision
// 4). But a row still saying lobby or active with no room behind it is
// a table nobody can reach, so step 4 marks it ended (#2987): the
// process died before the table's first restore point was written, or
// the file was unusable, or it would not pair with its row. The one
// exception is a restore point left on disk for a roll-forward
// (schema_too_new, unknown_effect_key), whose row is left alone. And no
// row is closed on a boot that could not read a restore point, or could
// not list the directory: any row may be the one it missed.
//
// A store that is not durable has no metadata to pair with, so the
// restore is skipped and the restore points are left untouched on
// disk for a boot that has one.
//
// Returns the number of games that came back.
func (l *Lobby) RestoreFromDisk(log *slog.Logger) int {
	if log == nil {
		log = slog.Default()
	}
	dir := l.dumpDir()
	if dir == "" {
		return 0
	}
	if !l.store.Durable() {
		log.Warn("lobby has no durable store; not restoring games (restore points left on disk)")
		return 0
	}
	if imp, ok := l.store.(legacyImporter); ok {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		res, err := imp.ImportLegacyLobby(ctx, dir, log)
		cancel()
		if err != nil {
			// Carrying on would drop every restored room whose
			// metadata is still in an unimported file. Skip the
			// restore instead: nothing is deleted, and the next boot
			// retries the import.
			log.Error("importing lobby/*.json failed; not restoring games this boot (nothing was deleted)", "err", err)
			return 0
		}
		if res.Imported > 0 || res.AlreadyPresent > 0 || res.Skipped > 0 {
			log.Info("imported legacy lobby metadata into the database",
				"imported", res.Imported, "already_present", res.AlreadyPresent, "skipped", res.Skipped)
		}
	}

	outcomes := l.mgr.RestoreRoomsAdmitting(l.restoreAdmission(log))
	ws.LogRestoreSummary(log, outcomes)

	restored := 0
	// Games whose restore point stays on disk for a roll-forward keep
	// their rows as they are; so does every row if a file, or the whole
	// directory, could not be read at all (it names no game, so no row
	// can be ruled out).
	keep := map[uuid.UUID]bool{}
	unattributable := false
	for _, o := range outcomes {
		if keepsRestorePointForRollForward(o) || o.Deferred || o.Quarantined || o.Reason == ws.ReasonPanic {
			// A deferred table (the load cap, ADR 0148) is the same
			// promise as a roll-forward one: its file stays on disk and
			// its row stays as it is, for a boot that has room. So are
			// a quarantined table and one whose restore panicked (ADR
			// 0244): a release, or a binary with the bug fixed, brings
			// it back.
			keep[o.GameID] = true
		}
		if o.Reason == ws.ReasonReadError || o.Reason == ws.ReasonListError || (o.Reason == ws.ReasonPanic && o.GameID == uuid.Nil) {
			unattributable = true
		}
		if !o.Restored() {
			continue
		}
		adopted, kept := l.adoptContained(log, o)
		if adopted {
			restored++
		}
		if kept {
			keep[o.GameID] = true
		}
	}

	// Whatever the database calls unfinished and the lobby does not
	// hold now is unreachable: retire the row (#2987).
	if unattributable {
		log.Warn("restore points could not be read; leaving unrestored game rows as they are this boot")
	} else if n := l.closeUnresidentRows(log, keep); n > 0 {
		log.Warn("closed game rows the restore pass did not bring back", "games", n)
	}

	if restored > 0 {
		log.Info("lobby restored from disk", "games", restored)
	}
	return restored
}

// adoptRestored pairs one restored room with its games and seats rows,
// registers the table in the lobby, and relaunches its bot runners. It
// is the second half of a restore, shared by the boot pass
// (RestoreFromDisk) and the hot pass (RestoreDeferred).
//
// A room with no games row is dropped, files and all. Any other failure
// to load the rows says nothing about the table, only that the database
// did not answer, so the room is let go with its files untouched and
// kept is true: the row must stay as it is, and the next pass tries
// again.
func (l *Lobby) adoptRestored(log *slog.Logger, o ws.RestoreOutcome) (adopted, kept bool) {
	entry, err := l.loadEntry(o.GameID, o.Room)
	if errors.Is(err, ErrStoreNotFound) {
		log.Error("restored game has no lobby metadata; dropping it (nobody could be invited back in)",
			"game_id", o.GameID, "err", err)
		l.mgr.Delete(o.GameID)
		return false, false
	}
	if err != nil {
		log.Error("restored game's lobby metadata could not be read; its files are kept, and a restart or POST /admin/capacity/restore-deferred tries again",
			"game_id", o.GameID, "err", err)
		l.mgr.Release(o.GameID)
		return false, true
	}

	// The host rides the games row, not the engine snapshot; hand it
	// back to the room so is_host and the host gates survive the
	// restart (ADR 0075 §2.1).
	o.Room.SetHost(entry.meta.HostPlayerID)
	startBots, startStandIns := l.registerRestored(entry)
	if startBots != nil {
		startBots()
		log.Info("relaunched bot runners for a restored game", "game_id", o.GameID)
	}
	if startStandIns != nil {
		startStandIns()
		log.Info("relaunched stand-in runners for a restored game", "game_id", o.GameID)
	}
	return true, false
}

// registerRestored puts a restored entry in the registry and returns
// what starts its bots and stand-ins, nil for none, to run after l.mu is
// released.
func (l *Lobby) registerRestored(entry *gameEntry) (startBots, startStandIns func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// ADR 0177 §4: the room learns which seats a bot plays for their
	// person, so the mark and the action gate survive the restart.
	markStandInsLocked(entry)
	l.games[entry.meta.ID] = entry
	// The engine is authoritative for lifecycle state; the row can
	// be stale if the process died between the two writes.
	l.syncStateLocked(entry)
	l.syncHostLocked(entry)
	// #9637: a started table's decks were only in memory (ADR 0164 §4), so
	// OfferRematch would refuse it. A table still in the lobby keeps them
	// when it starts.
	if entry.room.Game.CurrentState() != game.StateLobby {
		entry.room.SetRematchUnavailable(true)
	}
	// Bot seats do not come back on their own. The seat itself is
	// carried — Player.IsBot / BotTier ride the engine snapshot
	// and seats.bot_tier rides the row — but the runner was a
	// goroutine in the process that died, so an active game with a
	// bot seat would otherwise resume with the bot's chair occupied
	// and nobody in it, and the table would hang the first time
	// priority reached it. Relaunch here, under the same guard
	// Start uses.
	// An archived table is retired: it is hidden from the listing
	// and SetArchived stopped its runners on the way out. Booting
	// them again here would resurrect exactly the goroutines
	// archiving exists to stop.
	if entry.room.Game.CurrentState() == game.StateActive {
		l.startWatchLocked(entry)
		if !entry.meta.Archived() {
			startBots = l.botStartLocked(entry)
			startStandIns = l.standInStartLocked(entry)
		}
	}
	return startBots, startStandIns
}

// loadEntry rebuilds one restored game's lobby entry from its rows and
// its engine players.
//
// The rows hold what ADR 0051 decision 4 gives a column. The rest of
// SeatInfo — whether a real deck is loaded, the Discord avatar and
// display name, the curated bot deck, the agent badge (ADR 0122 §7),
// the deck's commanders (ADR 0212 phase B2) — rides the engine
// snapshot on game.Player already, so it is read back from there
// rather than duplicated into seats.
//
// The agent badge also has a column since migration 0010 (ADR 0124
// §6), for the admin views of a table whose restore point is gone.
// The engine stays the authority here: the column is read only for a
// seat whose engine player is missing, which cannot happen today.
func (l *Lobby) loadEntry(id uuid.UUID, room *ws.Room) (*gameEntry, error) {
	ctx, cancel := storeCtx()
	defer cancel()
	rec, seats, err := l.store.LoadGame(ctx, id)
	if err != nil {
		if errors.Is(err, ErrStoreNotFound) {
			return nil, fmt.Errorf("no games row: %w", err)
		}
		return nil, err
	}
	meta := GameMeta{
		ID:         id,
		Name:       rec.Name,
		CreatedAt:  rec.CreatedAt,
		Players:    make([]SeatInfo, 0, len(seats)),
		State:      rec.State,
		ArchivedAt: rec.ArchivedAt,
		// The host (ADR 0075 §2.1). RestoreFromDisk hands it back to
		// the room, which decides whether it still stands.
		HostPlayerID:  rec.HostPlayerID,
		HostDiscordID: rec.HostDiscordID,
		// ADR 0159 §5: the host's choice survives a restart.
		VoiceRoom: rec.VoiceRoom,
		// ADR 0161 §6: and the #lfg choice. The manager reports the
		// post's status once it has looked.
		LFG: rec.LFG,
		// ADR 0174 §1: and the results opt-in.
		Results: rec.Results,
		// ADR 0213 §8: and the friends settings.
		FriendsJoin:  rec.FriendsJoin,
		FriendsWatch: rec.FriendsWatch,
		// CreatedBy (#1098): rec.CreatedBy is "" for an admin-created
		// or file-imported game (Nil, matching CreateWith), and a
		// stored UUID otherwise. A row somehow holding something
		// unparseable falls back to Nil — "no creator" is the safe
		// reading, not a load failure.
		CreatedBy: parseUUIDOrNil(rec.CreatedBy),
	}
	for _, s := range seats {
		info := SeatInfo{
			PlayerID:  s.PlayerID,
			Name:      s.GuestName,
			Seat:      s.Seat,
			DeckID:    s.DeckID,
			DeckPower: s.DeckPower,
			UserID:    s.UserID,
			DiscordID: s.PendingDiscordID,
			IsBot:     s.BotTier != "",
			BotTier:   s.BotTier,
			// The own-key binding rides the row only (ADR 0182).
			BotKeyOwner: parseUUIDOrNil(s.BotKeyUserID),
			BotKeyModel: s.BotKeyModel,
			// ADR 0177 §4.
			StandIn:      s.StandIn,
			StandInSince: s.StandInSince,
		}
		info.readDeckName(l.cardIndex.Load(), s.DeckName)
		info.BotOwnKey = info.BotKeyOwner != uuid.Nil
		if p := room.Game.PlayerByID(s.PlayerID); p != nil {
			info.DeckUploaded = p.DeckImported
			// ADR 0212 phase B2: the seat's commanders are the game's
			// own commander cards, read back from the restored game
			// like the rest of the deck rather than kept in a column
			// (seat_commanders.go). A placeholder deck has none.
			if p.DeckImported {
				info.commanders = l.commandersOf(room.Game.CommandersOf(s.PlayerID))
				// S10-03: the table's secret commanders, read back from
				// the game like the commanders themselves.
				info.secretCommanders = room.Game.SecretCommanders()
			}
			if p.DiscordID != "" {
				info.DiscordID = p.DiscordID
			}
			info.DiscordAvatarHash = p.DiscordAvatarHash
			info.DisplayName = p.DisplayName
			if p.IsBot {
				info.IsBot = true
				info.BotTier = p.BotTier
				info.BotDeck = p.BotDeck
			}
			if p.Agent {
				info.IsAgent = true
				info.AgentClient = p.AgentClient
			}
		} else if s.AgentClient != "" {
			info.IsAgent = true
			info.AgentClient = s.AgentClient
		}
		// The playmat is the account's, not the snapshot's (ADR 0128):
		// a restored seat is stamped from the account again.
		if !info.IsBot && !info.IsAgent && s.UserID != "" {
			l.bindPlaymat(room, s.PlayerID, parseUUIDOrNil(s.UserID))
		}
		meta.Players = append(meta.Players, info)
	}
	entry := &gameEntry{
		meta:       meta,
		room:       room,
		stop:       make(chan struct{}),
		createdBy:  rec.CreatedBy,
		startedAt:  rec.StartedAt,
		endedAt:    rec.EndedAt,
		winnerSeat: rec.WinnerSeat,
		outcome:    rec.Outcome,
		// A game imported from lobby/*.json, or one that was already
		// running when this binary first booted, has no start time on
		// record. Stamping "now" on it would be a made-up date.
		startedKnown: rec.State == string(game.StateLobby),
		// The previous process counted an end it recorded, or an
		// archive (metrics.go).
		endCounted: rec.EndedAt != nil || rec.ArchivedAt != nil,
		// The identities this table refused to seat again (blocks.go).
		blocks: l.loadBlocks(id),
		// ADR 0159 §5: the voice manager adopts it if the channel is
		// still in the category.
		voiceChannelID: rec.VoiceChannelID,
		// ADR 0161 §6: the LFG manager's boot pass adopts it.
		lfgMessageID: rec.LFGMessageID,
		// ADR 0211 §1, §3: the idle clocks. A row with no last
		// activity (every table that existed before migration 0031)
		// starts its clock now, so the first deploy closes nothing at
		// once; and nothing is closed within an hour of coming back.
		lastActiveStored: rec.LastActiveAt,
		closedReason:     rec.ClosedReason,
		residentSince:    l.idleNow(),
	}
	if rec.LastActiveAt == nil {
		entry.lastTouched = entry.residentSince
	}
	l.restampVoice(entry)
	return entry, nil
}
