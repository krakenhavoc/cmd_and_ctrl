package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_energy_8489_test.go — #8489: Aetherstorm Roc's "you
// may pay {E}{E}. If you do, …" and Satya's attacking token copy were
// closures, so each asked "The game can't yet compare …" beside Goldspan
// Dragon's Treasure, where no order can show. An energy payment beside
// anything that changes the same player's energy still asks.

const (
	e8489Roc          = "06f09e5a-5cfb-437f-9dd1-1682d71f4e7f"
	e8489Satya        = "ce8af7dd-49df-4419-9776-4157efc60b0f"
	e8489Miner        = "92045f6c-9ec2-4bf0-826c-e21ef253011c"
	e8489Rhino        = "d8841f3a-f3ff-42ca-89a8-0cc1c3ca6a6c"
	e8489BladeSplicer = "194166ad-0179-42a3-86b9-ba7f322ec576"
)

// e8489Board is my side of an attack: each attacker declared at one
// opponent, who has one untapped Bear.
type e8489Board struct {
	g       *game.Game
	me, opp *game.Player
	bear    uuid.UUID
}

func e8489New(t *testing.T, energy int) *e8489Board {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	b := &e8489Board{g: g, me: me, opp: effectstest.M3cb1Opponent(g)}
	b.bear = effectstest.B12Creature(g, b.opp.ID, "Bear", "Creature — Bear", 2, 2)
	if energy > 0 {
		effectstest.SetEnergy(t, g, me, energy)
	}
	return b
}

func (b *e8489Board) push(name, typeLine, oracle string, p, tough int, keywords ...string) uuid.UUID {
	return effectstest.M3cb1Push(b.g, b.me.ID, game.Card{Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: p, Toughness: tough, Keywords: keywords})
}

func (b *e8489Board) goldspan() uuid.UUID {
	return b.push("Goldspan Dragon", "Creature — Dragon", goldspanDragonOracle, 4, 4, "flying", "haste")
}

func (b *e8489Board) satya() uuid.UUID {
	return b.push("Satya, Aetherflux Genius", "Legendary Creature — Human Artificer", e8489Satya, 3, 5, "menace", "haste")
}

func (b *e8489Board) roc() uuid.UUID {
	return b.push("Aetherstorm Roc", "Creature — Bird", e8489Roc, 3, 3, "flying")
}

func (b *e8489Board) miner() uuid.UUID {
	return b.push("Aethergeode Miner", "Creature — Dwarf Scout", e8489Miner, 3, 1)
}

// attack declares the attackers, answers each target pick with the first
// of targets it takes, and returns the trigger-order prompt, if one opened.
func (b *e8489Board) attack(t *testing.T, targets []uuid.UUID, attackers ...uuid.UUID) *game.PendingChoice {
	t.Helper()
	effectstest.DeclareAttack(t, b.g, b.opp.ID, attackers...)
	for range targets {
		pick := effectstest.PickTargetPrompt(t, b.g)
		var err error
		for _, id := range targets {
			if err = b.g.ResolvePickTarget(pick.ID, pick.Chooser, game.TargetRef{Kind: game.TargetCard, ID: id}); err == nil {
				break
			}
		}
		if err != nil {
			t.Fatalf("no target taken: %v", err)
		}
	}
	return effectstest.TriggerOrderPrompt(b.g)
}

