package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_board_counts_9070_test.go — #9070, group 1: a row
// whose amount is a count of the board (or of a graveyard) read as it
// resolves declares that read, so a batch that can't move the count is not
// asked about and one that can still is.

// t9070Kinds holds name to one row that declares cond's read and then
// want, and returns it.
func t9070Kinds(t *testing.T, name string, cond game.FootprintCond, want ...game.FootprintKind) game.TriggeredAbility {
	t.Helper()
	for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
		if len(r.Footprint) != len(want)+1 || r.Footprint[0].Kind != game.FootprintCondition || r.Footprint[0].Cond != cond {
			continue
		}
		same := true
		for i, k := range want {
			same = same && r.Footprint[i+1].Kind == k
		}
		if same {
			return r
		}
	}
	t.Errorf("%s: no row declares a %q read and %v", name, cond, want)
	return game.TriggeredAbility{}
}

func TestTheBoardCountRowsDeclareAFootprint(t *testing.T) {
	for _, n := range []string{"Tishana, Voice of Thunder", "Regal Force", "Duskana, the Rage Mother", "Armorcraft Judge"} {
		if fp := t9070Kinds(t, n, game.FootprintCondBoard, game.FootprintDraw).Footprint; len(fp) == 2 && !fp[1].AmountFromBoard {
			t.Errorf("%s: the draw does not say it is counted off the board", n)
		}
	}
	for _, n := range []string{"Mastery of the Unseen", "Wingmate Roc", "Conclave Phalanx", "Angel of Renewal", "Dwarven Priest"} {
		t9070Kinds(t, n, game.FootprintCondBoard, game.FootprintGainLife)
	}
	t9070Kinds(t, "Champion of Dusk", game.FootprintCondBoard, game.FootprintDraw, game.FootprintLoseLife)
	t9070Kinds(t, "Malakir Bloodwitch", game.FootprintCondBoard, game.FootprintLoseLifeEachOpponent, game.FootprintGainLife)
	t9070Kinds(t, "Desert Warfare", game.FootprintCondBoard, game.FootprintCreateToken)
	t9070Kinds(t, "Izoni, Thousand-Eyed", game.FootprintCondGraveyard, game.FootprintCreateToken)
	has := func(name string, kind game.FootprintKind) {
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == kind && r.Footprint[0].N == 1 {
				return
			}
		}
		t.Errorf("%s: no row declares %q", name, kind)
	}
	has("Lyra, Archangel of Dawn", game.FootprintCounterOnEachSubtype)
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Gourmand's Talent")) {
		if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintCounterOnEachCreature {
			return
		}
	}
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Gourmand's Talent")) {
		t.Logf("Gourmand's Talent row %+v", r.Footprint)
	}
	t.Error("Gourmand's Talent: no row declares a counter on each creature")
}

// t9070Enter casts a real creature card (or enchantment) onto a board that
// setup made, and settles the table: k8089Play for a card that triggers as
// it enters.
func t9070Enter(t *testing.T, card game.Card, setup func(g *game.Game, me, opp *game.Player), mode string) (bool, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	setup(g, me, opp)
	if mode != "" {
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
	}
	card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
	card.OracleID = effectstest.OracleByName(card.Name)
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", card.Name, err)
	}
	asked := k8089Settle(t, g, uuid.Nil, mode == "reversed")
	return asked, k8089Final(g)
}

func t9070Permanent(name, typeLine string) func(g *game.Game, me, opp *game.Player) {
	return func(g *game.Game, me, _ *game.Player) {
		effectstest.B21Push(g, me.ID, name, typeLine, effectstest.OracleByName(name), 1, 1)
	}
}

