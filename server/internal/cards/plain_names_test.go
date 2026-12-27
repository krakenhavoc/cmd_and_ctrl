package cards

import (
	"testing"

	"github.com/google/uuid"
)

// #8762: the spellings a phone, a document or a plain keyboard gives.
func TestFindByNameReadsTypographicAndUnaccentedSpellings(t *testing.T) {
	idx := NewIndex()
	for _, n := range []string{"Atraxa, Praetors' Voice", "Lim-Dûl's Vault", "Nazgûl", "Séance // Dürer", "Aether Vial"} {
		c := Card{ID: uuid.New(), OracleID: uuid.New(), Name: n}
		idx.Put(c)
	}
	for in, want := range map[string]string{
		"Atraxa, Praetors’ Voice":      "Atraxa, Praetors' Voice",
		"atraxa,\u00a0praetors‘ voice": "Atraxa, Praetors' Voice",
		"Lim-Dul's Vault":              "Lim-Dûl's Vault",
		"LIM\u2011DÛL’S VAULT":         "Lim-Dûl's Vault",
		"Nazgu\u0302l":                 "Nazgûl",
		"nazgul":                       "Nazgûl",
		"Seance // Durer":              "Séance // Dürer",
		"\u00c6ther Vial":              "Aether Vial",
	} {
		if c, ok := idx.FindByName(in); !ok || c.Name != want {
			t.Errorf("FindByName(%q) = %q, %v; want %q", in, c.Name, ok, want)
		}
	}
	if c, ok := idx.FindByName("Nazgal"); ok {
		t.Errorf("a misspelling found %q", c.Name)
	}
}
