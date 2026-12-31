package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_rule_statics_8440_test.go — #8440: "players can't gain
// life" and a player's hexproof no longer make the whole board opaque. A rule
// that holds from the first item to the last does the same to each of them in
// any order. The batch still asks when something in it could start or stop
// the rule.

// t8440Perm is a permanent of seat's on the board.
type t8440Perm struct {
	seat                  int
	name, line            string
	power, toughness, hit int
}

var (
	t8440Ferocidon = t8440Perm{1, "Rampaging Ferocidon", "Creature — Dinosaur", 3, 3, 0}
	t8440Warden    = t8440Perm{0, "Soul Warden", "Creature — Human Cleric", 1, 1, 0}
	t8440Tremors   = t8440Perm{0, "Impact Tremors", "Enchantment", 0, 0, 0}
)

func t8440Push(t *testing.T, g *game.Game, p t8440Perm) uuid.UUID {
	t.Helper()
	oracle := effectstest.OracleByName(p.name)
	if oracle == "" {
		t.Fatalf("no catalog row for %s", p.name)
	}
	id := effectstest.PushCatalogPermanent(g, g.Seats[p.seat].ID, p.name, p.line, oracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				c.Power, c.Toughness, c.DamageMarked = p.power, p.toughness, p.hit
			}
		}
	})
	return id
}

// t8440Board is the issue's: my Soul Warden and Impact Tremors, and what else
// is in play. It returns the ids of the rest in order.
func t8440Board(t *testing.T, mode game.TriggerOrderMode, rest ...t8440Perm) (*game.Game, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	t8440Push(t, g, t8440Warden)
	t8440Push(t, g, t8440Tremors)
	var ids []uuid.UUID
	for _, p := range rest {
		ids = append(ids, t8440Push(t, g, p))
	}
	return g, ids
}

// t8440Alarm is Raise the Alarm: two 1/1 white Soldiers enter for me.
func t8440Alarm(t *testing.T, g *game.Game) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(g.Seats[0].ID, effects.TokenCard("1/1 white Soldier"), 2); err != nil {
			t.Fatal(err)
		}
	})
}

// The issue's batch, and one for each shape of source: the opponents'
// version, one that isn't a creature, one with another trigger. No prompt,
// and the state both orders give.
func TestACantGainLifeThatHoldsThroughoutDoesNotAsk8440(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		rest []t8440Perm
		mine int // my life afterwards
	}{
		{[]t8440Perm{t8440Ferocidon}, 38},
		{[]t8440Perm{{1, "Archfiend of Despair", "Creature — Demon", 6, 6, 0}}, 40},
		{[]t8440Perm{{1, "Erebos, God of the Dead", "Legendary Enchantment Creature — God", 5, 7, 0}}, 40},
		{[]t8440Perm{{1, "Havoc Festival", "Enchantment", 0, 0, 0}}, 40},
		{[]t8440Perm{{0, "Knight of Dusk's Shadow", "Creature — Human Knight", 2, 2, 0}}, 42},
		{[]t8440Perm{t8440Ferocidon, {1, "Glorious Anthem", "Enchantment", 0, 0, 0}}, 38},
		{[]t8440Perm{{1, "Leyline of Sanctity", "Enchantment", 0, 0, 0}}, 42},
	} {
		t.Run(c.rest[len(c.rest)-1].name, func(t *testing.T) {
			g, _ := t8440Board(t, game.TriggerOrderWhenItMatters, c.rest...)
			t8440Alarm(t, g)
			if ch := t8742Settle(t, g, false); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			if got := g.Seats[0].Life; got != c.mine {
				t.Errorf("my life %d, want %d", got, c.mine)
			}
			for i := 1; i < len(g.Seats); i++ {
				if g.Seats[i].Life != 38 {
					t.Errorf("seat %d life %d, want 38", i, g.Seats[i].Life)
				}
			}
			want := t8742State(g, false)
			for _, reverse := range []bool{false, true} {
				g, _ := t8440Board(t, game.TriggerOrderAlways, c.rest...)
				t8440Alarm(t, g)
				if t8742Settle(t, g, reverse) == nil {
					t.Fatal("no order prompt when asked for every order")
				}
				if got := t8742State(g, false); got != want {
					t.Errorf("reverse %v ends in\n%s\nwant\n%s", reverse, got, want)
				}
			}
		})
	}
}