var (
	t9070Regal      = game.Card{Name: "Regal Force", TypeLine: "Creature — Elemental", Power: 5, Toughness: 5, Colors: []string{"G"}}
	t9070Champion   = game.Card{Name: "Champion of Dusk", TypeLine: "Creature — Vampire Knight", Power: 4, Toughness: 4, Colors: []string{"B"}}
	t9070Bloodwitch = game.Card{Name: "Malakir Bloodwitch", TypeLine: "Creature — Vampire Shaman", Power: 4, Toughness: 4, Colors: []string{"B"}}
	t9070Phalanx    = game.Card{Name: "Conclave Phalanx", TypeLine: "Creature — Human Soldier", Power: 2, Toughness: 4, Colors: []string{"W"}}
	t9070SoulWarden = t9070Permanent("Soul Warden", "Creature — Human Cleric")
)

func TestACountOfTheBoardBesideSoulWardenDoesNotAsk(t *testing.T) {
	for _, c := range []game.Card{t9070Regal, t9070Champion, t9070Bloodwitch, t9070Phalanx} {
		t.Run(c.Name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) { return t9070Enter(t, c, t9070SoulWarden, mode) })
		})
	}
}

// Regal Force beside a trigger that makes a green creature: the token is
// counted only if it is made first.
func TestACountOfTheBoardBesideATokenStillAsks(t *testing.T) {
	effects.Register(effects.Spec{OracleID: "test-9070-bear", Name: "Green Bear Probe", Triggered: []game.TriggeredAbility{
		effects.On(game.EventETB, func(ev game.Event, src *game.Card, _ game.Characteristic, g *game.Game) bool {
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && !c.IsToken() && c.IsCreature() && c.InstanceID != src.InstanceID
		}, "Green Bear Probe — create a Bear", effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Bear"), N: 1})),
	}})
	setup := func(g *game.Game, me, _ *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Green Bear Probe", "Enchantment", "test-9070-bear", false)
	}
	for _, c := range []struct {
		card    game.Card
		differs bool
	}{{t9070Regal, true}, {t9070Phalanx, true}, {t9070Champion, false}} {
		t.Run(c.card.Name, func(t *testing.T) {
			if asked, _ := t9070Enter(t, c.card, setup, ""); !asked {
				t.Error("no trigger-order prompt opened")
			}
			_, a := t9070Enter(t, c.card, setup, "offered")
			_, b := t9070Enter(t, c.card, setup, "reversed")
			if c.differs && a == b {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", a)
			}
		})
	}
}

// The amounts are counted for the elimination rule too: at 1 life the
// Champion's loss kills me unless Soul Warden's life comes first, and a
// drain an opponent can die to is asked about.
func TestACountedLossThatCouldKillStillAsks(t *testing.T) {
	low := func(who func(me, opp *game.Player) *game.Player) func(g *game.Game, me, opp *game.Player) {
		return func(g *game.Game, me, opp *game.Player) {
			t9070SoulWarden(g, me, opp)
			who(me, opp).Life = 1
		}
	}
	mine := low(func(me, _ *game.Player) *game.Player { return me })
	if asked, _ := t9070Enter(t, t9070Champion, mine, ""); !asked {
		t.Error("Champion of Dusk at 1 life did not ask")
	}
	_, a := t9070Enter(t, t9070Champion, mine, "offered")
	_, b := t9070Enter(t, t9070Champion, mine, "reversed")
	if a == b {
		t.Errorf("both orders give one game:\n%s", a)
	}
	// The draw that empties the library is a loss too (CR 104.3c).
	if asked, _ := t9070Enter(t, t9070Regal, func(g *game.Game, me, opp *game.Player) {
		t9070SoulWarden(g, me, opp)
		effectstest.B21Push(g, me.ID, "Green One", "Creature — Elf", "", 1, 1, "G")
		me.Library.Cards = me.Library.Cards[:1]
	}, ""); !asked {
		t.Error("Regal Force drawing past the library did not ask")
	}
}

// t9070OnCast registers a permanent whose one row is a real row of the
// named card, body and footprint both, moved onto "whenever a player casts
// a noncreature spell", so it can stand beside a k8089 probe.
func t9070OnCast(t *testing.T, card string, row game.TriggeredAbility) string {
	t.Helper()
	probe := k8089Cast(card + " row probe")
	probe.Effect, probe.Footprint = row.Effect, row.Footprint
	return k8089(card+" Row Probe", probe)
}

// t9070Setup puts something each counted row counts on my side.
func t9070Setup(_ *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
	effectstest.B21Push(g, me.ID, "Vampire", "Creature — Vampire", "", 2, 2, "G")
	for i := 0; i < 5; i++ {
		effectstest.B21Push(g, me.ID, "Desert", "Land — Desert", "", 0, 0)
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Corpse", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
}

// The real rows whose own trigger is not an entry, beside a life gain.
func TestTheOtherCountedRowsBesideALifeGainDoNotAsk(t *testing.T) {
	for name, row := range map[string]game.TriggeredAbility{
		"Wingmate Roc":             t9070Kinds(t, "Wingmate Roc", game.FootprintCondBoard, game.FootprintGainLife),
		"Mastery of the Unseen":    t9070Kinds(t, "Mastery of the Unseen", game.FootprintCondBoard, game.FootprintGainLife),
		"Duskana, the Rage Mother": t9070Kinds(t, "Duskana, the Rage Mother", game.FootprintCondBoard, game.FootprintDraw),
		"Desert Warfare":           t9070Kinds(t, "Desert Warfare", game.FootprintCondBoard, game.FootprintCreateToken),
		"Izoni, Thousand-Eyed":     t9070Kinds(t, "Izoni, Thousand-Eyed", game.FootprintCondGraveyard, game.FootprintCreateToken),
	} {
		t.Run(name, func(t *testing.T) {
			b := k8089Board{probes: []string{t9070OnCast(t, name, row), k8089Life}, setup: t9070Setup}
			k8089Same(t, func(mode string) (bool, string) { return k8089Play(t, b, mode) })
		})
	}
}

// Izoni reads the graveyard, so a creature card milled first is counted.
func TestIzoniBesideAMillStillAsks(t *testing.T) {
	mill := k8089("Self Mill Probe", k8089Cast("Self Mill Probe — mill a card", effects.MillCards{N: 1}))
	row := t9070Kinds(t, "Izoni, Thousand-Eyed", game.FootprintCondGraveyard, game.FootprintCreateToken)
	b := k8089Board{probes: []string{t9070OnCast(t, "Izoni Mill", row), mill}, setup: func(t *testing.T, g *game.Game, me, opp *game.Player, mine uuid.UUID) {
		t9070Setup(t, g, me, opp, mine)
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Milled", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}}
	if asked, _ := k8089Play(t, b, ""); !asked {
		t.Error("Izoni beside a mill did not ask")
	}
	_, x := k8089Play(t, b, "offered")
	_, y := k8089Play(t, b, "reversed")
	if x == y {
		t.Errorf("both orders give one game:\n%s", x)
	}
}

// Lyra's counter on each Angel beside a gain is the same in either order,
// and beside an Angel token it is not.
func TestACounterOnEachAngelAsksOnlyBesideAnotherAngel(t *testing.T) {
	angels := k8089("Angel Counter Probe", k8089Cast("Angel Counter Probe — a +1/+1 counter on each Angel you control", effects.CounterOnEachAngelYouControl{}))
	mine := func(_ *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
		effectstest.B21Push(g, me.ID, "Angel", "Creature — Angel", "", 4, 4)
	}
	k8089Same(t, func(mode string) (bool, string) {
		return k8089Play(t, k8089Board{probes: []string{angels, k8089Life}, setup: mine}, mode)
	})
	angel := k8089("Angel Token Probe", k8089Cast("Angel Token Probe — create a 4/4 Angel", effects.CreateToken{Template: game.Card{Name: "Angel", TypeLine: "Token Creature — Angel", Power: 4, Toughness: 4}, N: 1}))
	b := k8089Board{probes: []string{angels, angel}, setup: mine}
	if asked, _ := k8089Play(t, b, ""); !asked {
		t.Error("a counter on each Angel beside an Angel token did not ask")
	}
	_, x := k8089Play(t, b, "offered")
	_, y := k8089Play(t, b, "reversed")
	if x == y {
		t.Errorf("both orders give one game:\n%s", x)
	}
}