// settle resolves the stack, paying every energy payment asked for and
// sending Satya's token at the first thing offered, what Satya attacks. It
// fails on any other prompt.
func (b *e8489Board) settle(t *testing.T) {
	t.Helper()
	for i := 0; i < 32; i++ {
		if len(b.g.PendingChoices) > 0 {
			c := b.g.PendingChoices[0]
			if c.Kind == game.PendingChoicePayAmount {
				effectstest.SendTokensAt(t, b.g, b.me.ID, 0)
				continue
			}
			if c.Kind != game.PendingChoicePayUnless {
				t.Fatalf("a %q prompt opened as the batch resolved: %q", c.Kind, c.Reason)
			}
			if err := b.g.ResolvePayUnless(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("paying: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(b.g) {
			return
		}
		effectstest.PassPriorityAroundTable(t, b.g)
	}
	t.Fatal("the stack never emptied")
}

func (b *e8489Board) treasures() int { return len(effectstest.S46Tokens(b.g, b.me.ID, "Treasure")) }

func TestEnergyRowsDeclareTheirSteps(t *testing.T) {
	kinds := func(steps []game.FootprintStep) (out []game.FootprintKind) {
		for _, s := range steps {
			out = append(out, s.Kind)
			for _, p := range s.Paid {
				out = append(out, p.Kind)
			}
		}
		return out
	}
	for _, tc := range []struct {
		oracle string
		row    int
		want   []game.FootprintKind
	}{
		{e8489Roc, 1, []game.FootprintKind{game.FootprintPayEnergy, game.FootprintCounterOnSource, game.FootprintTapTargets}},
		{e8489Rhino, 1, []game.FootprintKind{game.FootprintPayEnergy, game.FootprintCounterOnSource}},
		{e8489Satya, 0, []game.FootprintKind{game.FootprintCreateTokenCopyOfTarget, game.FootprintEnergy}},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok {
			t.Fatalf("%s is not registered", tc.oracle)
		}
		got := kinds(effects.FootprintOfRow(spec.Triggered[tc.row]))
		if len(got) != len(tc.want) {
			t.Errorf("%s row %d declares %v, want %v", spec.Name, tc.row, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s row %d declares %v, want %v", spec.Name, tc.row, got, tc.want)
				break
			}
		}
	}
}

// Seed 7474004 t9 and t10: two and three Goldspan Dragons beside the Roc.
func TestRocsEnergyPaymentBesideTreasuresDoesNotAsk(t *testing.T) {
	for _, dragons := range []int{1, 2, 3} {
		b := e8489New(t, 3)
		roc := b.roc()
		attackers := []uuid.UUID{roc}
		for range dragons {
			attackers = append(attackers, b.goldspan())
		}
		if c := b.attack(t, []uuid.UUID{b.bear}, attackers...); c != nil {
			t.Fatalf("%d Dragons beside the Roc asked: %q", dragons, c.TriggerOrderWhy)
		}
		b.settle(t)
		if got := b.treasures(); got != dragons {
			t.Errorf("%d Treasures, want %d", got, dragons)
		}
		if got := effectstest.EnergyOf(b.me); got != 1 {
			t.Errorf("energy %d after paying {E}{E} of 3, want 1", got)
		}
		if got := effectstest.LayeredCard(t, b.g, roc).Counters[game.CounterPlusOne]; got != 1 {
			t.Errorf("%d +1/+1 counters on the Roc, want 1", got)
		}
		if !effectstest.LayeredCard(t, b.g, b.bear).Tapped {
			t.Error("the target was not tapped")
		}
	}
}

// Seed 7474004 t9: the Roc's target was goaded, and the legacy "the goad
// ends" trigger that lists it does nothing.
func TestTapOfAGoadedCreatureBesideATreasureDoesNotAsk(t *testing.T) {
	b := e8489New(t, 2)
	source := b.push("Goader", "Creature — Human", "", 1, 1)
	b.g.WithWriteLock(func() {
		c, _ := b.g.LookupCardForEffect(source)
		item := game.NewTriggeredItem(&c, "goads it")
		item.ID, item.Targets = uuid.New(), effectstest.CardRefs(b.bear)
		if err := effects.GoadTarget(b.g, item); err != nil {
			t.Fatalf("goad: %v", err)
		}
	})
	if len(b.g.DelayedTriggers) != 1 {
		t.Fatalf("%d delayed triggers after a goad, want the legacy one", len(b.g.DelayedTriggers))
	}
	if c := b.attack(t, []uuid.UUID{b.bear}, b.roc(), b.goldspan()); c != nil {
		t.Fatalf("tapping a goaded creature beside a Treasure asked: %q", c.TriggerOrderWhy)
	}
}

// Seeds 7474004 t5 and t8, 7474005 t6: Satya copies the Dragon beside the
// Dragon's Treasure. Seed 7474007 t5 adds Aethergeode Miner's {E}{E}.
func TestSatyasCopyOfGoldspanBesideTreasureDoesNotAsk(t *testing.T) {
	for _, miner := range []bool{false, true} {
		b := e8489New(t, 0)
		dragon := b.goldspan()
		attackers, energy := []uuid.UUID{b.satya(), dragon}, 2
		if miner {
			attackers, energy = append(attackers, b.miner()), 4
		}
		if c := b.attack(t, []uuid.UUID{dragon}, attackers...); c != nil {
			t.Fatalf("miner=%v: Satya's copy beside the Treasure asked: %q", miner, c.TriggerOrderWhy)
		}
		b.settle(t)
		if got := b.treasures(); got != 1 {
			t.Errorf("miner=%v: %d Treasures, want 1 (the copy was never declared as an attacker, CR 508.4)", miner, got)
		}
		if got := effectstest.EnergyOf(b.me); got != energy {
			t.Errorf("miner=%v: energy %d, want %d", miner, got, energy)
		}
		copies := effectstest.S46Tokens(b.g, b.me.ID, "Goldspan Dragon")
		if len(copies) != 1 || !copies[0].Tapped || copies[0].AttackingTarget != b.opp.ID {
			t.Errorf("miner=%v: copies %+v, want one, tapped and attacking", miner, copies)
		}
	}
}

// Satya with no target only gives energy.
func TestSatyaWithNoTargetBesideTreasureDoesNotAsk(t *testing.T) {
	b := e8489New(t, 0)
	dragon := b.goldspan()
	satya := b.satya()
	effectstest.DeclareAttack(t, b.g, b.opp.ID, satya, dragon)
	effectstest.B26DeclinePickTarget(t, b.g, b.me.ID)
	if c := effectstest.TriggerOrderPrompt(b.g); c != nil {
		t.Fatalf("Satya's {E}{E} beside the Treasure asked: %q", c.TriggerOrderWhy)
	}
}

// Whether the payment can be made depends on what came before it.
func TestEnergyPaymentBesideAChangeOfEnergyStillAsks(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(b *e8489Board) (targets, attackers []uuid.UUID)
		want  string
	}{
		{"Satya's {E}{E} beside the Roc", func(b *e8489Board) ([]uuid.UUID, []uuid.UUID) {
			dragon := b.goldspan()
			return []uuid.UUID{b.bear, dragon}, []uuid.UUID{b.roc(), b.satya()}
			// The copy entering is another {E} from the Roc, found first.
		}, "Aetherstorm Roc watches permanents entering the battlefield"},
		{"Aethergeode Miner's {E}{E} beside the Roc", func(b *e8489Board) ([]uuid.UUID, []uuid.UUID) {
			return []uuid.UUID{b.bear}, []uuid.UUID{b.roc(), b.miner()}
		}, "asks you to pay {E}, and another changes how much {E} you have"},
		{"two Thriving Rhinos", func(b *e8489Board) ([]uuid.UUID, []uuid.UUID) {
			return nil, []uuid.UUID{b.push("Thriving Rhino", "Creature — Rhino", e8489Rhino, 2, 3), b.push("Thriving Rhino", "Creature — Rhino", e8489Rhino, 2, 3)}
		}, "both ask you to pay {E}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := e8489New(t, 2)
			targets, attackers := tc.setup(b)
			c := b.attack(t, targets, attackers...)
			if c == nil {
				t.Fatal("the batch did not ask")
			}
			if !strings.Contains(c.TriggerOrderWhy, tc.want) {
				t.Errorf("asked because %q, want %q", c.TriggerOrderWhy, tc.want)
			}
		})
	}
}

