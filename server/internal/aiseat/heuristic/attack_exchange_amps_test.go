package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_exchange_amps_test.go pins Config.AttackReadsExchangeAmps
// (attack_exchange_amps.go, #10003) on boards cut down from bot313's seed
// 31310103: heuristic1 controls Gisela, Blade of Goldnight, and the bot's
// attacker dies in a block it read as safe.

func noExchangeAmps(c *heuristic.Config) { c.AttackReadsExchangeAmps = false }

func giselaCard(id string, controller int, tapped bool) protocol.CardView {
	g := creature(id, controller, "Gisela, Blade of Goldnight", 5, 5)
	g.Abilities = []string{"flying", "first strike"}
	g.ManaCost = "{4}{R}{W}{W}"
	g.Tapped = tapped
	g.Purpose = &protocol.PurposeView{DamageBonus: giselaAmp()}
	return g
}

// exchangeBoard is the bot's attacker at seat 1 alone (the only attack
// offered), facing seat 1's untapped blockers and anything in others.
func exchangeBoard(t *testing.T, atk protocol.CardView, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{atk}, others...)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[1].Life = 15
	v := newView(seats, withBattlefield(cards...), withTurn(40, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, atk.InstanceID, 1))
}

func exchangeAttacked(t *testing.T, in aiseat.Input, mut func(*heuristic.Config)) (bool, string) {
	t.Helper()
	d := decideWith(t, in, mut)
	got := chose(t, in, d)
	return strings.HasPrefix(got, "Attack"), got + " (" + d.Reason + ")"
}

// Round 10: Rashmi (2/3) into Boltbender (4/2) reads as a trade. Under
// Gisela, Rashmi deals 1 and takes 8.
func TestAttackReadsGiselaOnTheBlockersSide(t *testing.T) {
	rashmi := creature(cardID(1), 0, "Rashmi, Eternities Crafter", 2, 3)
	rashmi.ManaCost = "{2}{G}{U}"
	bolt := creature(cardID(900), 1, "Boltbender", 4, 2)
	bolt.ManaCost = "{3}{R}"
	in := exchangeBoard(t, rashmi, bolt, giselaCard(cardID(901), 1, true))
	if ok, got := exchangeAttacked(t, in, nil); ok {
		t.Errorf("Rashmi into Boltbender beside Gisela: %s; want no attack, the block kills it for free", got)
	}
	if ok, got := exchangeAttacked(t, in, noExchangeAmps); !ok {
		t.Errorf("switch off: %s; want the old attack that was the miss", got)
	}
	// Without Gisela the block is the trade it always was, and the
	// switch changes nothing.
	plain := exchangeBoard(t, rashmi, bolt)
	on, gotOn := exchangeAttacked(t, plain, nil)
	off, gotOff := exchangeAttacked(t, plain, noExchangeAmps)
	if on != off {
		t.Errorf("no amplifier: on %s, off %s; want the same choice", gotOn, gotOff)
	}
}

// Round 9: Titania (6/6) into an untapped Gisela (5/5 first strike):
// printed, Gisela dies and Titania lives; under her own doubling and
// halving she deals 10 first and takes nothing.
func TestAttackReadsGiselaAsTheBlocker(t *testing.T) {
	titania := creature(cardID(1), 0, "Titania, Nature's Force", 6, 6)
	titania.ManaCost = "{2}{G}{G}{G}"
	in := exchangeBoard(t, titania, giselaCard(cardID(900), 1, false))
	if ok, got := exchangeAttacked(t, in, nil); ok {
		t.Errorf("Titania into Gisela: %s; want no attack, Gisela kills it first", got)
	}
	if ok, got := exchangeAttacked(t, in, noExchangeAmps); !ok {
		t.Errorf("switch off: %s; want the old attack that was the miss", got)
	}
	if heuristic.BaselineConfig().AttackReadsExchangeAmps {
		t.Error("BaselineConfig must read the exchange at printed power")
	}
}

// The bot's own Gisela works for it: its 3/3 kills a 4/4 blocker (6
// damage) and takes 2, so the block no longer kills it and the attack is
// made; printed, the 4/4 eats it.
func TestAttackReadsTheBotsOwnGisela(t *testing.T) {
	bear := creature(cardID(1), 0, "Grizzled Bear", 3, 3)
	ogre := creature(cardID(900), 1, "Hill Ogre", 4, 4)
	in := exchangeBoard(t, bear, ogre, giselaCard(cardID(901), 0, true))
	if ok, got := exchangeAttacked(t, in, nil); !ok {
		t.Errorf("3/3 into a 4/4 under the bot's Gisela: %s; want the attack, the block loses the Ogre", got)
	}
	if ok, got := exchangeAttacked(t, in, noExchangeAmps); ok {
		t.Errorf("switch off: %s; want no attack into a printed 4/4", got)
	}
}

// The same block at a planeswalker (walkerBestBlock): Rashmi at seat 1's
// Teferi, guarded by Boltbender beside Gisela, reads the trade printed and
// the free kill under Gisela.
func TestWalkerAttackReadsGiselaOnTheBlockersSide(t *testing.T) {
	board := func(gisela bool) aiseat.Input {
		rashmi := creature(cardID(1), 0, "Rashmi, Eternities Crafter", 2, 3)
		rashmi.ManaCost = "{2}{G}{U}"
		bolt := creature(cardID(900), 1, "Boltbender", 4, 2)
		bolt.ManaCost = "{3}{R}"
		cards := []protocol.CardView{rashmi, bolt, walkerCard(cardID(902), 1, "Teferi", 3)}
		if gisela {
			cards = append(cards, giselaCard(cardID(901), 1, true))
		}
		seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
		seats[1].Life = 41
		v := newView(seats, withBattlefield(cards...), withTurn(40, 0, "declare_attackers"))
		return input(0, v, passMove(0), walkerAttackMove(t, 0, cardID(1), cardID(902), "Teferi"))
	}
	in := board(true)
	if ok, got := exchangeAttacked(t, in, nil); ok {
		t.Errorf("Rashmi at Teferi past Boltbender beside Gisela: %s; want no attack, the block kills it for free", got)
	}
	if ok, got := exchangeAttacked(t, in, noExchangeAmps); !ok {
		t.Errorf("switch off: %s; want the old attack that reads a trade", got)
	}
	plain := board(false)
	on, gotOn := exchangeAttacked(t, plain, nil)
	off, gotOff := exchangeAttacked(t, plain, noExchangeAmps)
	if on != off {
		t.Errorf("no amplifier: on %s, off %s; want the same choice", gotOn, gotOff)
	}
}
