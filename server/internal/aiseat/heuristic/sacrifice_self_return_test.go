package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_self_return_test.go is #8144's Config.SacrificeSeesReturn: a
// creature that returns itself from the graveyard is the cheap sacrifice.

// returningGhast declares its landfall return as the catalog does (#7637,
// #7242).
func returningGhast(id string) protocol.CardView {
	c := creature(id, 0, "Bloodghast", 2, 1)
	c.ManaCost = "{B}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Bloodghast — return it from your graveyard to the battlefield",
		Purpose: &protocol.PurposeView{ReturnsSource: "battlefield", SelfReturn: &protocol.SelfReturnView{To: "battlefield"}}}}
	return c
}

func noSacrificeReturn() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.SacrificeSeesReturn = false
	return c
}

// returnEdictPick is the bot's answer to an edict over cards, under cfg.
func returnEdictPick(t *testing.T, cfg heuristic.Config, cards ...protocol.CardView) string {
	t.Helper()
	const id = "c-8144"
	ch := protocol.PendingChoiceView{ID: id, Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Reason: "Sacrifice a creature or planeswalker", ChooseDestination: "sacrifice", ChooseMin: 1, ChooseMax: 1, Count: 1}
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(7, 1, "precombat_main"), withBattlefield(cards...), withChoice(ch)))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Seed 10630002, turn 7: The Eldest Reborn's edict over Bloodghast, Viscera
// Seer and Gray Merchant. Bloodghast goes; the next land returns it.
func TestAnEdictTakesBloodghastOverTheOutlet(t *testing.T) {
	cards := []protocol.CardView{returningGhast(cardID(1)), viscera(cardID(2), 0), creature(cardID(3), 0, "Gray Merchant of Asphodel", 2, 4)}
	if got := returnEdictPick(t, noSacrificeReturn(), cards...); got == "Bloodghast" {
		t.Fatalf("switch off: gave up %q; the test no longer shows #8144", got)
	}
	if got := returnEdictPick(t, heuristic.DefaultConfig(), cards...); got != "Bloodghast" {
		t.Errorf("gave up %q, want Bloodghast", got)
	}
}

// A token copy of Bloodghast does not come back, and neither does one the
// bot controls but does not own: both keep their whole price.
func TestAnEdictKeepsAReturnThatDoesNotComeBack(t *testing.T) {
	tok := returningGhast(cardID(1))
	tok.IsToken = true
	stolen := returningGhast(cardID(1))
	stolen.Owner = seatID(1).String()
	for _, g := range []protocol.CardView{tok, stolen} {
		cards := []protocol.CardView{g, viscera(cardID(2), 0), creature(cardID(3), 0, "Gray Merchant of Asphodel", 2, 4)}
		on, off := returnEdictPick(t, heuristic.DefaultConfig(), cards...), returnEdictPick(t, noSacrificeReturn(), cards...)
		if on != off {
			t.Errorf("token %v, owner %s: gave up %q, want %q as with the switch off", g.IsToken, g.Owner, on, off)
		}
	}
}

// Seed 10630002, turn 4: an outlet's payment of Bloodghast costs less than
// the same payment of a 2/1 that stays dead.
func TestAnOutletPricesBloodghastBelowAPlainBody(t *testing.T) {
	seer := viscera(cardID(1), 0)
	ghast := returningGhast(cardID(2))
	bear := creature(cardID(3), 0, "Bear", 2, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, ghast, bear), withTurn(4, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		sacMove(t, 0, cardID(1), "Sacrifice Bloodghast", cardID(2)),
		sacMove(t, 0, cardID(1), "Sacrifice Bear", cardID(3)))
	on := heuristic.NewWithConfig(heuristic.DefaultConfig())
	off := heuristic.NewWithConfig(noSacrificeReturn())
	if g, b := rankValue(t, off, in, "Sacrifice Bloodghast"), rankValue(t, off, in, "Sacrifice Bear"); g > b {
		t.Fatalf("switch off: Bloodghast %.2f above the Bear %.2f; the test no longer shows #8144", g, b)
	}
	if g, b := rankValue(t, on, in, "Sacrifice Bloodghast"), rankValue(t, on, in, "Sacrifice Bear"); g <= b {
		t.Errorf("Bloodghast's sacrifice %.2f is not above the Bear's %.2f", g, b)
	}
}
