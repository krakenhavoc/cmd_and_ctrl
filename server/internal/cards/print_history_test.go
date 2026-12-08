package cards

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadDerivesTheOriginalSetAndTheNumberOfSets is S82 gap7 f164: every
// printing of an oracle ID carries the set of the earliest one and the count of
// different sets, and tokens and non-English printings are not releases.
func TestLoadDerivesTheOriginalSetAndTheNumberOfSets(t *testing.T) {
	const oracle = "11111111-1111-1111-1111-111111111111"
	rec := func(id, set, date, lang, layout, setType string) string {
		return `{"id":"` + id + `","oracle_id":"` + oracle + `","name":"Test Card","set":"` + set + `","released_at":"` + date +
			`","lang":"` + lang + `","layout":"` + layout + `","set_type":"` + setType + `","type_line":"Artifact"}`
	}
	data := "[" + rec("00000000-0000-0000-0000-000000000001", "bbb", "2010-01-01", "en", "normal", "expansion") + "," +
		rec("00000000-0000-0000-0000-000000000002", "aaa", "2005-06-01", "en", "normal", "expansion") + "," +
		rec("00000000-0000-0000-0000-000000000003", "ccc", "2001-01-01", "ja", "normal", "expansion") + "," +
		rec("00000000-0000-0000-0000-000000000004", "ddd", "2000-01-01", "en", "token", "token") + "," +
		rec("00000000-0000-0000-0000-000000000005", "eee", "2012-01-01", "en", "normal", "expansion") + "]"
	path := filepath.Join(t.TempDir(), "cards.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	var idx Index
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	c, ok := idx.FindByName("Test Card")
	if !ok {
		t.Fatal("card not found")
	}
	if c.OriginalSetCode != "aaa" || c.PrintingSets != 3 {
		t.Errorf("original %q sets %d, want aaa and 3", c.OriginalSetCode, c.PrintingSets)
	}
	if got := c.PrintedInSets; len(got) != 3 || got[0] != "aaa" || got[1] != "bbb" || got[2] != "eee" {
		t.Errorf("printed in %v, want [aaa bbb eee]", got)
	}
	if o, ok := idx.FindByOracleID(c.OracleID); !ok || o.OriginalSetCode != "aaa" {
		t.Errorf("the oracle lookup carries %q", o.OriginalSetCode)
	}
}
