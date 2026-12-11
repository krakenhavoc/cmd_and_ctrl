package cards

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// banned_restricted_history.go is S82 S11-15's data piece (#6479, owner
// answer Q33 (a)): every card ever banned or restricted in a sanctioned
// Constructed format, for Spike, Tournament Grinder's "a card you own
// from outside the game that has been banned or restricted in a
// Constructed format". "Has been" includes a card banned once and later
// unbanned or rotated, which Scryfall's legalities (current status only)
// cannot answer, so the history is a checked-in file, one entry per
// announcement, each with its date and source URL.
//
// banned_restricted_history.md says where the file comes from and how to
// rebuild it (scripts/build-banned-restricted-history.py). The file is
// read once, at first use, and never changes in a running server.

//go:embed banned_restricted_history.json
var bannedRestrictedJSON []byte

// BannedRestrictedEntry is one announcement that banned or restricted a
// card in one format.
type BannedRestrictedEntry struct {
	// Format is a key of BannedRestrictedHistory.Formats ("modern",
	// "extended", "urzablock", ...).
	Format string `json:"format"`
	// Status is "banned", "restricted", "banned_as_commander" or
	// "banned_as_companion".
	Status string `json:"status"`
	// Date is the announcement's effective date (YYYY-MM-DD), empty for a
	// format's first list whose date is not recorded.
	Date string `json:"date"`
	// Source is the announcement's URL, or the history file's line for it.
	Source string `json:"source"`
	// Note is the history's comment, when it has one.
	Note string `json:"note,omitempty"`
}

// BannedRestrictedCard is one card's entries.
type BannedRestrictedCard struct {
	OracleID string                  `json:"oracle_id"`
	Name     string                  `json:"name"`
	Entries  []BannedRestrictedEntry `json:"entries"`
}

// BannedRestrictedHistory is the shape of banned_restricted_history.json.
type BannedRestrictedHistory struct {
	About             string                 `json:"about"`
	Built             string                 `json:"built"`
	HistorySource     string                 `json:"history_source"`
	HistoryCommitDate string                 `json:"history_commit_date"`
	FloorSource       string                 `json:"floor_source"`
	Formats           []string               `json:"formats"`
	Cards             []BannedRestrictedCard `json:"cards"`
}

var bannedRestrictedStatuses = []string{"banned", "banned_as_commander", "banned_as_companion", "restricted"}

// ParseBannedRestrictedHistory decodes the file and checks it: formats
// sorted without repeats; every card a lowercase UUID listed once, in
// name order, with a name and at least one entry; every entry in a listed
// format, with a known status, a YYYY-MM-DD date (or none, with a note
// saying why) and a source URL.
func ParseBannedRestrictedHistory(b []byte) (BannedRestrictedHistory, error) {
	var h BannedRestrictedHistory
	if err := json.Unmarshal(b, &h); err != nil {
		return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %w", err)
	}
	if len(h.Formats) == 0 || len(h.Cards) == 0 {
		return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: no formats or no cards")
	}
	for i, f := range h.Formats {
		if f == "" || (i > 0 && h.Formats[i-1] >= f) {
			return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: formats not sorted or repeat at %q", f)
		}
	}
	seen := make(map[string]bool, len(h.Cards))
	for _, c := range h.Cards {
		if _, err := uuid.Parse(c.OracleID); err != nil || c.OracleID != strings.ToLower(c.OracleID) {
			return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: oracle id %q is not a lowercase UUID", c.OracleID)
		}
		if seen[c.OracleID] {
			return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s (%s) is listed twice", c.Name, c.OracleID)
		}
		seen[c.OracleID] = true
		if c.Name == "" || len(c.Entries) == 0 {
			return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s has no name or no entry", c.OracleID)
		}
		for _, e := range c.Entries {
			if _, ok := slices.BinarySearch(h.Formats, e.Format); !ok {
				return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s: format %q is not listed", c.Name, e.Format)
			}
			if !slices.Contains(bannedRestrictedStatuses, e.Status) {
				return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s: status %q", c.Name, e.Status)
			}
			if !strings.HasPrefix(e.Source, "https://") && !strings.HasPrefix(e.Source, "http://") {
				return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s: %s entry has no source URL", c.Name, e.Format)
			}
			if !validHistoryDate(e.Date) || (e.Date == "" && e.Note == "") {
				return BannedRestrictedHistory{}, fmt.Errorf("banned/restricted history: %s: %s entry date %q", c.Name, e.Format, e.Date)
			}
		}
	}
	return h, nil
}

// validHistoryDate is "" or a YYYY-MM-DD date.
func validHistoryDate(d string) bool {
	if d == "" {
		return true
	}
	if len(d) != 10 || d[4] != '-' || d[7] != '-' {
		return false
	}
	for i, r := range d {
		if i != 4 && i != 7 && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

var (
	bannedRestrictedOnce sync.Once
	bannedRestrictedSet  map[string]bool
	bannedRestrictedErr  error
)

// loadBannedRestricted parses the embedded file once into a set of
// oracle IDs.
func loadBannedRestricted() (map[string]bool, error) {
	bannedRestrictedOnce.Do(func() {
		h, err := ParseBannedRestrictedHistory(bannedRestrictedJSON)
		if err != nil {
			bannedRestrictedErr = err
			return
		}
		set := make(map[string]bool, len(h.Cards))
		for _, c := range h.Cards {
			set[c.OracleID] = true
		}
		bannedRestrictedSet = set
	})
	return bannedRestrictedSet, bannedRestrictedErr
}

// EverBannedOrRestricted reports whether the card with this oracle ID has
// been banned or restricted in a sanctioned Constructed format at any
// time, by the checked-in history. An empty or unknown ID, or a file that
// failed to parse, is false.
func EverBannedOrRestricted(oracleID string) bool {
	if oracleID == "" {
		return false
	}
	set, err := loadBannedRestricted()
	if err != nil {
		return false
	}
	return set[strings.ToLower(oracleID)]
}

// BannedRestrictedHistoryFile returns the parsed embedded file, for the
// tests that audit it.
func BannedRestrictedHistoryFile() (BannedRestrictedHistory, error) {
	return ParseBannedRestrictedHistory(bannedRestrictedJSON)
}
