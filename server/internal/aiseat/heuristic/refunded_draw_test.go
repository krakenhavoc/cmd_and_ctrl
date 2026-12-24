package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// refunded_draw_test.go — #7150: a draw that untaps the lands it costs is
// cast now, and counts what the bot's own board pays for the cast.

func talrandWithRow7150(id string) protocol.CardView {
	c := creature(id, 0, "Talrand, Sky Summoner", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 2/2 Drake with flying",
		Purpose: &protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery", Tokens: 1,
			CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2, CreatureTokenKeywords: "flying"}}}
	return c
}

func refundingSearch7150(id string) protocol.CardView {
	c := sorcery(id, 0, "Frantic Search", "{2}{R}", &protocol.PurposeView{Draws: 2, Discards: 2, RefundsLands: 3, Answers: &[]string{"value"}})
	c.TypeLine = "Instant"
	return c
}

// refundedDrawTable7150 is seat 0's `step` on its own turn, or seat 1's when
// active is 1, with card on offer, a filler card and `lands` untapped lands.
func refundedDrawTable7150(t *testing.T, card protocol.CardView, lands, active int, bf ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(card, spell(cardID(70), 0, "Filler", "{9}")), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(manaLands(lands, 0, 100), bf...)...), withTurn(9, active, "postcombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, card.InstanceID, "Cast "+card.Name))
}

func TestARefundedDrawCountsTheBotsCastTriggers(t *testing.T) {
	on := heuristic.New()
	off := withConfig(func(c *heuristic.Config) { c.RefundedDrawNow = false })
	// gain is what the switch adds to casting card.
	gain := func(card protocol.CardView, active int, bf ...protocol.CardView) float64 {
		in := refundedDrawTable7150(t, card, 5, active, bf...)
		return rankValue(t, on, in, "Cast "+card.Name) - rankValue(t, off, in, "Cast "+card.Name)
	}
	talrand := talrandWithRow7150(cardID(2))
	veyran := creature(cardID(3), 0, "Veyran, Voice of Duality", 2, 2)
	veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	theirs := talrandWithRow7150(cardID(4))
	theirs.Controller = seatID(1).String()
	once := talrandWithRow7150(cardID(5))
	once.AbilityRows[0].Purpose.OncePerTurn = true
	search := refundingSearch7150(cardID(20))
	short := refundingSearch7150(cardID(20))
	short.Purpose.RefundsLands = 2
	plain := refundingSearch7150(cardID(20))
	plain.Purpose.RefundsLands = 0

	one := gain(search, 0, talrand)
	if one < 2 {
		t.Fatalf("Talrand adds %.2f to Frantic Search, want a 2/2's worth", one)
	}
	if two := gain(search, 0, talrand, veyran); two < 1.99*one || two > 2.01*one {
		t.Errorf("Talrand with Veyran adds %.2f, want twice %.2f", two, one)
	}
	for name, got := range map[string]float64{
		"no payoff out":               gain(search, 0, veyran),
		"an opponent's Talrand":       gain(search, 0, theirs),
		"a once-a-turn row":           gain(search, 0, once),
		"an opponent's main phase":    gain(search, 1, talrand),
		"it gives back less than all": gain(short, 0, talrand),
		"it gives back nothing":       gain(plain, 0, talrand),
	} {
		if got != 0 {
			t.Errorf("%s: the switch adds %.2f, want nothing", name, got)
		}
	}

	in := refundedDrawTable7150(t, search, 5, 0, talrand)
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Fatalf("switch off: chose %q; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, on, in)); got != "Cast Frantic Search" {
		t.Errorf("chose %q, want Frantic Search for the Drake", got)
	}
}

// With exactly its cost untapped, a draw that untaps its lands is cast now:
// waiting for the end step holds no mana open that the cast does not give
// back. One that gives back less waits as before.
func TestADrawThatUntapsItsLandsIsNotHeld(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.RefundedDrawNow = false })
	talrand := talrandWithRow7150(cardID(2))
	table := func(refund, lands int) aiseat.Input {
		search := refundingSearch7150(cardID(20))
		search.Purpose.RefundsLands = refund
		return refundedDrawTable7150(t, search, lands, 0, talrand)
	}
	if got := chose(t, table(3, 3), decide(t, off, table(3, 3))); got != "Pass priority" {
		t.Fatalf("switch off: chose %q; the test shows nothing", got)
	}
	for _, tc := range []struct {
		refund int
		want   string
	}{{3, "Cast Frantic Search"}, {2, "Pass priority"}, {0, "Pass priority"}} {
		in := table(tc.refund, 3)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != tc.want {
			t.Errorf("untapping %d: chose %q (%s), want %q", tc.refund, got, d.Reason, tc.want)
		}
	}
	// Paid partly with a rock, it gives back only the lands it tapped.
	in := table(3, 2)
	rock := land(cardID(80), 0)
	rock.Name, rock.TypeLine = "Mind Stone", "Artifact"
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, rock)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("with a rock paying: chose %q (%s), want the hold", chose(t, in, d), d.Reason)
	}
}
