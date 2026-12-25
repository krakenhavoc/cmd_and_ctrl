package testscr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6611: the "when this dies" constructors mark their row Dies, which
// rides the row to the wire for the bot; an enters trigger does not.
func TestWhenThisDiesMarksItsRow(t *testing.T) {
	noop := func(*game.Game, *game.StackItem) error { return nil }
	if !effects.WhenThisDies("X — dies", noop).Dies {
		t.Error("WhenThisDies: Dies is false")
	}
	if !effects.WhenThisEntersOrDies("X — enters or dies", noop).Dies {
		t.Error("WhenThisEntersOrDies: Dies is false")
	}
	if effects.On(game.EventETB, effects.Self, "X — enters", noop).Dies {
		t.Error("an enters trigger: Dies is true")
	}
}

// #7141: what a death does for its controller, declared for the bot's
// blocks: the Enduring cycle's return as an enchantment, damage equal to
// the source's power, a granted dies row's card and token, and the
// Incarnations' clause that works from the graveyard.
func TestDeathsThatPayAreDeclared(t *testing.T) {
	enduring := game.Purpose{Fires: game.FiresSelfDies, ReturnsSource: game.ReturnsSourceNoncreature}
	row := effects.WhenThisDiesReturnItAsAnEnchantment("X")
	if !row.Dies || row.Purpose.Fires != enduring.Fires || row.Purpose.ReturnsSource != enduring.ReturnsSource {
		t.Errorf("the Enduring return declares %+v (dies %v), want %+v on a dies row", row.Purpose, row.Dies, enduring)
	}
	for _, c := range []struct {
		name, oracle string
		ok           func(effects.Spec) bool
	}{
		{"Flaming Tyrannosaurus", "89505f24-6c96-4062-8171-1851f7e7395b", diesByPower},
		{"Heartfire Hero", "49e1e202-37bf-46ed-93d1-1adb13726039", diesByPower},
		{"Clavileño, First of the Blessed", "2b62a716-7831-4c76-8f2d-b99b04e33350", func(s effects.Spec) bool {
			p := s.Grants[0].Triggered[0].Purpose
			return p.Fires == game.FiresSelfDies && p.Draws == 1 && p.CreatureTokens == 1 && p.CreatureTokenPower == 4 && p.CreatureTokenToughness == 3
		}},
		{"Anger", "eaabd151-2160-4bff-82c0-3fa88659be98", graveyardWith("mountain")},
		{"Brawn", "00876e98-d062-4a12-85e6-86a2b20cf867", graveyardWith("forest")},
		{"Filth", "411484ac-a87d-49e8-a7ef-0cd055a872b6", graveyardWith("swamp")},
		{"Valor", "b2ac84e3-cc3c-49c6-918b-a407ef1ee06c", graveyardWith("plains")},
		{"Wonder", "232284f7-c623-4895-9ab9-8b1a39926830", graveyardWith("island")},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		if s.Name != c.name || !c.ok(s) {
			t.Errorf("%s (%s) does not declare what its death does", c.name, s.Name)
		}
	}
}

func diesByPower(s effects.Spec) bool {
	for _, r := range s.Triggered {
		if r.Dies && r.Purpose.Fires == game.FiresSelfDies && r.Purpose.DamageEachOpponentPower {
			return true
		}
	}
	return false
}

func graveyardWith(land string) func(effects.Spec) bool {
	return func(s effects.Spec) bool { return s.Purpose.GraveyardTeamWith == land }
}

// #7141: the declarations are refused where nothing reads them.
func TestDeathPayGuard(t *testing.T) {
	trigger := func(p game.Purpose) effects.Spec {
		return effects.Spec{Triggered: []game.TriggeredAbility{{Purpose: p}}}
	}
	for _, c := range []struct {
		name string
		spec effects.Spec
		want string
	}{
		{"a return on a dies row", trigger(game.Purpose{Fires: game.FiresSelfDies, ReturnsSource: game.ReturnsSourceNoncreature}), ""},
		{"a return on another trigger", trigger(game.Purpose{Fires: game.FiresSelfAttacks, ReturnsSource: game.ReturnsSourceNoncreature}), "off a self_dies trigger"},
		{"power damage on a dies row", trigger(game.Purpose{Fires: game.FiresSelfDies, DamageEachOpponentPower: true}), ""},
		{"power damage on another trigger", trigger(game.Purpose{Fires: game.FiresYouAttack, DamageEachOpponentPower: true}), "off a self_dies or self_attacks trigger"},
		{"a graveyard clause on the card", effects.Spec{Purpose: game.Purpose{GraveyardTeamWith: "forest"}}, ""},
		{"a graveyard clause on a row", trigger(game.Purpose{Fires: game.FiresSelfDies, GraveyardTeamWith: "forest"}), "off the card"},
		{"a graveyard clause with no land type", effects.Spec{Purpose: game.Purpose{GraveyardTeamWith: "bear"}}, "no lowercase land type"},
	} {
		c.spec.Name = "Test Card"
		var msg string
		func() {
			defer func() {
				if r := recover(); r != nil {
					msg, _ = r.(string)
				}
			}()
			effects.CheckSpecPurposes(c.spec)
		}()
		if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, msg, c.want)
		}
	}
}
