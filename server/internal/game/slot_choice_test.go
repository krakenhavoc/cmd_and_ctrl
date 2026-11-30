package game

import "testing"

// slot_choice_test.go — one object per slot (ADR 0230): "chooses an
// artifact, a creature, and a land", "one card of each color". CR 101.4: a
// player makes every choice the effect requires, so as many slots are filled
// as the objects can fill, each by a different object.

func slotCard(name, typeLine string, colors ...string) Card {
	c := NewCard(name, [16]byte{})
	c.TypeLine = typeLine
	c.Colors = colors
	return c
}

func typeSlots(types ...string) []SlotFits {
	out := make([]SlotFits, len(types))
	for i, t := range types {
		out[i] = func(c Card) bool { return c.HasCardType(t) }
	}
	return out
}

// An artifact creature fills the artifact slot or the creature slot, never
// both.
func TestAnObjectFillsOneSlot(t *testing.T) {
	slots := typeSlots("artifact", "creature", "land")
	golem := slotCard("Golem", "Artifact Creature — Golem")
	if got := MaxDistinctSlotFill([]Card{golem}, slots); got != 1 {
		t.Errorf("one artifact creature fills %d slots, want 1", got)
	}
	bear := slotCard("Bear", "Creature — Bear")
	if got := MaxDistinctSlotFill([]Card{golem, bear}, slots); got != 2 {
		t.Errorf("an artifact creature and a creature fill %d slots, want 2", got)
	}
	forest := slotCard("Forest", "Basic Land — Forest")
	if got := MaxDistinctSlotFill([]Card{golem, bear, forest}, slots); got != 3 {
		t.Errorf("fill %d, want 3", got)
	}
	// Two creatures cannot both be chosen: only one creature slot.
	if FillsDistinctSlots([]Card{bear, slotCard("Wolf", "Creature — Wolf")}, slots) {
		t.Error("two creatures filled distinct slots")
	}
	// The golem as the artifact and the bear as the creature.
	if !FillsDistinctSlots([]Card{golem, bear}, slots) {
		t.Error("an artifact creature and a creature were refused")
	}
	// More picks than slots never fit.
	if FillsDistinctSlots([]Card{golem, bear, forest, slotCard("Mox", "Artifact")}, slots) {
		t.Error("four objects filled three slots")
	}
}

// A multicoloured card fills one colour's slot; the matching finds the
// assignment that fills the most.
func TestAMulticolouredCardFillsOneColour(t *testing.T) {
	var slots []SlotFits
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		slots = append(slots, func(c Card) bool {
			for _, have := range c.Colors {
				if have == col {
					return true
				}
			}
			return false
		})
	}
	wu := slotCard("Azorius Card", "Instant", "W", "U")
	w := slotCard("White Card", "Instant", "W")
	if got := MaxDistinctSlotFill([]Card{wu, w}, slots); got != 2 {
		t.Errorf("a white-blue card and a white card fill %d, want 2 (white and blue)", got)
	}
	if got := MaxDistinctSlotFill([]Card{wu}, slots); got != 1 {
		t.Errorf("one white-blue card fills %d, want 1", got)
	}
	colorless := slotCard("Colorless", "Artifact")
	if got := MaxDistinctSlotFill([]Card{colorless}, slots); got != 0 {
		t.Errorf("a colourless card fills %d, want 0", got)
	}
}
