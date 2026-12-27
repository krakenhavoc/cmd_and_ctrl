package game

import (
	"slices"
	"testing"
)

func TestTypeLineWithException(t *testing.T) {
	for _, tc := range []struct{ name, line, was, now, want string }{
		{"no exception", "Creature — Werewolf", "Creature — Human", "Creature — Human", "Creature — Werewolf"},
		{"not legendary", "Token Legendary Creature — Werewolf", "Token Legendary Creature — Human", "Token Creature — Human", "Token Creature — Werewolf"},
		{"also an artifact", "Token Creature — Werewolf", "Token Creature — Human", "Token Artifact Creature — Human", "Token Artifact Creature — Werewolf"},
		{"also a Zombie", "Creature — Werewolf", "Creature — Human", "Creature — Human Zombie", "Creature — Werewolf Zombie"},
		{"is a Zombie", "Creature — Werewolf", "Creature — Human", "Creature — Zombie", "Creature — Zombie"},
		{"a planeswalker face takes no creature type", "Planeswalker — Nissa", "Creature — Elf", "Creature — Zombie", "Planeswalker — Nissa"},
		{"is only an artifact", "Creature — Werewolf", "Creature — Human", "Artifact", "Artifact"},
	} {
		if got := typeLineWithException(tc.line, tc.was, tc.now); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// A size, colour and keyword exception holds on both faces, and the
// template's own faces, shared by every token made from it, are not written.
func TestSpreadCopyExceptionsWritesBothFacesOfItsOwnCopy(t *testing.T) {
	tmpl := Card{Layout: LayoutTransform, Faces: []Face{
		{Name: "Day", TypeLine: "Creature — Human", Colors: []string{"R"}, Power: 2, Toughness: 3, Keywords: []string{"menace"}},
		{Name: "Night", TypeLine: "Creature — Werewolf", Colors: []string{"R"}, Power: 4, Toughness: 4, Keywords: []string{"trample"}},
	}}
	tmpl.SetFace(0)
	tmpl.Power, tmpl.Toughness = 1, 1
	tmpl.Colors = []string{"B"}
	tmpl.Keywords = append(slices.Clone(tmpl.Keywords), "haste")
	tok := tmpl
	tok.spreadCopyExceptions()
	for _, face := range []int{1, 0} {
		tok.SetFace(face)
		if tok.Power != 1 || tok.Toughness != 1 || !slices.Equal(tok.Colors, []string{"B"}) || !slices.Contains(tok.Keywords, "haste") {
			t.Errorf("face %d: %d/%d %v %v, want a black 1/1 with haste", face, tok.Power, tok.Toughness, tok.Colors, tok.Keywords)
		}
	}
	if tmpl.Faces[0].Power != 2 || tmpl.Faces[1].Power != 4 {
		t.Error("the template's faces were rewritten")
	}
}