// The rule's source could go, or be reached by something that ends it, with
// no item naming it; or the board has a rule that isn't one of the two.
func TestARuleThatCouldChangeMidBatchStillAsks8440(t *testing.T) {
	parallelUnlessRace(t)
	low := func(seat, life int) func(*game.Game, []uuid.UUID) {
		return func(g *game.Game, _ []uuid.UUID) { g.Seats[seat].Life = life }
	}
	for _, c := range []struct {
		name  string
		rest  []t8440Perm
		setup func(*game.Game, []uuid.UUID)
	}{
		{"its controller could lose the game", []t8440Perm{t8440Ferocidon}, low(1, 2)},
		{"its owner could", []t8440Perm{t8440Ferocidon}, func(g *game.Game, ids []uuid.UUID) {
			g.Seats[2].Life = 2
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == ids[0] {
					c.Owner = g.Seats[2].ID
				}
			}
		}},
		{"the player it enchants could", []t8440Perm{{0, "Grievous Wound", "Enchantment — Aura", 0, 0, 0}}, func(g *game.Game, ids []uuid.UUID) {
			g.Seats[2].Life = 2
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == ids[0] {
					c.AttachedTo = game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[2].ID}
				}
			}
		}},
		{"a player leaving could take Coat of Arms along", []t8440Perm{t8440Ferocidon, {2, "Coat of Arms", "Artifact", 0, 0, 0}}, low(2, 2)},
		{"damage can't be prevented either", []t8440Perm{{1, "Leyline of Punishment", "Enchantment", 0, 0, 0}}, nil},
		{"nor can players draw", []t8440Perm{{1, "Mornsong Aria", "Legendary Enchantment", 0, 0, 0}}, nil},
		{"shroud", []t8440Perm{{1, "Ivory Mask", "Enchantment", 0, 0, 0}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, ids := t8440Board(t, game.TriggerOrderWhenItMatters, c.rest...)
			if c.setup != nil {
				g.WithWriteLock(func() { c.setup(g, ids) })
			}
			t8440Alarm(t, g)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
				t.Error("no order prompt")
			}
		})
	}
}

// A creature whose "When this enters" is aimed at the source, beside Soul
// Warden's gain: destroy, bounce, exile, steal.
func TestAnItemThatTakesTheSourceStillAsks8440(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []t8440Perm{
		{0, "Ravenous Chupacabra", "Creature — Beast Horror", 2, 2, 0},
		{0, "Man-o'-War", "Creature — Jellyfish", 2, 2, 0},
		{0, "Banisher Priest", "Creature — Human Cleric", 2, 2, 0},
		{0, "Sower of Temptation", "Creature — Faerie Wizard", 2, 2, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, ids := t8440Board(t, game.TriggerOrderWhenItMatters, t8440Ferocidon)
			enterTogether(g, g.Seats[0].ID, t8440Push(t, g, c))
			for i := 0; i < 4 && effectstest.TriggerOrderPrompt(g) == nil; i++ {
				effectstest.SettleUntilOrderPrompt(t, g)
				effectstest.AnswerPickTargetIfOpen(t, g, ids[0])
			}
			if effectstest.TriggerOrderPrompt(g) == nil {
				t.Error("no order prompt")
			}
		})
	}
}

