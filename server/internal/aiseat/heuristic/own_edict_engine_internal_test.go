package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_edict_engine_internal_test.go pins Config.PriceOwnEdictEngines
// (#9281): the bot's own Grave Pact is priced by the creatures its first few
// deaths take from the opponents.

const (
	pactLabel    = "Each other player sacrifices a creature"
	dictateLabel = "Each opponent sacrifices a creature"
)

func edictPurpose(subtype string) *protocol.PurposeView {
	remove := []string{"remove"}
	return &protocol.PurposeView{DeathPayoff: true, Answers: &remove, FiresSubtype: subtype}
}

// pact is an edict engine of seat's with the row label.
func pact(id string, seat uuid.UUID, label, subtype string) protocol.CardView {
	c := loopEnchantment(id, seat.String(), protocol.PurposeView{})
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label, Purpose: edictPurpose(subtype)}}
	return c
}

func edictBody(id string, seat uuid.UUID, power int) protocol.CardView {
	c := deathBody(id, seat)
	c.Power, c.Toughness = power, power
	return c
}

func edictToken(id string, seat uuid.UUID) protocol.CardView {
	c := edictBody(id, seat, 1)
	c.IsToken = true
	return c
}

// freeOutlet is an enchantment that sacrifices a creature for nothing.
func freeOutlet(id string, seat uuid.UUID) protocol.CardView {
	c := loopEnchantment(id, seat.String(), protocol.PurposeView{})
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Scry 1.", SacrificeOutlet: true}}
	return c
}

func teysa(seat uuid.UUID) protocol.CardView {
	c := edictBody("teysa", seat, 5)
	c.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	return c
}

// opposing is seat B's 2/2, 3/3 and 4/4 and seat C's 2/2 and 3/3.
func opposing() []protocol.CardView {
	return []protocol.CardView{
		edictBody("b4", seatB, 4), edictBody("b2", seatB, 2), edictBody("b3", seatB, 3),
		edictBody("c3", seatC, 3), edictBody("c2", seatC, 2),
	}
}

// pactPrice is what Grave Pact in the bot's hand adds beside board, and what
// each /n body is worth.
func pactPrice(t *testing.T, on bool, hand []protocol.CardView, board ...protocol.CardView) float64 {
	t.Helper()
	cfg := DefaultConfig()
	cfg.PriceOwnEdictEngines = on
	p := NewWithConfig(cfg)
	c := pact("pact", seatA, pactLabel, "")
	return p.engineYieldValue(deathBoard(t, p, [3]int{30, 30, 30}, append(hand, c), board...), &c)
}

func bodyWorth(n int) float64 {
	w := DefaultConfig().Weights
	return float64(n) * (w.Power + w.Toughness)
}

func wantPrice(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: %.4f, want %.4f", name, got, want)
	}
}

func TestOwnPactPricedByWhatItsDeathsTake(t *testing.T) {
	fodder := []protocol.CardView{edictBody("a1", seatA, 1), edictBody("a2", seatA, 1)}
	board := append(fodder, opposing()...)
	first := edictVictimShare * (bodyWorth(2) + bodyWorth(2)) / 2
	second := edictVictimShare * (bodyWorth(3) + bodyWorth(3)) / 2

	// Two creatures, no outlet: the two cheapest of each opponent's.
	plain := pactPrice(t, true, nil, board...)
	wantPrice(t, "two creatures", plain, edictDeathShare*(first+second))
	// A free outlet makes the deaths that would not have come, each at the
	// creature it costs.
	fed := pactPrice(t, true, nil, append(board, freeOutlet("altar", seatA))...)
	wantPrice(t, "two creatures and an outlet", fed, plain+(1-edictDeathShare)*(max(first-bodyWorth(1), 0)+max(second-bodyWorth(1), 0)))
	if fed <= plain {
		t.Errorf("an outlet adds nothing: %.2f against %.2f", fed, plain)
	}
	// One in hand is not counted.
	wantPrice(t, "an outlet in hand", pactPrice(t, true, []protocol.CardView{freeOutlet("altar", seatA)}, board...), plain)
	// Off, it is the flat price.
	wantPrice(t, "switch off", pactPrice(t, false, nil, board...), 0)
}

func TestOwnPactWithNothingToDieOrToTake(t *testing.T) {
	mine := []protocol.CardView{edictBody("a1", seatA, 1), edictBody("a2", seatA, 1), freeOutlet("altar", seatA)}
	wantPrice(t, "no creature of its own", pactPrice(t, true, nil, append(opposing(), freeOutlet("altar", seatA))...), 0)
	wantPrice(t, "no creature opposing", pactPrice(t, true, nil, mine...), 0)
	// A token goes first, at TokenLossShare, so a wall of them guards the 4/4.
	tokens := append(mine[:2:2], edictBody("b4", seatB, 4), edictToken("t1", seatB), edictToken("t2", seatB))
	got := pactPrice(t, true, nil, tokens...)
	wantPrice(t, "two tokens before a 4/4", got, 2*edictDeathShare*edictVictimShare*DefaultConfig().TokenLossShare*bodyWorth(1)/2)
	if got >= 0.6 {
		t.Errorf("tokens alone price it at %.2f, want little", got)
	}
}

