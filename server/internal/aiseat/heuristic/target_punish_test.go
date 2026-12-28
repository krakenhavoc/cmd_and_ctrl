package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_punish_test.go is Config.PriceTargetPunishers (#9045): who is
// charged for which targeting.

func freeTargetPunishers() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceTargetPunishers = false })
}

// punisher is a creature of seat's whose triggered row declares tp.
func punisher(id string, seat int, name string, power int, tp protocol.TargetPunishView) protocol.CardView {
	c := creature(id, seat, name, power, 4)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Targeted", Purpose: &protocol.PurposeView{TargetPunish: &tp}}}
	return c
}

// punishTable is the bot's main phase at life, with a removal spell in
// hand, a pinger on the battlefield and a trigger of its own to aim, and
// the board bf. aims builds one move for the named targets.
func punishTable(t *testing.T, life int, bf []protocol.CardView, kind legal.Kind, targets ...map[string]string) aiseat.Input {
	t.Helper()
	spell := bigSpell(cardID(20))
	spell.TypeLine, spell.ManaCost = "Instant", "{1}{B}"
	pinger := creature(cardID(21), 0, "Pinger", 1, 1)
	pinger.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{T}: Destroy target creature."}}
	var move legal.Move
	opts := []viewOpt{
		withBattlefield(append(append([]protocol.CardView{pinger}, bf...), manaLands(7, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	}
	switch kind {
	case legal.KindCast:
		move = withMana(castMove(t, 0, spell.InstanceID, "aim", targets...), "{1}{B}")
	case legal.KindActivate:
		move = activateMove(t, 0, pinger.InstanceID, "aim", nil, targets...)
	default:
		opts = append(opts, withChoice(protocol.PendingChoiceView{ID: "aim", Kind: "pick_target", Chooser: seatID(0).String(),
			Reason: "target creature", Source: pinger.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1}}))
		move = choiceMove(t, 0, "aim", "aim", map[string]any{"target": targets[0]})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(spell), withLife(life)), newSeat(1), newSeat(2)}, opts...)
	return input(0, v, passMove(0), move)
}

// punished is what the switch takes off the one move of the table.
func punished(t *testing.T, in aiseat.Input) float64 {
	t.Helper()
	return valueOfMove(t, freeTargetPunishers(), in, 1) - valueOfMove(t, heuristic.New(), in, 1)
}

func TestWhichTargetingsArePunished(t *testing.T) {
	const cast, act, pick = legal.KindCast, legal.KindActivate, legal.KindChoice
	spike := protocol.TargetPunishView{DamageSourcePower: true, Hits: "each_opponent", SpellsOnly: true}
	giant := protocol.TargetPunishView{Damage: 2, Hits: "targeter", SpellsOnly: true}
	liege := protocol.TargetPunishView{LifeLoss: 4, Hits: "targeter", OpponentsOnly: true}
	mancer := protocol.TargetPunishView{Damage: 3, Hits: "targeter"}
	skirge := protocol.TargetPunishView{LifeLoss: 1, Hits: "controller"}
	id := cardID(30)
	for _, tc := range []struct {
		name string
		seat int
		tp   protocol.TargetPunishView
		kind legal.Kind
		want bool
	}{
		{"Skitterspike, a spell", 1, spike, cast, true},
		{"Skitterspike, an ability", 1, spike, act, false},
		{"Skitterspike, a trigger", 1, spike, pick, false},
		{"the bot's own Skitterspike", 0, spike, cast, false},
		{"Bonecrusher Giant, a spell", 1, giant, cast, true},
		{"the bot's own Bonecrusher Giant", 0, giant, cast, true},
		{"Ashenmoor Liege, a spell", 1, liege, cast, true},
		{"Ashenmoor Liege, an ability", 1, liege, act, true},
		{"Ashenmoor Liege, a trigger", 1, liege, pick, true},
		{"the bot's own Ashenmoor Liege", 0, liege, cast, false},
		{"Retromancer, a trigger", 1, mancer, pick, true},
		{"the bot's own Retromancer", 0, mancer, act, true},
		{"Tethered Skirge", 1, skirge, cast, false},
		{"the bot's own Tethered Skirge", 0, skirge, act, true},
	} {
		in := punishTable(t, 20, []protocol.CardView{punisher(id, tc.seat, tc.name, 3, tc.tp)}, tc.kind, cardTarget(id))
		if got := punished(t, in); (got > 0) != tc.want || got < 0 {
			t.Errorf("%s: charged %.2f, want a charge: %v", tc.name, got, tc.want)
		}
	}
	// A target beside it doesn't fire it.
	in := punishTable(t, 20, []protocol.CardView{punisher(id, 1, "Spike", 3, spike), creature(cardID(31), 1, "Bear", 2, 2)}, cast, cardTarget(cardID(31)))
	if got := punished(t, in); got != 0 {
		t.Errorf("a pick beside the Skitterspike was charged %.2f", got)
	}
}

