package game

import (
	"testing"

	"github.com/google/uuid"
)

// "Protection from names that start with the same letter as a name sticker
// on it" (Knight in _____ Armor, S82 S9-20): the letters are the protected
// card's name stickers', bound by the reader.
func TestProtectionFromNameStickerLetters(t *testing.T) {
	q, ok := ParseProtectionQuality(ProtectionFromNameStickerLetters)
	if !ok || q.Kind != ProtectionQualityNameStickerLetter || q.Kind.String() != "name_sticker_letter" {
		t.Fatalf("parse = %+v, %v", q, ok)
	}
	knight := &Card{InstanceID: uuid.New(), Name: "Knight in _____ Armor", TypeLine: "Creature — Human Knight",
		Keywords: []string{ProtectionFromNameStickerLetters}}
	src := func(name string) *Characteristic { return &Characteristic{Name: name, Types: []string{"creature"}} }
	if ProtectedFrom(nil, knight, src("Nyxborn Brute")) {
		t.Fatal("with no name sticker the Knight is protected from nothing")
	}
	knight.Stickers = []PlacedSticker{
		{Print: StickerPrint{Kind: StickerName, Text: "Night"}},
		{Print: StickerPrint{Kind: StickerAbility, Text: "Menace"}},
		{Print: StickerPrint{Kind: StickerName, Text: "\"Brave\""}},
	}
	for name, want := range map[string]bool{
		"Nyxborn Brute": true, "nyx": true, "Bolt": true, "Menace Goblin": false,
		"_____ Goblin": false, "": false, "Grizzly Bears": false,
	} {
		if got := ProtectedFrom(nil, knight, src(name)); got != want {
			t.Errorf("source %q: protected=%v, want %v", name, got, want)
		}
	}
	// An unbound quality (parsed and matched by hand) matches nothing.
	if q.Matches(src("Nyxborn Brute")) {
		t.Error("an unbound quality matched a source")
	}
}
