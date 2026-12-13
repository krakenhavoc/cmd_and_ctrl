package presence

import (
	"strings"
	"testing"
	"time"
)

func TestDiscordMap(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	d := NewDiscord()
	d.SetClock(func() time.Time { return now })
	if n := d.Put(map[string]DiscordStatus{
		"a": {Status: DiscordOnline, Playing: "  Bal\u200batro \n "},
		"b": {Status: "invisible"},
		"":  {Status: DiscordIdle},
	}, false); n != 1 {
		t.Fatalf("stored %d, want 1", n)
	}
	if st, ok := d.Get("a"); !ok || st.Playing != "Bal atro" {
		t.Fatalf("a: %+v %v", st, ok)
	}
	// A full batch replaces the set.
	d.Put(map[string]DiscordStatus{"c": {Status: DiscordDND}}, true)
	if _, ok := d.Get("a"); ok {
		t.Error("a full batch kept a member it did not name")
	}
	now = now.Add(DiscordFor)
	if _, ok := d.Get("c"); ok {
		t.Error("a status past DiscordFor still counts")
	}
	if got := CleanPlaying(strings.Repeat("é", 100)); len([]rune(got)) != MaxPlaying {
		t.Errorf("cut to %d runes", len([]rune(got)))
	}
}