// Thunderbreak Regent sees each Dragon its controller controls, once each;
// Leyline of Combustion sees everything, once for a spell.
func TestWatchedTargetsArePunished(t *testing.T) {
	regent := punisher(cardID(30), 1, "Thunderbreak Regent", 4, protocol.TargetPunishView{Damage: 3, Hits: "targeter", Watches: "your_dragons", OpponentsOnly: true})
	regent.TypeLine = "Creature — Dragon"
	dragon := creature(cardID(31), 1, "Dragon", 4, 4)
	dragon.TypeLine = "Creature — Dragon"
	bear := creature(cardID(32), 1, "Bear", 2, 2)
	other := creature(cardID(33), 2, "Another seat's Dragon", 4, 4)
	other.TypeLine = "Creature — Dragon"
	bf := []protocol.CardView{regent, dragon, bear, other}
	at := func(bf []protocol.CardView, targets ...map[string]string) float64 {
		return punished(t, punishTable(t, 40, bf, legal.KindCast, targets...))
	}
	one := at(bf, cardTarget(dragon.InstanceID))
	if one <= 0 {
		t.Errorf("a Dragon beside the Regent was charged %.2f", one)
	}
	if two := at(bf, cardTarget(dragon.InstanceID), cardTarget(regent.InstanceID)); two <= one {
		t.Errorf("two Dragons were charged %.2f, one %.2f", two, one)
	}
	for _, c := range []protocol.CardView{bear, other} {
		if got := at(bf, cardTarget(c.InstanceID)); got != 0 {
			t.Errorf("%s was charged %.2f", c.Name, got)
		}
	}
	ley := punisher(cardID(30), 1, "Leyline of Combustion", 0, protocol.TargetPunishView{Damage: 2, Hits: "targeter", Watches: "you_or_your_permanents", OpponentsOnly: true})
	bf = []protocol.CardView{ley, dragon, bear, other}
	one = at(bf, cardTarget(bear.InstanceID))
	if one <= 0 {
		t.Errorf("a permanent under the Leyline was charged %.2f", one)
	}
	if got := at(bf, playerTarget(1)); math.Abs(got-one) > 1e-6 {
		t.Errorf("its controller was charged %.2f, a permanent %.2f", got, one)
	}
	if got := at(bf, cardTarget(bear.InstanceID), cardTarget(dragon.InstanceID)); math.Abs(got-one) > 1e-6 {
		t.Errorf("one spell at two permanents was charged %.2f, at one %.2f", got, one)
	}
	if got := at(bf, cardTarget(other.InstanceID)); got != 0 {
		t.Errorf("another seat's permanent was charged %.2f", got)
	}
}

// Damage that takes the last life refuses the target, whatever it was worth.
func TestALethalPunisherIsNoTarget(t *testing.T) {
	spike := punisher(cardID(30), 1, "Skitterspike", 6, protocol.TargetPunishView{DamageSourcePower: true, Hits: "each_opponent", SpellsOnly: true})
	at := func(p *heuristic.Policy, life int) string {
		in := punishTable(t, life, []protocol.CardView{spike}, legal.KindCast, cardTarget(spike.InstanceID))
		return chose(t, in, decide(t, p, in))
	}
	if got := at(heuristic.New(), 6); got != passIt {
		t.Errorf("at 6 life chose %q; the 6 damage kills the bot", got)
	}
	if got := at(freeTargetPunishers(), 6); got != "aim" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	if got := at(heuristic.New(), 40); got != "aim" {
		t.Errorf("at 40 life chose %q; 6 life is a fair price for a 6/4", got)
	}
}
