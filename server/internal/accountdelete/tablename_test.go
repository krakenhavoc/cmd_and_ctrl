package accountdelete

import "testing"

func TestCleanTableName(t *testing.T) {
	for _, c := range []struct {
		table  string
		former []string
		others []string
		want   string
	}{
		{"Ian's Grumpy Goblins (rematch)", []string{"Ian"}, nil, "Deleted player's Grumpy Goblins (rematch)"},
		{"ian and IAN", []string{"Ian"}, nil, "Deleted player and Deleted player"},
		{"Briany's Ianthe Night", []string{"Ian"}, nil, "Briany's Ianthe Night"},
		{"Al Smith's Pod with Al", []string{"Al"}, []string{"Al Smith"}, "Al Smith's Pod with Deleted player"},
		// The longer of the person's own names goes whole.
		{"Al Smith's Pod", []string{"Al", "Al Smith"}, []string{"Bea"}, "Deleted player's Pod"},
		{"Everyone Versus Zo\u00eb \U0001f98c", []string{"Zo\u00eb \U0001f98c"}, nil, "Everyone Versus Deleted player"},
		// One letter is a word unless it stands where a creator does.
		{"A Grumpy Pile of Goblins", []string{"A"}, nil, "A Grumpy Pile of Goblins"},
		{"A's Grumpy Goblin", []string{"A"}, nil, "Deleted player's Grumpy Goblin"},
		{"Everyone Versus A", []string{"A"}, nil, "Everyone Versus Deleted player"},
		{"A and the Smug Elves", []string{"A"}, nil, "Deleted player and the Smug Elves"},
		// What a clean writes is not cleaned again.
		{"Deleted player's Pod", []string{"Player", "deleted", "Deleted player", " "}, nil, "Deleted player's Pod"},
		{"", []string{"Ian"}, []string{""}, ""},
	} {
		if got := CleanTableName(c.table, c.former, c.others); got != c.want {
			t.Errorf("CleanTableName(%q, %q, %q) = %q, want %q", c.table, c.former, c.others, got, c.want)
		}
	}
}