// A drain aimed at a player, beside another player's hexproof: Blood Artist
// and Zulaport Cutthroat on one death, with the hexproof off a permanent and
// off a scheme. The hexproof player losing the game with it still asks.
func TestAHexproofPlayerDoesNotMakeADrainAsk8440(t *testing.T) {
	parallelUnlessRace(t)
	start := func(t *testing.T, mode game.TriggerOrderMode, scheme bool, life int) *game.Game {
		t.Helper()
		g := effectstest.NewCatalogGame(t)
		for _, p := range g.Seats {
			p.TriggerOrder = mode
		}
		t8440Push(t, g, t8440Perm{0, "Blood Artist", "Creature — Vampire", 0, 1, 0})
		t8440Push(t, g, t8440Perm{0, "Zulaport Cutthroat", "Creature — Human Rogue Ally", 1, 1, 0})
		bear := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Bear", "Creature — Bear", "", false)
		if hex := g.Seats[2]; scheme {
			name := "I Am Untouchable"
			g.WithWriteLock(func() {
				hex.Emblems.PushTop(game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Ongoing Scheme",
					OracleID: effectstest.OracleByName(name), Owner: hex.ID, Controller: hex.ID})
			})
		} else {
			t8440Push(t, g, t8440Perm{2, "Leyline of Sanctity", "Enchantment", 0, 0, 0})
		}
		g.WithWriteLock(func() { g.Seats[2].Life = life })
		wipe(g, bear)
		return g
	}
	settle := func(t *testing.T, g *game.Game, reverse bool) (asked *game.PendingChoice) {
		t.Helper()
		for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch != nil {
				asked = ch
				order := append([]uuid.UUID(nil), ch.TriggerOrderIDs...)
				if reverse {
					order[0], order[1] = order[1], order[0]
				}
				if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
					t.Fatal(err)
				}
			}
			for _, c := range g.PendingChoices {
				for _, id := range c.PickTargetPlayers {
					if id == g.Seats[2].ID {
						t.Error("the hexproof player was offered as a target")
					}
				}
			}
			effectstest.AnswerPickTargetPlayerIfOpen(t, g, g.Seats[1].ID)
		}
		return asked
	}
	for name, scheme := range map[string]bool{"Leyline of Sanctity": false, "I Am Untouchable": true} {
		t.Run(name, func(t *testing.T) {
			g := start(t, game.TriggerOrderWhenItMatters, scheme, 40)
			if ch := settle(t, g, false); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			if a, b, c := g.Seats[0].Life, g.Seats[1].Life, g.Seats[2].Life; a != 42 || b != 38 || c != 39 {
				t.Errorf("life %d, %d, %d, want 42, 38, 39", a, b, c)
			}
			want := t8742State(g, false)
			for _, reverse := range []bool{false, true} {
				g := start(t, game.TriggerOrderAlways, scheme, 40)
				if settle(t, g, reverse) == nil {
					t.Fatal("no order prompt when asked for every order")
				}
				if got := t8742State(g, false); got != want {
					t.Errorf("reverse %v ends in\n%s\nwant\n%s", reverse, got, want)
				}
			}
			g = start(t, game.TriggerOrderWhenItMatters, scheme, 1)
			if settle(t, g, false) == nil {
				t.Error("the hexproof player could lose the game: no order prompt")
			}
		})
	}
}

// Skullcrack's "this turn" is a stored record, not a permanent's: it is still
// read as a rule the check doesn't look into, and asks.
func TestAStoredCantGainLifeStillAsks8440(t *testing.T) {
	g, _ := t8440Board(t, game.TriggerOrderWhenItMatters)
	g.WithWriteLock(func() {
		if !g.PlayersCantGainLifeForEffect(uuid.Nil, g.Seats[1].ID, game.CantGainLifeEveryone, g.UntilEndOfTurnDuration(), "Skullcrack") {
			t.Fatal("no record")
		}
	})
	t8440Alarm(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("no order prompt")
	}
}

// The check trusts StaticAbility.Anthem: a source that would live without
// every declared anthem is safe from them. Each must be a layer-7c addition
// that takes no toughness away.
func TestEveryDeclaredAnthemOnlyAdds8440(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if st.Anthem == nil {
				continue
			}
			declared++
			if st.Anthem.Toughness < 0 || st.Layer != game.Layer7PT || st.SubLayer != game.SubLayer7C_Modify || st.RemovesAbilities {
				t.Errorf("%s static %d declares Anthem %+v on layer %v/%v", spec.Name, i, *st.Anthem, st.Layer, st.SubLayer)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			src := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, spec.Name, "Enchantment", spec.OracleID, false)
			g.WithWriteLock(func() {
				c := game.Characteristic{Power: 5, Toughness: 5, PTDefined: true, Types: []string{"Creature"}}
				target := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 5, Toughness: 5, Owner: g.Seats[0].ID, Controller: g.Seats[0].ID}
				var source *game.Card
				for j := range g.Battlefield.Cards {
					if g.Battlefield.Cards[j].InstanceID == src {
						source = &g.Battlefield.Cards[j]
					}
				}
				st.Apply(&c, &target, g, source)
				if c.Toughness != 5 && c.Toughness != 5+st.Anthem.Toughness {
					t.Errorf("%s static %d declares +%d toughness and gives %d", spec.Name, i, st.Anthem.Toughness, c.Toughness-5)
				}
			})
		}
	}
	if declared < 50 {
		t.Errorf("%d declared anthems found, want at least 50: the test has lost sight of the catalog", declared)
	}
}

// The sentence names the source of the rule.
func TestThePromptNamesTheRulesSource8440(t *testing.T) {
	g, _ := t8440Board(t, game.TriggerOrderWhenItMatters, t8440Ferocidon)
	g.WithWriteLock(func() { g.Seats[1].Life = 2 })
	t8440Alarm(t, g)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil || !strings.Contains(ch.TriggerOrderWhy, "Rampaging Ferocidon") {
		t.Errorf("prompt %+v, want one that names Rampaging Ferocidon", ch)
	}
}
