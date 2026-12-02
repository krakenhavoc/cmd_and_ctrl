package testsl

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const liquidFireOracle = "867d603d-3aa4-4160-9112-a18f795f3d53"

var liquidFireMana = []string{"R", "R", "C", "C", "C", "C"}

// liquidFireBoard is a seat with a big creature for an opponent.
func liquidFireBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.P2Tough(g, opp.ID, "Victim")
	return g, me, opp, victim
}

func liquidFireCast(t *testing.T, g *game.Game, victim uuid.UUID, x int) (uuid.UUID, error) {
	t.Helper()
	return effectstest.AssistCardCastXErr(t, g, "Liquid Fire", "Sorcery", liquidFireOracle, "{4}{R}{R}", liquidFireMana, x,
		[]game.TargetRef{{Kind: game.TargetCard, ID: victim}})
}

// The chosen number splits the 5 damage: X to the creature, 5 minus X
// to its controller, at every number from 0 to 5.
func TestLiquidFireSplitsByTheChosenNumber(t *testing.T) {
	for x := 0; x <= 5; x++ {
		g, _, opp, victim := liquidFireBoard(t)
		life := effectstest.LifeOf(g, opp.ID)
		if _, err := liquidFireCast(t, g, victim, x); err != nil {
			t.Fatalf("X=%d: cast refused: %v", x, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.DamageMarkedOn(g, victim); got != x {
			t.Errorf("X=%d: creature has %d damage, want %d", x, got, x)
		}
		if got := effectstest.LifeOf(g, opp.ID); got != life-(5-x) {
			t.Errorf("X=%d: controller life %d, want %d", x, got, life-(5-x))
		}
	}
}

// A number above 5 is refused as the spell is cast (CR 601.2b), and so
// is a negative one.
func TestLiquidFireRefusesANumberAboveFive(t *testing.T) {
	for _, x := range []int{6, -1} {
		g, me, _, victim := liquidFireBoard(t)
		id, err := liquidFireCast(t, g, victim, x)
		if err == nil {
			t.Fatalf("X=%d: cast accepted", x)
		}
		if !me.Hand.Contains(id) {
			t.Errorf("X=%d: the refused spell left the hand", x)
		}
	}
}

// The client is asked for the number: the cost view demands X and the
// card's x_max stops the picker at 5.
func TestLiquidFireViewAsksForTheNumber(t *testing.T) {
	g, me, _, _ := liquidFireBoard(t)
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Liquid Fire", TypeLine: "Sorcery", ManaCost: "{4}{R}{R}",
		OracleID: liquidFireOracle, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	effectstest.AdvanceToMain(t, g)
	v := protocol.ViewOfGameFor(g, me.ID.String())
	var card *protocol.CardView
	for _, s := range v.Seats {
		for i := range s.Hand.Cards {
			if s.Hand.Cards[i].InstanceID == spell.String() {
				card = &s.Hand.Cards[i]
			}
		}
	}
	if card == nil || card.AdditionalCost == nil || !card.AdditionalCost.DemandsX {
		t.Fatalf("view = %+v, want an additional cost that demands X", card)
	}
	if card.AdditionalCost.Label != "Choose a number between 0 and 5" {
		t.Errorf("label %q", card.AdditionalCost.Label)
	}
	if card.XMax == nil || *card.XMax != 5 {
		t.Errorf("x_max = %v, want 5", card.XMax)
	}
}

// The bot's move list offers the cast with a number the engine accepts,
// never above 5.
func TestLiquidFireIsOfferedToTheBotLegally(t *testing.T) {
	g, me, _, victim := liquidFireBoard(t)
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Liquid Fire", TypeLine: "Sorcery", ManaCost: "{4}{R}{R}",
		OracleID: liquidFireOracle, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, liquidFireMana...)
	var move *legal.Move
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeCastSpell && m.Source == spell {
			m := m
			move = &m
		}
	}
	if move == nil {
		t.Fatal("the enumerator offers no Liquid Fire cast")
	}
	var p struct {
		XValue int `json:"x_value"`
	}
	if err := json.Unmarshal(move.Params, &p); err != nil {
		t.Fatalf("move params: %v", err)
	}
	if p.XValue < 0 || p.XValue > 5 {
		t.Fatalf("move announces X=%d", p.XValue)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: p.XValue,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}, Strict: true}); err != nil {
		t.Fatalf("the enumerated move is refused: %v", err)
	}
}
