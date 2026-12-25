package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_row_test.go is Config.PriceExtraCombatRows (#8300): an
// activated row's added combat (Aggravated Assault's "{3}{R}{R}: Untap
// all creatures you control. After this main phase, there is an
// additional combat phase followed by an additional main phase.") is
// priced by the attacks it adds, as #8287 prices a spell's.

func noExtraCombatRows() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceExtraCombatRows = false
	return heuristic.NewWithConfig(cfg)
}

const assaultLabel = "Activate Aggravated Assault"

// assaultTable is the bot's main phase in step: Aggravated Assault, three
// 4/4s (tapped and logged as attackers this turn when attacked is set,
// summoning sick when sick is), five untapped Mountains, an opponent on
// oppLife with no creatures, and a vanilla 4/4 for {3}{R} in hand when
// body is set.
func assaultTable(t *testing.T, step string, oppLife int, attacked, sick, body bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	bf := manaLands(5, 0, 90)
	var log []protocol.LogEvent
	for i := 0; i < 3; i++ {
		c := creature(cardID(10+i), 0, "Bear", 4, 4)
		c.SummoningSick = sick
		if attacked {
			c.Tapped = true
			log = append(log, protocol.LogEvent{Kind: protocol.LogAttack, Turn: 6, CardID: c.InstanceID})
		}
		bf = append(bf, c)
	}
	assault := protocol.CardView{
		InstanceID: cardID(3), Name: "Aggravated Assault", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{R}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", ManaCost: "{3}{R}{R}", SorcerySpeed: true,
			Label:   "{3}{R}{R}: Untap all creatures you control. After this main phase, there is an additional combat phase followed by an additional main phase.",
			Purpose: &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "untapped"},
		}},
	}
	bf = append(bf, assault)
	var hand []protocol.CardView
	moves := []legal.Move{passMove(0), activate(t, 0, cardID(3), assaultLabel, nil)}
	if body {
		giant := creature(cardID(2), 0, "Hill Giant", 4, 4)
		giant.ManaCost = "{3}{R}"
		hand = append(hand, giant)
		moves = append(moves, castMove(t, 0, cardID(2), "Cast Hill Giant"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(hand...)), newSeat(1, withLife(oppLife))},
		withBattlefield(bf...), withTurn(6, 0, step))
	v.Log = log
	return v, moves
}

// Before the turn's first combat the added combat only comes first: the
// creatures that attack in it are tapped for the turn's own, so the five
// mana buy nothing. With the switch off the flat ActivateBase spends it.
func TestExtraCombatRowWaitsBeforeCombat(t *testing.T) {
	v, moves := assaultTable(t, "precombat_main", 12, false, false, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("decided %d (%s); before combat the added combat adds no attack, so it waits", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatRows(), v, moves...); i != 1 {
		t.Errorf("with the switch off the row was not activated; the test no longer shows the difference")
	}
}

// After the three 4/4s attacked, the row untaps them for 12 more at a
// seat on 12: it beats the vanilla 4/4, which the flat price loses to.
func TestExtraCombatRowIsActivatedForTheKillAfterCombat(t *testing.T) {
	v, moves := assaultTable(t, "postcombat_main", 12, true, false, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the untapped team kills, so the row goes", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatRows(), v, moves...); i == 1 {
		t.Errorf("with the switch off the row was activated too; the test no longer shows the difference")
	}
}

// "Untap all creatures you control" reaches the ones that stayed home
// too: three untapped 4/4s that did not attack kill the seat on 12.
func TestExtraCombatRowCountsCreaturesThatStayedHome(t *testing.T) {
	v, moves := assaultTable(t, "postcombat_main", 12, false, false, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the three 4/4s at home attack in the added combat for the kill", i, why)
	}
}

// Summoning-sick creatures can't attack in the added combat either.
func TestExtraCombatRowSkipsSummoningSickCreatures(t *testing.T) {
	v, moves := assaultTable(t, "postcombat_main", 12, false, true, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("decided %d (%s); no creature can attack, so the row adds nothing", i, why)
	}
}

func TestPriceExtraCombatRowsIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceExtraCombatRows || heuristic.BaselineConfig().PriceExtraCombatRows {
		t.Fatal("PriceExtraCombatRows wants on in DefaultConfig and off in BaselineConfig")
	}
}
