package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// #7509: Secrets of Strixhaven's "prepare" cards print a famous spell as
// their second face, so two different cards want one name. Whichever the
// dump lists first, the name belongs to the card that is called that.

var nameClaimRecords = []string{
	`{"id":"` + pid(1) + `","oracle_id":"` + pid(101) + `","name":"Exsanguinate","layout":"normal","set":"som","set_type":"expansion","released_at":"2010-10-01","type_line":"Sorcery","lang":"en"}`,
	`{"id":"` + pid(2) + `","oracle_id":"` + pid(102) + `","name":"Stensian Sanguinist // Exsanguinate","layout":"prepare","set":"soc","set_type":"commander","released_at":"2026-04-24","type_line":"Creature — Vampire Cleric // Sorcery","lang":"en","card_faces":[{"name":"Stensian Sanguinist"},{"name":"Exsanguinate"}]}`,
	`{"id":"` + pid(3) + `","oracle_id":"` + pid(103) + `","name":"Exsanguinate // Exsanguinate","layout":"art_series","set":"acmm","set_type":"memorabilia","released_at":"2026-08-04","type_line":"Card // Card","lang":"en","card_faces":[{"name":"Exsanguinate"},{"name":"Exsanguinate"}]}`,
	`{"id":"` + pid(4) + `","oracle_id":"` + pid(104) + `","name":"Fire // Ice","layout":"split","set":"apc","set_type":"expansion","released_at":"2001-06-04","type_line":"Instant // Instant","lang":"en","card_faces":[{"name":"Fire"},{"name":"Ice"}]}`,
	`{"id":"` + pid(5) + `","oracle_id":"` + pid(105) + `","name":"Start // Fire","layout":"split","set":"unk","set_type":"expansion","released_at":"2026-01-01","type_line":"Instant // Sorcery","lang":"en","card_faces":[{"name":"Start"},{"name":"Fire"}]}`,
}

func TestANameBelongsToTheCardCalledThat(t *testing.T) {
	want := map[string]string{
		"Exsanguinate":                        "Exsanguinate",
		"Stensian Sanguinist":                 "Stensian Sanguinist // Exsanguinate",
		"Stensian Sanguinist // Exsanguinate": "Stensian Sanguinist // Exsanguinate",
		"Fire":                                "Fire // Ice",
		"Ice":                                 "Fire // Ice",
		"Start":                               "Start // Fire",
	}
	check := func(idx *Index, how string, order []int) {
		t.Helper()
		for name, card := range want {
			if got, _ := idx.FindByName(name); got.Name != card {
				t.Errorf("%s in order %v: %q resolved to %q, want %q", how, order, name, got.Name, card)
			}
		}
	}
	for _, order := range permutations(len(nameClaimRecords)) {
		var parts []string
		for _, i := range order {
			parts = append(parts, nameClaimRecords[i])
		}
		path := filepath.Join(t.TempDir(), "default-cards.json")
		if err := os.WriteFile(path, []byte("["+strings.Join(parts, ",")+"]"), 0o644); err != nil {
			t.Fatal(err)
		}
		loaded := NewIndex()
		if _, err := loaded.Load(path); err != nil {
			t.Fatalf("Load: %v", err)
		}
		check(loaded, "Load", order)

		put := NewIndex()
		for _, i := range order {
			c, _ := loaded.Get(uuid.MustParse(pid(i + 1)))
			put.Put(c)
		}
		check(put, "Put", order)
	}
}

// permutations is every order of 0..n-1.
func permutations(n int) [][]int {
	if n == 0 {
		return [][]int{nil}
	}
	var out [][]int
	for _, p := range permutations(n - 1) {
		for at := 0; at <= len(p); at++ {
			q := append(append(append([]int{}, p[:at]...), n-1), p[at:]...)
			out = append(out, q)
		}
	}
	return out
}
