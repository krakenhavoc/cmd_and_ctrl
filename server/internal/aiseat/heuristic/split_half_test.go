package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// split_half_test.go pins #7879 (split_half.go): a cast of a split card's
// front half is read as that half, not as both halves joined.

// twoFaced is a card in hand as the wire shows it: cost and typeLine at the
// top (both halves joined for a split card, CR 709.4b), its faces under it.
func twoFaced(layout, cost, typeLine string, faces ...protocol.CardFaceView) protocol.CardView {
	c := spell(cardID(20), 0, faces[0].Name, cost)
	c.TypeLine, c.Layout, c.Faces = typeLine, layout, faces
	return c
}

func commitMemory() protocol.CardView {
	c := twoFaced("split", "{3}{U}{4}{U}{U}", "Instant Sorcery",
		protocol.CardFaceView{Name: "Commit", TypeLine: "Instant", ManaCost: "{3}{U}"},
		protocol.CardFaceView{Name: "Memory", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}"})
	c.Name = "Commit // Memory"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

func conniveConcoct() protocol.CardView {
	c := twoFaced("split", "{2}{U/B}{U/B}{3}{U}{B}", "Sorcery",
		protocol.CardFaceView{Name: "Connive", TypeLine: "Sorcery", ManaCost: "{2}{U/B}{U/B}"},
		protocol.CardFaceView{Name: "Concoct", TypeLine: "Sorcery", ManaCost: "{3}{U}{B}"})
	c.Name = "Connive // Concoct"
	c.Purpose = &protocol.PurposeView{Steals: true}
	return c
}

// halfAlone is the front half printed as a card of its own: what the cast
// of that half is worth.
func halfAlone(c protocol.CardView) protocol.CardView {
	f := c.Faces[0]
	c.Name, c.TypeLine, c.ManaCost, c.Layout, c.Faces = f.Name, f.TypeLine, f.ManaCost, "", nil
	return c
}

// halfCast is the bot's main phase with card in hand, ten lands, and a cast
// of it at an opposing Ogre with the extra params.
func halfCast(t *testing.T, card protocol.CardView, extra map[string]any) aiseat.Input {
	t.Helper()
	ogre := creature(cardID(2), 1, "Ogre", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(card)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(10, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"))
	params := map[string]any{"instance_id": card.InstanceID, "from_zone": "hand", "face": 0,
		"targets": []map[string]string{cardTarget(ogre.InstanceID)}}
	for k, x := range extra {
		params[k] = x
	}
	m := castMove(t, 0, card.InstanceID, "the cast")
	m.Params = mustJSON(t, params)
	return input(0, v, []legal.Move{passMove(0), m}...)
}

func halfPrice(t *testing.T, p *heuristic.Policy, card protocol.CardView, extra map[string]any) float64 {
	t.Helper()
	return rankValue(t, p, halfCast(t, card, extra), "the cast")
}

func TestASplitCardsFrontHalfIsPricedAsThatHalf(t *testing.T) {
	for _, card := range []protocol.CardView{commitMemory(), conniveConcoct()} {
		got := halfPrice(t, heuristic.New(), card, nil)
		if want := halfPrice(t, heuristic.New(), halfAlone(card), nil); !nearly(got, want) {
			t.Errorf("%s's front half priced %+.3f, want %+.3f, as a card of that half alone", card.Name, got, want)
		}
	}
}

// With the switch off, and in the baseline, the half carries the other
// half's mana value too: six more for Commit, five more for Connive.
func TestSplitHalfCastsOffPricesBothHalves(t *testing.T) {
	if !heuristic.DefaultConfig().SplitHalfCasts || heuristic.BaselineConfig().SplitHalfCasts {
		t.Error("SplitHalfCasts: want it on in DefaultConfig and off in BaselineConfig")
	}
	off := withConfig(func(c *heuristic.Config) { c.SplitHalfCasts = false })
	for _, tc := range []struct {
		card  protocol.CardView
		extra float64
	}{{commitMemory(), 6}, {conniveConcoct(), 5}} {
		on, was := halfPrice(t, heuristic.New(), tc.card, nil), halfPrice(t, off, tc.card, nil)
		if want := tc.extra * heuristic.DefaultConfig().SpellPerMana; !nearly(was-on, want) {
			t.Errorf("%s: off %+.3f, on %+.3f, want %.3f between them", tc.card.Name, was, on, want)
		}
	}
}

// Every other cast keeps its price: the fused cast is both halves, the back
// half was read as its own face already, and an adventure, a prototype and
// a modal double-faced card show their front face alone.
func TestSplitHalfCastsLeavesOtherCastsAlone(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.SplitHalfCasts = false })
	fused := map[string]any{"fuse": true}
	giant := twoFaced("adventure", "{2}{R}", "Creature — Giant",
		protocol.CardFaceView{Name: "Bonecrusher Giant", TypeLine: "Creature — Giant", ManaCost: "{2}{R}"},
		protocol.CardFaceView{Name: "Stomp", TypeLine: "Instant — Adventure", ManaCost: "{1}{R}"})
	giant.Power, giant.Toughness = 4, 3
	proto := twoFaced("prototype", "{7}", "Artifact Creature — Construct",
		protocol.CardFaceView{Name: "Construct", TypeLine: "Artifact Creature — Construct", ManaCost: "{7}"},
		protocol.CardFaceView{Name: "Construct", TypeLine: "Artifact Creature — Construct", ManaCost: "{1}{R}"})
	proto.Power, proto.Toughness = 6, 6
	modal := twoFaced("modal_dfc", "{4}{B}{B}{B}", "Sorcery",
		protocol.CardFaceView{Name: "Front", TypeLine: "Sorcery", ManaCost: "{4}{B}{B}{B}"},
		protocol.CardFaceView{Name: "Back", TypeLine: "Land"})
	for _, tc := range []struct {
		name  string
		card  protocol.CardView
		extra map[string]any
	}{
		{"a fused cast", conniveConcoct(), fused},
		{"a split card's back half", commitMemory(), map[string]any{"face": 1}},
		{"an adventure's creature", giant, nil},
		{"an adventure", giant, map[string]any{"face": 1}},
		{"a prototype card at full price", proto, nil},
		{"a prototyped cast", proto, map[string]any{"face": 1}},
		{"a modal card's front", modal, nil},
	} {
		if on, was := halfPrice(t, heuristic.New(), tc.card, tc.extra), halfPrice(t, off, tc.card, tc.extra); on != was {
			t.Errorf("%s priced %+.3f, want %+.3f as with the switch off", tc.name, on, was)
		}
	}
	fuse, front := halfPrice(t, heuristic.New(), conniveConcoct(), fused), halfPrice(t, heuristic.New(), conniveConcoct(), nil)
	if want := 5 * heuristic.DefaultConfig().SpellPerMana; !nearly(fuse-front, want) {
		t.Errorf("the fused cast priced %+.3f and the half %+.3f, want %.3f between them", fuse, front, want)
	}
}

// The purpose and the rows on the card are the front half's, so the half
// keeps them.
func TestASplitCardsFrontHalfKeepsItsPurposeAndRows(t *testing.T) {
	draws := commitMemory()
	draws.Purpose = &protocol.PurposeView{Draws: 3}
	bare := commitMemory()
	bare.Purpose = nil
	with, without := halfPrice(t, heuristic.New(), draws, nil), halfPrice(t, heuristic.New(), bare, nil)
	if with == without {
		t.Errorf("a front half that draws three priced %+.3f, the same as one that declares nothing", with)
	}
	if want := halfPrice(t, heuristic.New(), halfAlone(draws), nil); !nearly(with, want) {
		t.Errorf("a front half that draws three priced %+.3f, want %+.3f, as a card of that half alone", with, want)
	}

	// A Room's left door makes mana: the rows are priced on the permanent.
	room := twoFaced("split", "{1}{G}{3}{G}{G}", "Enchantment — Room",
		protocol.CardFaceView{Name: "Greenhouse", TypeLine: "Enchantment — Room", ManaCost: "{1}{G}"},
		protocol.CardFaceView{Name: "Gazebo", TypeLine: "Enchantment — Room", ManaCost: "{3}{G}{G}"})
	room.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	room.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Lands you control have \"{T}: Add {G}.\""}}
	if got, want := halfPrice(t, heuristic.New(), room, nil), halfPrice(t, heuristic.New(), halfAlone(room), nil); !nearly(got, want) {
		t.Errorf("the Room's left door priced %+.3f, want %+.3f, as a card of that door alone", got, want)
	}
}
