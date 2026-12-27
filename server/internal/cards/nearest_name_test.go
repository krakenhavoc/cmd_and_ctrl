package cards

import (
	"testing"

	"github.com/google/uuid"
)

func TestNearestSuggestsTheCardASlipMeant(t *testing.T) {
	idx := NewIndex()
	for _, n := range []string{"Sol Ring", "Mana Vault", "Mana Crypt", "Lim-Dûl's Vault", "Opt", "Swords to Plowshares"} {
		idx.Put(Card{ID: uuid.New(), OracleID: uuid.New(), Name: n, TypeLine: "Artifact"})
	}
	idx.Put(Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Fire // Ice", TypeLine: "Instant // Instant", Layout: "split",
		CardFaces: []CardFace{{Name: "Fire"}, {Name: "Ice"}}})
	idx.Put(Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Sol Rong", TypeLine: "Token Artifact", Layout: "token"})
	for _, tc := range []struct{ in, want string }{
		{"Sol Rnig", "Sol Ring"},              // two letters swapped
		{"sol rin", "Sol Ring"},               // one missing
		{"Mana Volt", "Mana Vault"},           // two slips
		{"Lim-Dul's Valt", "Lim-Dûl's Vault"}, // accents are not slips
		{"Swords too Plowshears", "Swords to Plowshares"},
		{"Ice Cream", ""},         // nothing close
		{"Opp", ""},               // too short to guess
		{"Not A Card", ""},        //
		{"Fires", "Fire"},         // one face of a split card
		{"Sol Rongg", "Sol Ring"}, // never a token
		{"", ""},
	} {
		got, ok := idx.Nearest(tc.in)
		if got != tc.want && (ok || tc.want != "") {
			t.Errorf("Nearest(%q) = %q, %v; want %q", tc.in, got, ok, tc.want)
		}
	}
}
