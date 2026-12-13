package presence

// discord.go is ADR 0213 §7 (slice 6, #3313): the Discord status of the
// members of the CMD & CTRL Discord server who turned "Show my Discord
// status" on, as the bot last forwarded it. Memory only, keyed by
// Discord id. An entry lasts DiscordFor without a refresh; the bot sends
// the whole set every 5 minutes and the changes every 15 seconds, so a
// live entry never runs out while the bot is up. Nothing here is written
// to the database, logged by person or put in a metric.

import (
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// DiscordFor is how long a forwarded status counts without a
	// refresh (§7: 15 minutes), the most the server keeps it, which the
	// privacy page states.
	DiscordFor = 15 * time.Minute
	// MaxPlaying caps a Playing activity's name (§7: 64 characters).
	MaxPlaying = 64
)

// The Discord statuses (§7). There is no "invisible": an invisible
// member reads as offline.
const (
	DiscordOnline  = "online"
	DiscordIdle    = "idle"
	DiscordDND     = "dnd"
	DiscordOffline = "offline"
)

// ValidDiscordStatus reports whether s is one of the four statuses.
func ValidDiscordStatus(s string) bool {
	switch s {
	case DiscordOnline, DiscordIdle, DiscordDND, DiscordOffline:
		return true
	}
	return false
}

// CleanPlaying is a Playing activity's name as it is kept: control and
// formatting characters dropped, whitespace collapsed, cut to MaxPlaying
// characters.
func CleanPlaying(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > MaxPlaying {
		s = strings.TrimSpace(string([]rune(s)[:MaxPlaying]))
	}
	return s
}

// DiscordStatus is one member's status: one of the four, and the name of
// a game they are Playing ("" for none).
type DiscordStatus struct {
	Status  string
	Playing string
}

type discordEntry struct {
	DiscordStatus
	at time.Time
}

// Discord is the map. Safe for concurrent use; the zero value is not
// usable, use NewDiscord.
type Discord struct {
	mu  sync.Mutex
	now func() time.Time
	m   map[string]discordEntry
}

// NewDiscord returns an empty map on the wall clock.
func NewDiscord() *Discord { return &Discord{now: time.Now, m: map[string]discordEntry{}} }

// SetClock replaces the clock, for tests.
func (d *Discord) SetClock(now func() time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.now = now
}

// Put stores a batch from the bot. A full batch is the whole set: every
// entry it does not name is dropped. An entry whose status is not one of
// the four is skipped. It returns how many were stored.
func (d *Discord) Put(batch map[string]DiscordStatus, full bool) int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	if full {
		d.m = make(map[string]discordEntry, len(batch))
	} else {
		d.pruneLocked(now)
	}
	n := 0
	for id, st := range batch {
		if id == "" || !ValidDiscordStatus(st.Status) {
			continue
		}
		st.Playing = CleanPlaying(st.Playing)
		d.m[id] = discordEntry{DiscordStatus: st, at: now}
		n++
	}
	return n
}

// Get is a member's status while it still counts.
func (d *Discord) Get(id string) (DiscordStatus, bool) {
	if d == nil || id == "" {
		return DiscordStatus{}, false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.m[id]
	if !ok || d.now().Sub(e.at) >= DiscordFor {
		return DiscordStatus{}, false
	}
	return e.DiscordStatus, true
}

// Forget drops a member's entry: account deletion, by Discord id.
func (d *Discord) Forget(id string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.m, id)
}

// Len is how many entries the map holds, live or not yet pruned.
func (d *Discord) Len() int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.m)
}

func (d *Discord) pruneLocked(now time.Time) {
	for id, e := range d.m {
		if now.Sub(e.at) >= DiscordFor {
			delete(d.m, id)
		}
	}
}
