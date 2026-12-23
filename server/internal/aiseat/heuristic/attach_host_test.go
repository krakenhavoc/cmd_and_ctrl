package heuristic_test

import (
	"context"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_host_test.go — #7205: an Equipment's or a buff Aura's host
// priced by what its static grant adds there. The boards are the aggro2
// round's windows (seeds in each test), cut down to the creatures that
// matter.

// statics is the attachment's static rows, as the catalog labels them.
func statics(labels ...string) cardOpt {
	return func(c *protocol.CardView) {
		for _, l := range labels {
			c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: l})
		}
	}
}

// grantingEquipment is an Equipment with one equip row and the static
// rows given.
func grantingEquipment(id, name, cost string, rows ...string) protocol.CardView {
	c := equipment(id, 0, name, statics(rows...))
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "Equip " + cost, ManaCost: cost, SorcerySpeed: true, Equip: true,
	}}
	return c
}

func liveGreaves(id string, opts ...cardOpt) protocol.CardView {
	c := grantingEquipment(id, "Lightning Greaves", "{0}", "Attached creature has haste and shroud.")
	for _, o := range opts {
		o(&c)
	}
	return c
}

// equipOnto is the equip of src onto target, labelled by the target's
// name so a test can read the pick.
func equipOnto(t *testing.T, src, target, name string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Equip onto " + name, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{
			"source_card_id": src, "ability_index": 0,
			"targets": []map[string]string{{"kind": "card", "id": target}},
		}),
	}
}

func withoutAttachHosts() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceAttachHosts = false
	return heuristic.NewWithConfig(c)
}

// Seed 210104, seat 0 (mono-white-weenie), turn 7: Lightning Greaves
// went on Lyra, who could already attack, over Adeline, cast this turn.
// The moves are in TargetOrder's order, biggest first, as the log had
// them.
func greavesFirstEquip(t *testing.T) (protocol.GameView, []legal.Move) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink")),
			creature(cardID(2), 0, "Heliod, Sun-Crowned", 5, 5, keywords("indestructible")),
			creature(cardID(3), 0, "Adeline, Resplendent Cathar", 3, 4, keywords("vigilance"), sick(), commander()),
			liveGreaves(cardID(4)),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	return v, []legal.Move{
		passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Lyra"),
		equipOnto(t, cardID(4), cardID(2), "Heliod"),
		equipOnto(t, cardID(4), cardID(3), "Adeline"),
	}
}

func TestGreavesGoesOnTheCreatureThatNeedsItsHaste(t *testing.T) {
	v, moves := greavesFirstEquip(t)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Adeline" {
		t.Errorf("the bot chose %q: Greaves' haste lets Adeline, cast this turn, attack (#7205)", got)
	}
	// Off, every host ties at the flat price and the first listed wins.
	if got := chose(t, in, decide(t, withoutAttachHosts(), in)); got != "Equip onto Lyra" {
		t.Errorf("with PriceAttachHosts off the bot chose %q, want the first host listed", got)
	}
}

// The best host keeps the flat price, so whether to equip at all is
// unchanged; the others rank below it.
func TestTheBestHostKeepsTheFlatEquipPrice(t *testing.T) {
	v, moves := greavesFirstEquip(t)
	on := valueOf(t, heuristic.New(), v, 3, moves...)
	off := valueOf(t, withoutAttachHosts(), v, 3, moves...)
	// Off, #7150's equipHasteValue prices Adeline's equip by her attack
	// (attackGivenUp, 0.90 here too but summed another way), so the
	// prices are compared to within rounding.
	if math.Abs(on-off) > 1e-9 {
		t.Errorf("the best host is priced %.4f with the switch, %.4f without: the price of equipping moved", on, off)
	}
	if lyra := valueOf(t, heuristic.New(), v, 1, moves...); lyra >= on {
		t.Errorf("Greaves on Lyra %.2f, on Adeline %.2f: the creature that can already attack should rank lower", lyra, on)
	}
}

// Seed 210307, seat 2 (mardu-vampires), turn 9: Greaves went on a
// Sangromancer that Swiftfoot Boots already gave haste and hexproof.
func TestGreavesSkipsAHostThatAlreadyHasWhatItGives(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Sangromancer", 3, 3, keywords("flying", "haste", "hexproof")),
			creature(cardID(2), 0, "Vampire", 1, 1, sick()),
			liveGreaves(cardID(4)),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Sangromancer"),
		equipOnto(t, cardID(4), cardID(2), "Vampire"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Vampire" {
		t.Errorf("the bot chose %q: Sangromancer already has haste and hexproof (#7205)", got)
	}
}