func TestOwnPactBesideTeysaTakesTwoADeath(t *testing.T) {
	one := append([]protocol.CardView{edictBody("a1", seatA, 5)}, opposing()...)
	alone := append([]protocol.CardView{teysa(seatA)}, opposing()...)
	doubled := append(one[:len(one):len(one)], teysa(seatA))
	general := append([]protocol.CardView{edictBody("a1", seatA, 5)}, opposing()...)
	general[0].IsCommander = true
	first := edictVictimShare * bodyWorth(2)
	wantPrice(t, "one creature", pactPrice(t, true, nil, one...), edictDeathShare*first)
	wantPrice(t, "Teysa alone", pactPrice(t, true, nil, alone...), 0)
	wantPrice(t, "the commander alone", pactPrice(t, true, nil, general...), 0)
	wantPrice(t, "one creature beside Teysa", pactPrice(t, true, nil, doubled...), edictDeathShare*(first+edictVictimShare*bodyWorth(3)))
}

// A second engine is worth what it takes beyond the first.
func TestASecondEdictEngineCountsOnlyWhatItAdds(t *testing.T) {
	board := append([]protocol.CardView{edictBody("a1", seatA, 1)}, opposing()...)
	alone := pactPrice(t, true, nil, board...)
	second := pactPrice(t, true, nil, append(board, pact("dictate", seatA, dictateLabel, ""))...)
	wantPrice(t, "beside Dictate", second, edictDeathShare*edictVictimShare*bodyWorth(3))
	if alone <= 0 {
		t.Fatalf("alone it is worth %.2f", alone)
	}
	// Three deaths of the first take everything there is.
	full := append([]protocol.CardView{edictBody("a1", seatA, 1), edictBody("a2", seatA, 1), edictBody("a3", seatA, 1),
		pact("dictate", seatA, dictateLabel, "")}, opposing()...)
	wantPrice(t, "the first engine's deaths take every creature", pactPrice(t, true, nil, full...), 0)
}

// Rampage of the Valkyries sees only an Angel die.
func TestASubtypeEdictEngineNeedsThatCreature(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	c := pact("rampage", seatA, pactLabel, "Angel")
	board := append([]protocol.CardView{edictBody("a1", seatA, 1)}, opposing()...)
	wantPrice(t, "a Human", p.ownEdictEngineValue(deathBoard(t, p, [3]int{30, 30, 30}, nil, board...), &c), 0)
	board[0].TypeLine = "Creature — Angel"
	wantPrice(t, "an Angel", p.ownEdictEngineValue(deathBoard(t, p, [3]int{30, 30, 30}, nil, board...), &c), edictDeathShare*edictVictimShare*bodyWorth(2))
}

// At a team table the teammate is no victim, and what "each other player"
// takes from it is a cost; "each opponent" leaves it alone.
func TestAnOwnEdictEngineAndTheTeammate(t *testing.T) {
	price := func(label string, mate ...protocol.CardView) float64 {
		board := append([]protocol.CardView{edictBody("a1", lossSeat(0), 1), edictBody("o2", lossSeat(2), 2), edictBody("o3", lossSeat(3), 3)}, mate...)
		st, cfg := lossState(t, true, board...)
		c := pact("pact", lossSeat(0), label, "")
		return NewWithConfig(cfg).ownEdictEngineValue(st, &c)
	}
	mate := edictBody("m1", lossSeat(1), 1)
	alone := price(dictateLabel)
	wantPrice(t, "each opponent", alone, edictDeathShare*edictVictimShare*(bodyWorth(2)+bodyWorth(3))/2)
	wantPrice(t, "each opponent, with a teammate's creature", price(dictateLabel, mate), alone)
	wantPrice(t, "each other player, with a teammate's creature", price(pactLabel, mate), alone-edictDeathShare*edictVictimShare*bodyWorth(1))
	wantPrice(t, "each other player, taking the teammate's best", price(pactLabel, edictBody("m9", lossSeat(1), 9)), 0)
}

// The victims' deaths drain the bot through an opponent's Blood Artist: a
// cost at 30 life, and no price at all at 1, where the first death kills it.
func TestOwnPactPaysTheOpponentsDrains(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	c := pact("pact", seatA, pactLabel, "")
	board := append([]protocol.CardView{edictBody("a1", seatA, 1)}, opposing()...)
	price := func(life int, bf []protocol.CardView) float64 {
		return p.ownEdictEngineValue(deathBoard(t, p, [3]int{life, 30, 30}, nil, bf...), &c)
	}
	drain := loopEnchantment("bastion", seatB.String(), protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1})
	drained := append(board, drain)
	plain, paid := price(30, board), price(30, drained)
	if paid <= 0 || paid >= plain {
		t.Errorf("beside a drain at 30 life: %.2f, want less than %.2f and more than 0", paid, plain)
	}
	if low := price(1, board); low <= 0 {
		t.Errorf("at 1 life with no drain about: %.2f, want a price", low)
	}
	wantPrice(t, "at 1 life beside a drain", price(1, drained), 0)
}