// The payment is a "you may" asked as it resolves, so a card drawn before
// it could change the answer (#7821).
func TestEnergyPaymentBesideADrawStillAsks(t *testing.T) {
	b := e8489New(t, 2)
	b.push("Teferi", "Legendary Planeswalker — Teferi", "", 0, 0)
	b.g.WithWriteLock(func() {
		c := &b.g.Battlefield.Cards[len(b.g.Battlefield.Cards)-1]
		c.Counters = map[string]int{game.CounterLoyalty: 4}
	})
	historian := b.push("Historian of Zhalfir", "Creature — Human Wizard", "87e9065d-814a-47fa-9e92-19fb6fd6d78c", 3, 3)
	rhino := b.push("Thriving Rhino", "Creature — Rhino", e8489Rhino, 2, 3)
	c := b.attack(t, nil, historian, rhino)
	if c == nil {
		t.Fatal("an energy payment beside a draw did not ask")
	}
	if !strings.Contains(c.TriggerOrderWhy, "\"you may\" is decided as it resolves") {
		t.Errorf("asked because %q", c.TriggerOrderWhy)
	}
}

// Copies the check can't see past: a static that does more than grant an
// activated ability, a creature the legend rule would take one of (CR
// 704.5j), and one that dies as it enters (CR 704.5f).
func TestSatyasCopyOfAnUnreadableCreatureStillAsks(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		p, tough               int
	}{
		{"Blade Splicer", "Creature — Phyrexian Human Artificer", e8489BladeSplicer, 1, 1},
		{"Plain Legend", "Legendary Creature — Bear", "", 2, 2},
		{"Plain Zero", "Creature — Construct", "", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := e8489New(t, 0)
			dragon, satya := b.goldspan(), b.satya()
			original := b.push(tc.name, tc.typeLine, tc.oracle, tc.p, tc.tough)
			if tc.tough == 0 {
				b.g.WithWriteLock(func() { _ = b.g.AddCounterForEffect(original, game.CounterPlusOne, 1) })
			}
			if c := b.attack(t, []uuid.UUID{original}, satya, dragon); c == nil {
				t.Fatalf("Satya's copy of %s beside the Treasure must still ask", tc.name)
			}
		})
	}
}

// Offspring reads its copy the same way, so a legendary original's is
// refused there too.
func TestTokenCopyOfALegendarySourceIsUndescribed(t *testing.T) {
	for _, tc := range []struct {
		typeLine string
		want     bool
	}{{"Creature — Bear", true}, {"Legendary Creature — Bear", false}} {
		b := e8489New(t, 0)
		id := b.push("Original", tc.typeLine, "", 2, 2)
		b.g.WithWriteLock(func() {
			source, _ := b.g.LookupCardForEffect(id)
			item := game.NewTriggeredItem(&source, "probe")
			item.ID = uuid.New()
			if _, ok := b.g.FootprintDeclarationForTest(item, game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSource, N: 1}); ok != tc.want {
				t.Errorf("a token copy of a %s: described %v, want %v", tc.typeLine, ok, tc.want)
			}
		})
	}
}
