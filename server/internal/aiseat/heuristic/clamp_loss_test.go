package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_loss_test.go — #7243 and #7146: what a clamped creature costs.

// data26, 3-seat 56603 A: Localized Destruction left a 1/1 Human token
// indestructible until end of turn. The clamp onto it is priced as onto
// the plain 1/1 it is again next turn.
func TestClampIgnoresAKeywordThatEndsThisTurn(t *testing.T) {
	board := func(opts ...cardOpt) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(
			creature(cardID(2), 0, "Human", 1, 1, append([]cardOpt{func(c *protocol.CardView) { c.IsToken = true }}, opts...)...),
			skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0)))
	}
	saved := board(withAbilities("indestructible"), func(c *protocol.CardView) { c.TemporaryKeywords = []string{"indestructible"} })
	lasting := board(withAbilities("indestructible"))
	kill := clampMove(t, cardID(3), cardID(2), "Human")
	in := input(0, saved, passMove(0), kill)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != kill.Label {
		t.Errorf("the bot chose %q: the indestructible is gone at end of turn", got)
	}
	on := valueOf(t, heuristic.New(), saved, 1, passMove(0), kill)
	if want := valueOf(t, heuristic.New(), board(), 1, passMove(0), kill); math.Abs(on-want) > 1e-9 {
		t.Errorf("the clamp onto the saved Human is %.2f, onto a plain one %.2f", on, want)
	}
	if v := valueOf(t, heuristic.New(), lasting, 1, passMove(0), kill); v >= on {
		t.Errorf("a keyword that stays is charged: %.2f, not under %.2f", v, on)
	}
	// ClampCapsTokens (#7364) takes this token on its own, so it is off too.
	off := withConfig(func(c *heuristic.Config) { c.ClampDropsTemporary, c.ClampCapsTokens = false, false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Errorf("with the switch off the bot chose %q, want the old pass", got)
	}
}

// 53111 A and judged-f5f72642-1052-s0: a powerless or 1/1 flier for one
// mana is worth no more than a card and its mana, so two cards are taken.
func TestClampTakesTwoCardsForACheapFlier(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(
		creature(cardID(2), 0, "Pteramander", 1, 1, withCost("{U}"), withAbilities("flying")),
		skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0)))
	kill := clampMove(t, cardID(3), cardID(2), "Pteramander")
	in := input(0, v, passMove(0), kill)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != kill.Label {
		t.Errorf("the bot chose %q, want the clamp", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.ClampReplacementLoss = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Errorf("with the switch off the bot chose %q, want the old pass", got)
	}
}

// An early elf that the hand still needs for mana is not clamped as
// readily as one the bot has outgrown.
func TestClampChargesTheManaAnEarlyElfMakes(t *testing.T) {
	elf := creature(cardID(2), 0, "Llanowar Elves", 1, 1, withCost("{G}"))
	elf.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	board := func(lands int) protocol.GameView {
		cards := []protocol.CardView{elf, skullclamp(cardID(3), 0)}
		for i := 0; i < lands; i++ {
			cards = append(cards, land(cardID(10+i), 0))
		}
		big := creature(cardID(40), 0, "Big", 6, 6, withCost("{5}{G}{G}"))
		return newView([]protocol.PlayerView{newSeat(0, withHand(big)), newSeat(1)}, withBattlefield(cards...))
	}
	kill := clampMove(t, cardID(3), cardID(2), "Llanowar Elves")
	early := valueOf(t, heuristic.New(), board(2), 1, passMove(0), kill)
	late := valueOf(t, heuristic.New(), board(6), 1, passMove(0), kill)
	if late-early < 0.99 {
		t.Errorf("the clamp onto the elf is %.2f with two lands and %.2f with six: the mana was not charged", early, late)
	}
}

// judged-fe3289e2-1638-s2: after combat, the clamp moves off the commander
// onto the token Spirit-Sister's Call sacrifices at the end step.
func TestClampMovesOntoTheCreatureASacrificeTakes(t *testing.T) {
	board := func(step string) protocol.GameView {
		call := permanent(cardID(5), "Spirit-Sister's Call", "Enchantment")
		call.Controller, call.Owner = seatID(0).String(), seatID(0).String()
		call.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Choose a permanent card in your graveyard; you may sacrifice a permanent sharing a card type with it to return it"}}
		me := newSeat(0)
		me.Graveyard.Cards = []protocol.CardView{creature(cardID(6), 0, "Fear of Sleep Paralysis", 6, 6)}
		me.Graveyard.Count = 1
		return newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(
			creature(cardID(1), 0, "Aminatou, Veil Piercer", 7, 7, commander()),
			creature(cardID(2), 0, "Angel", 4, 4, withAbilities("flying"), func(c *protocol.CardView) { c.IsToken = true }),
			skullclamp(cardID(3), 0, attachedToCard(cardID(1))), call,
			land(cardID(10), 0), land(cardID(11), 0)), withTurn(8, 0, step))
	}
	move := clampMove(t, cardID(3), cardID(2), "Angel")
	for _, tc := range []struct {
		name, step string
		policy     *heuristic.Policy
		want       string
	}{
		{"after combat", "postcombat_main", heuristic.New(), move.Label},
		{"before combat", "precombat_main", heuristic.New(), passMove(0).Label},
		{"off", "postcombat_main", withConfig(func(c *heuristic.Config) { c.CreditClampDeaths = false }), passMove(0).Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input(0, board(tc.step), passMove(0), move)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("the bot chose %q, want %q", got, tc.want)
			}
		})
	}
}

// judged-f5f72642-1052-s0: the last Treasure is the only mana, so the card
// it exiles can be played only if it is a land. With a second and third
// Treasure the card can be cast.
func TestAnImpulseWithNoManaLeftIsOnlyALand(t *testing.T) {
	value := &[]string{"value"}
	in := func(n int) aiseat.Input {
		breaker := creature(cardID(1), 0, "Professional Face-Breaker", 2, 3)
		breaker.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: impulseLabel, Purpose: &protocol.PurposeView{Impulse: 1, Answers: value}}}
		breaker.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: impulseLabel, Purpose: &protocol.PurposeView{Impulse: 1, Answers: value}}}
		cards := []protocol.CardView{breaker}
		for i := 0; i < n; i++ {
			tr := permanent(cardID(20+i), "Treasure", "Token Artifact — Treasure")
			tr.Controller, tr.Owner, tr.IsToken = seatID(0).String(), seatID(0).String(), true
			tr.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}"}}
			cards = append(cards, tr)
		}
		me := newSeat(0)
		me.LandDropsPerTurn = 1
		mv := activateMove(t, 0, cardID(1), impulseLabel, nil)
		return input(0, newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(cards...)), passMove(0), mv)
	}
	off := withConfig(func(c *heuristic.Config) { c.ImpulseNeedsMana = false })
	one, three := in(1), in(3)
	if a, b := valueOfMove(t, heuristic.New(), one, 1), valueOfMove(t, off, one, 1); b-a < 0.5 {
		t.Errorf("the last Treasure's impulse is %.2f, %.2f with the switch off: want a land's chance", a, b)
	}
	if a, b := valueOfMove(t, heuristic.New(), three, 1), valueOfMove(t, off, three, 1); math.Abs(a-b) > 1e-9 {
		t.Errorf("with two Treasures left the impulse is %.2f, want %.2f", a, b)
	}
}

const impulseLabel = "Sacrifice a Treasure: Exile the top card of your library. You may play that card this turn."
