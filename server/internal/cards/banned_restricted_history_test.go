package cards

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// banned_restricted_history.json — S82 S11-15 (#6479, owner answer Q33
// (a)): the cards ever banned or restricted in a sanctioned Constructed
// format, for Spike, Tournament Grinder. The run that built it could not
// fetch Wizards' announcements, so it is marked incomplete and names what
// is missing; Spike is not built until it is complete. Nothing reads it
// yet. This test holds its shape, so whoever completes it keeps every entry
// sourced.

type bannedRestrictedHistory struct {
	About    string   `json:"about"`
	Complete bool     `json:"complete"`
	Formats  []string `json:"formats"`
	Missing  []string `json:"missing"`
	Cards    []struct {
		OracleID string `json:"oracle_id"`
		Name     string `json:"name"`
		Entries  []struct {
			Format string `json:"format"`
			Status string `json:"status"`
			AsOf   string `json:"as_of"`
			Source string `json:"source"`
		} `json:"entries"`
	} `json:"cards"`
}

func TestBannedRestrictedHistoryIsSourcedAndSaysWhatIsMissing(t *testing.T) {
	b, err := os.ReadFile("banned_restricted_history.json")
	if err != nil {
		t.Fatal(err)
	}
	var h bannedRestrictedHistory
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatalf("parsing: %v", err)
	}
	if !h.Complete && len(h.Missing) == 0 {
		t.Error("an incomplete file must say what is missing")
	}
	if h.Complete && len(h.Missing) > 0 {
		t.Error("a complete file lists nothing missing")
	}
	seen := map[string]bool{}
	for _, c := range h.Cards {
		if c.OracleID == "" || c.Name == "" || len(c.Entries) == 0 {
			t.Errorf("card %+v has no oracle id, name or entry", c)
		}
		if seen[c.OracleID] {
			t.Errorf("%s (%s) is listed twice", c.Name, c.OracleID)
		}
		seen[c.OracleID] = true
		for _, e := range c.Entries {
			if !slices.Contains(h.Formats, e.Format) || (e.Status != "banned" && e.Status != "restricted") || e.Source == "" || e.AsOf == "" {
				t.Errorf("%s: entry %+v is not a sourced ban or restriction in a listed format", c.Name, e)
			}
		}
	}
}
