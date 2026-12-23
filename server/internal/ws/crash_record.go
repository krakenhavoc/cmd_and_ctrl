package ws

// crash_record.go is for the crashes no recover can catch (ADR 0244
// decision 4, #7507): a stack overflow, an out-of-memory kill, a
// concurrent map write. The process is gone and cannot say whose fault
// it was, so it says beforehand: while a table's code runs, an empty
// file named after the table sits in <dumpDir>/busy. What is left there
// after a crash is the tables that were busy at the instant of it.
//
// The boot reads those files as one crash, adds it to the crash record,
// and quarantines a table named in crashesToQuarantine of the last
// crashesKept: its restore point stays on disk, unread, and its rows
// stay as they are. That is what stops the loop in which a table brings
// the server down, comes back with it and brings it down again until
// systemd stops trying (10 starts in 600 s).
//
// A quarantine is lifted only by hand (ReleaseQuarantine). It does not
// run out: the table is no less likely to crash the server next week.
//
// The files are never synced. They have to outlive the process, not the
// machine. They cost a create and an unlink per guarded call, beside the
// two files every commit already writes. Off when the room writes no
// files, and when containment is off (tests, the arena).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
)

const (
	// crashesKept is how many crashes the record remembers.
	crashesKept = 3
	// crashesToQuarantine is how many of those name a table before a
	// boot leaves it on disk. One is not enough: every table with a bot
	// thinking at that instant is named too.
	crashesToQuarantine = 2
	// crashMaxAge is when a crash stops counting, so two unrelated ones
	// months apart do not add up.
	crashMaxAge = 7 * 24 * time.Hour
)

func busyDir(dumpDir string) string { return filepath.Join(dumpDir, "busy") }

func crashRecordPath(dumpDir string) string { return filepath.Join(dumpDir, "crash-record.json") }

// crashRecord is the file at crashRecordPath.
type crashRecord struct {
	// Crashes are the newest crashes that named a table, oldest first.
	Crashes []crashEntry `json:"crashes,omitempty"`
	// Quarantined is when each quarantined table was set aside.
	Quarantined map[uuid.UUID]time.Time `json:"quarantined,omitempty"`
}

type crashEntry struct {
	// At is when the boot after the crash read it.
	At    time.Time   `json:"at"`
	Games []uuid.UUID `json:"games"`
}

// note adds a crash that found games busy, and returns the tables it
// newly quarantines.
func (c *crashRecord) note(now time.Time, games []uuid.UUID) (fresh []uuid.UUID) {
	c.Crashes = slices.DeleteFunc(c.Crashes, func(e crashEntry) bool { return now.Sub(e.At) > crashMaxAge })
	c.Crashes = append(c.Crashes, crashEntry{At: now, Games: games})
	if n := len(c.Crashes) - crashesKept; n > 0 {
		c.Crashes = slices.Delete(c.Crashes, 0, n)
	}
	for _, id := range games {
		if _, already := c.Quarantined[id]; already {
			continue
		}
		named := 0
		for _, e := range c.Crashes {
			if slices.Contains(e.Games, id) {
				named++
			}
		}
		if named >= crashesToQuarantine {
			if c.Quarantined == nil {
				c.Quarantined = map[uuid.UUID]time.Time{}
			}
			c.Quarantined[id] = now
			fresh = append(fresh, id)
		}
	}
	return fresh
}

// forget drops everything the record says about a table and reports
// whether it was quarantined.
func (c *crashRecord) forget(id uuid.UUID) (was, changed bool) {
	_, was = c.Quarantined[id]
	delete(c.Quarantined, id)
	changed = was
	for i := range c.Crashes {
		e := &c.Crashes[i]
		if slices.Contains(e.Games, id) {
			e.Games = slices.DeleteFunc(e.Games, func(g uuid.UUID) bool { return g == id })
			changed = true
		}
	}
	c.Crashes = slices.DeleteFunc(c.Crashes, func(e crashEntry) bool { return len(e.Games) == 0 })
	return was, changed
}

// markBusy leaves a table's marker until the func it returns is called.
// A failure is not reported: the marker is a hint for a crash that will
// probably not happen, and a failing disk is loud enough elsewhere.
func markBusy(dumpDir string, id uuid.UUID) (done func()) {
	if dumpDir == "" || id == uuid.Nil || !contain.Enabled() {
		return func() {}
	}
	path := filepath.Join(busyDir(dumpDir), id.String())
	err := touch(path)
	if os.IsNotExist(err) {
		if os.MkdirAll(busyDir(dumpDir), 0o755) == nil {
			_ = touch(path)
		}
	}
	return func() { _ = os.Remove(path) }
}