// Seed 210310, seat 0 (mono-green-stompy), turn 6: Rancor went on a
// summoning-sick Terastodon over Goreclaw, who could attack.
func TestRancorGoesOnTheCreatureThatAttacksThisTurn(t *testing.T) {
	rancor := protocol.CardView{
		InstanceID: cardID(5), Name: "Rancor", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Aura", ManaCost: "{G}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Aura: "benefit"},
	}
	statics("Attached creature gets +2/+0.", "Attached creature has trample.")(&rancor)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(rancor)), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Terastodon", 9, 9, sick()),
			creature(cardID(2), 0, "Goreclaw, Terror of Qal Sisma", 4, 3, commander()),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(5), "Rancor on Terastodon", cardTarget(cardID(1))),
		castMove(t, 0, cardID(5), "Rancor on Goreclaw", cardTarget(cardID(2))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Rancor on Goreclaw" {
		t.Errorf("the bot chose %q: Terastodon cannot attack this turn (#7205)", got)
	}
	if got := chose(t, in, decide(t, withoutAttachHosts(), in)); got != "Rancor on Terastodon" {
		t.Errorf("with PriceAttachHosts off the bot chose %q, want the bigger body", got)
	}
}

// The aggro2 replay with an early cut of the change, seed 210102, seat 3
// (boros-voltron), turn 5: Loxodon Warhammer went on Knight of the White
// Orchid, a 2/2 the opponents' ground creatures block, over Aurelia, a
// flying commander. Power that flies over the blockers, and counts
// toward commander damage, is worth more.
func TestWarhammerGoesOnTheFlyingCommander(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(
			creature(cardID(1), 0, "Aurelia, the Law Above", 4, 4, keywords("flying", "vigilance", "haste"), commander()),
			creature(cardID(2), 0, "Knight of the White Orchid", 2, 2, keywords("first strike")),
			grantingEquipment(cardID(4), "Loxodon Warhammer", "{3}", "Attached creature gets +3/+0.", "Attached creature has trample and lifelink."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			creature(cardID(21), 2, "Watchwolf", 3, 3),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(2), "Knight"),
		equipOnto(t, cardID(4), cardID(1), "Aurelia"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Aurelia" {
		for _, c := range heuristic.New().Rank(context.Background(), in) {
			t.Logf("%d %.3f %s", c.Index, c.Value, c.Reason)
		}
		t.Errorf("the bot chose %q: Warhammer's power on the flying commander gets past the blockers (#7205)", got)
	}
}

// Seed 210302, seat 1 (mardu-vampires), turn 7: Lightning Greaves went
// on Edgar Markov, who has haste of his own, over Malakir Bloodwitch,
// cast this turn.
func TestGreavesGoesOnTheBloodwitchNotHastyEdgar(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Edgar Markov", 5, 5, keywords("first strike", "haste"), commander()),
			creature(cardID(2), 0, "Malakir Bloodwitch", 4, 4, keywords("flying"), sick()),
			creature(cardID(3), 0, "Vampire", 1, 1, sick()),
			liveGreaves(cardID(4)),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Edgar"),
		equipOnto(t, cardID(4), cardID(2), "Bloodwitch"),
		equipOnto(t, cardID(4), cardID(3), "Vampire"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Bloodwitch" {
		t.Errorf("the bot chose %q: the Bloodwitch swings for 4 in the air with the haste (#7205)", got)
	}
}

// Seed 210300, seat 2 (mono-green-stompy), turn 4: Swiftfoot Boots went
// on Goreclaw, who could attack, over a Bayou Groff cast this turn.
func TestBootsGoOnTheGroffCastThisTurn(t *testing.T) {
	boots := grantingEquipment(cardID(4), "Swiftfoot Boots", "{1}", "Attached creature has hexproof and haste.")
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Goreclaw, Terror of Qal Sisma", 4, 3, commander()),
			creature(cardID(2), 0, "Bayou Groff", 5, 4, sick()),
			boots,
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Goreclaw"),
		equipOnto(t, cardID(4), cardID(2), "Groff"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Groff" {
		t.Errorf("the bot chose %q: the Groff attacks for 5 with the haste (#7205)", got)
	}
}