func touch(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// busyCount is how many guarded calls a room is in, across goroutines (a
// commit under r.mu, a bot runner thinking beside it): the marker is
// there while it is above zero.
type busyCount struct {
	mu   sync.Mutex
	n    int
	done func()
}

// Busy marks the table busy until the func it returns is called. For
// work on the table outside the room's own methods that could take the
// process down: a bot's enumeration and its search. Not for a wait (a
// model's reply), which would name this table in somebody else's crash.
func (r *Room) Busy() (done func()) {
	if r.dumpDir == "" || !contain.Enabled() {
		return func() {}
	}
	b := &r.busy
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.n++; b.n == 1 {
		b.done = markBusy(r.dumpDir, r.id)
	}
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.n--; b.n == 0 {
			b.done()
		}
	}
}

// readCrashes is the boot's half: it takes in the markers the previous
// process left, updates the crash record, and holds the quarantined
// tables for the restore pass. graceful says the previous process wrote
// its shutdown record, so whatever it left was a move cut off by a
// deploy, not a crash. Called once, before the boot's restore pass.
func (m *RoomManager) readCrashes(graceful bool, now time.Time) {
	if m.dumpDir == "" {
		return
	}
	rec := m.loadCrashRecord()
	left := m.busyLeft()
	defer func() {
		m.mu.Lock()
		m.crashes = rec
		m.mu.Unlock()
	}()
	if len(left) > 0 && !graceful {
		fresh := rec.note(now, left)
		m.log.Error("the previous process died without shutting down; these tables were busy at that moment",
			"games", left, "newly_quarantined", fresh)
		// The record first: a boot that dies between the two counts the
		// crash twice, which is the safe way round.
		if err := m.saveCrashRecord(rec); err != nil {
			m.log.Error("crash record not written; the next boot reads these markers again", "err", err)
			return
		}
	}
	for _, id := range left {
		if err := os.Remove(filepath.Join(busyDir(m.dumpDir), id.String())); err != nil {
			m.log.Warn("removing a busy marker failed", "game_id", id, "err", err)
		}
	}
}

// busyLeft lists the tables with a marker on disk.
func (m *RoomManager) busyLeft() []uuid.UUID {
	entries, err := os.ReadDir(busyDir(m.dumpDir))
	if err != nil {
		if !os.IsNotExist(err) {
			m.log.Warn("reading the busy markers failed", "err", err)
		}
		return nil
	}
	var out []uuid.UUID
	for _, e := range entries {
		if id, err := uuid.Parse(e.Name()); err == nil && !e.IsDir() {
			out = append(out, id)
		}
	}
	return out
}

// loadCrashRecord reads the record; a missing or unreadable one is
// empty. An unreadable one is kept aside, not overwritten.
func (m *RoomManager) loadCrashRecord() crashRecord {
	var rec crashRecord
	path := crashRecordPath(m.dumpDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			m.log.Error("crash record unreadable; no table is quarantined this boot", "path", path, "err", err)
		}
		return rec
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		m.log.Error("crash record not understood; no table is quarantined this boot (kept as .bad)", "path", path, "err", err)
		_ = os.Rename(path, path+".bad")
		return crashRecord{}
	}
	return rec
}

func (m *RoomManager) saveCrashRecord(rec crashRecord) error {
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return writeFileAtomic(crashRecordPath(m.dumpDir), raw)
}

// Quarantined reports whether a table is being left on disk because it
// was busy in recent crashes.
func (m *RoomManager) Quarantined(id uuid.UUID) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.crashes.Quarantined[id]
	return ok
}

// ReleaseQuarantine lets a table come back at the next restore pass and
// clears it from the crash record, so it starts with a clean slate. It
// reports whether the table was quarantined.
func (m *RoomManager) ReleaseQuarantine(id uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	was, changed := m.crashes.forget(id)
	if !changed {
		return was, nil
	}
	return was, m.saveCrashRecord(m.crashes)
}

// forgetCrashes is ReleaseQuarantine for a table that is gone for good.
func (m *RoomManager) forgetCrashes(id uuid.UUID) {
	if _, err := m.ReleaseQuarantine(id); err != nil {
		m.log.Warn("crash record not updated for a deleted table", "game_id", id, "err", err)
	}
}
