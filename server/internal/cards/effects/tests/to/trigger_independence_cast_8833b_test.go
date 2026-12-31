package teststo

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_cast_8833b_test.go — #8833: cast triggers that act
// on a chosen target (damage, pumps, keywords, counters, taps, untaps)
// declare what they do, and the pairs whose order matters still ask.

var types8833B = map[string]string{
	"Adaptive Training Post":    "Artifact",
	"Dancing from Dark to Dawn": "Enchantment",
	"Furious Assault":           "Enchantment",
	"Leyline of Lightning":      "Enchantment",
	"Necklace of Girion":        "Legendary Artifact",
	"Onslaught":                 "Enchantment",
	"Primeval Bounty":           "Enchantment",
	"Quiet Contemplation":       "Enchantment",
	"Ral, Storm Conduit":        "Legendary Planeswalker — Ral",
	"Rhonas's Monument":         "Legendary Artifact",
}

func TestTargetedCastTriggersDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	noAsk8833(t, "Sorcery", types8833B,
		"Adaptive Training Post", "Aquatic Alchemist", "Chakram Retriever",
		"Gadwick, the Wizened", "Iceman and Firestar", "Quake, Agent of S.H.I.E.L.D.",
		"Gale, Primeval Conduit", "Karok Wrangler",
		"Livaan, Cultist of Tiamat", "Mistfire Adept", "Niblis of Frost", "Primeval Bounty",
		"Ral, Storm Conduit", "Renegade Bull", "Rockslide Sorcerer",
		"Silverquill Apprentice", "Smelt-Ward Minotaur", "The Immortal Weapons",
		"Thor, God of Thunder", "Tibor and Lumia", "Urabrask",
		"Weaver of Lightning")
	noAsk8833(t, "Creature — Bear", types8833B,
		"Aragorn, the Uniter", "Chakram Retriever", "Dancing from Dark to Dawn", "Furious Assault",
		"Necklace of Girion", "Onslaught", "Rhonas's Monument", "Spider-Man India")
}

// These ask beside the token or the draw noAsk8833 puts next to them (they
// watch permanents enter or leave, or pay with what the other changes), and
// not beside a trigger that does neither.
func TestTargetedCastTriggersDoNotAskBesideAQuietOne(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct{ name, beside, spell string }{
		{"Hraesvelgr of the First Brood", "Aquatic Alchemist", "Sorcery"},
		{"Pink Horror", "Aquatic Alchemist", "Sorcery"},
		{"Quiet Contemplation", "Aquatic Alchemist", "Sorcery"},
		{"Leyline of Lightning", "Aquatic Alchemist", "Sorcery"},
		{"Shu Yun, the Silent Tempest", "Aquatic Alchemist", "Sorcery"},
		{"Nurturer Initiate", "Furious Assault", "Creature — Bear"},
		{"Equilibrium", "Furious Assault", "Creature — Bear"},
		{"Tidespout Tyrant", "Aquatic Alchemist", "Sorcery"},
		{"Hammerhead Tyrant", "Aquatic Alchemist", "Sorcery"},
		{"Lapis Lazuli Talisman", "Aquatic Alchemist", "Sorcery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := board8833(t, types8833B, tc.name, tc.beside)
			// Out of reach of Pink Horror's 2 damage.
			if err := g.AddCounterForEffect(find8833B(t, g, "Bear One").InstanceID, game.CounterPlusOne, 1); err != nil {
				t.Fatal(err)
			}
			if asked := cast8833(t, g, me, tc.spell); asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
		})
	}
}

// castRed8833B casts a red Divination and returns the first order prompt.
func castRed8833B(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	c := game.Card{InstanceID: uuid.New(), Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{R}",
		OracleID: effectstest.DivinationOracle, Owner: me.ID, Controller: me.ID, Colors: []string{"R"}}
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	return settle8833(t, g)
}

func TestAragornsRedDamageDoesNotAsk(t *testing.T) {
	g, me := board8833(t, nil, "Aragorn, the Uniter", "Young Pyromancer")
	before := g.Seats[1].Life
	if asked := castRed8833B(t, g, me); asked != nil {
		t.Errorf("asked: %q", asked.TriggerOrderWhy)
	}
	if got := before - g.Seats[1].Life; got != 3 {
		t.Errorf("the target opponent lost %d life, want 3", got)
	}
}

// Each pair acts on one permanent, and the order changes what is left.
func TestTargetedCastTriggersStillAskWhereTheOrderMatters(t *testing.T) {
	parallelUnlessRace(t)
	// The damage kills a 2/2 that hasn't got its counters yet.
	asks8833(t, "Sorcery", types8833B, "Thor, God of Thunder", "Gale, Primeval Conduit")
	asks8833(t, "Sorcery", types8833B, "Pink Horror", "Karok Wrangler")
	asks8833(t, "Sorcery", types8833B, "Thor, God of Thunder", "Primeval Bounty")
	// Untapped by one, tapped or untapped by the other.
	asks8833(t, "Creature — Merfolk Wizard", map[string]string{"Merrow Reejerey": "Creature — Merfolk Soldier"},
		"Chakram Retriever", "Merrow Reejerey")
	// A counter put on first is one more to proliferate.
	for _, n := range []string{"Karok Wrangler", "Adaptive Training Post"} {
		t.Run(n+" beside Flux Channeler", func(t *testing.T) {
			g, me := board8833(t, types8833B, n, "Flux Channeler")
			if firstOrder8833B(t, g, me) == nil {
				t.Error("no order prompt, and the order changes the board")
			}
		})
	}
}

// Shu Yun aimed at itself: its prowess and its double strike both change it.
func TestShuYunTargetingItselfStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	pushUpkeepCard(t, g, me, "Shu Yun, the Silent Tempest", "Legendary Creature — Human Monk")
	p := firstOrder8833B(t, g, me)
	if p == nil {
		t.Fatal("no order prompt")
	}
	t.Log(p.TriggerOrderWhy)
}

// firstOrder8833B casts Divination and plays until the first order
// prompt, or until nothing is being chosen.
func firstOrder8833B(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	c := game.Card{InstanceID: uuid.New(), Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}",
		OracleID: effectstest.DivinationOracle, Owner: me.ID, Controller: me.ID, Colors: []string{"U"}}
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20 && len(g.PendingChoices) > 0; i++ {
		p := g.PendingChoices[0]
		if p.Kind == game.PendingChoiceTriggerOrder {
			return p
		}
		if p.Kind != game.PendingChoicePickTarget || len(p.PickTargetCards) == 0 {
			t.Fatalf("a %q prompt before the order", p.Kind)
		}
		if err := g.ResolvePickTargets(p.ID, p.Chooser, effectstest.CardRefs(p.PickTargetCards[0])); err != nil {
			t.Fatal(err)
		}
	}
	return nil
}

// find8833B is the named permanent as the layers have it.
func find8833B(t *testing.T, g *game.Game, name string) game.Card {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			got, _ := g.LookupCardForEffect(c.InstanceID)
			return got
		}
	}
	t.Fatalf("%s is not on the battlefield", name)
	return game.Card{}
}

func TestTargetedCastTriggersDoWhatTheySay(t *testing.T) {
	parallelUnlessRace(t)
	// Divination has mana value 3 and the creature spell 2. The first of
	// my own creatures, Bear One, is the target when it can be.
	type board struct {
		*testing.T
		g   *game.Game
		me  *game.Player
		opp *game.Player
	}
	for _, tc := range []struct {
		name, spell string
		before      func(b board)
		check       func(b board)
	}{
		{"Weaver of Lightning", "Sorcery", nil, func(b board) {
			if n := find8833B(b.T, b.g, "Foe One").DamageMarked; n != 1 {
				b.Errorf("%d damage on Foe One, want 1", n)
			}
		}},
		{"Rockslide Sorcerer", "Sorcery", nil, func(b board) {
			if n := find8833B(b.T, b.g, "Bear One").DamageMarked; n != 1 {
				b.Errorf("%d damage on Bear One, want 1", n)
			}
		}},
		{"Urabrask", "Sorcery", nil, func(b board) {
			if b.opp.Life != 39 || b.me.ManaPool.Total() != 1 {
				b.Errorf("opponent at %d life and %d mana in my pool, want 39 and 1", b.opp.Life, b.me.ManaPool.Total())
			}
		}},
		{"Thor, God of Thunder", "Sorcery", nil, func(b board) {
			for _, c := range b.g.Battlefield.Cards {
				if c.Name == "Bear One" {
					b.Error("Bear One survived 3 damage")
				}
			}
		}},
		{"Livaan, Cultist of Tiamat", "Sorcery", nil, func(b board) {
			if c := find8833B(b.T, b.g, "Bear One"); c.CurrentPower() != 5 || c.CurrentToughness() != 2 {
				b.Errorf("Bear One is %d/%d, want 5/2", c.CurrentPower(), c.CurrentToughness())
			}
		}},
		{"Rhonas's Monument", "Creature — Bear", nil, func(b board) {
			if c := find8833B(b.T, b.g, "Bear One"); c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !game.HasKeyword(&c, "trample") {
				b.Errorf("Bear One is %d/%d, trample %v, want a 4/4 with trample", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "trample"))
			}
		}},
		{"Dancing from Dark to Dawn", "Creature — Bear", nil, func(b board) {
			if n := find8833B(b.T, b.g, "Bear One").Counters[game.CounterPlusOne]; n != 2 {
				b.Errorf("%d counters on Bear One, want 2", n)
			}
		}},
		{"Primeval Bounty", "Sorcery", nil, func(b board) {
			if n := find8833B(b.T, b.g, "Bear One").Counters[game.CounterPlusOne]; n != 3 {
				b.Errorf("%d counters on Bear One, want 3", n)
			}
		}},
		{"Spider-Man India", "Creature — Bear", nil, func(b board) {
			if c := find8833B(b.T, b.g, "Bear One"); c.Counters[game.CounterPlusOne] != 1 || !game.HasKeyword(&c, "flying") {
				b.Errorf("Bear One has %d counters, flying %v, want 1 and true", c.Counters[game.CounterPlusOne], game.HasKeyword(&c, "flying"))
			}
		}},
		{"Niblis of Frost", "Sorcery", nil, func(b board) {
			if !find8833B(b.T, b.g, "Foe One").Tapped || find8833B(b.T, b.g, "Bear One").Tapped {
				b.Error("want Foe One tapped and Bear One not")
			}
		}},
		{"Chakram Retriever", "Sorcery", func(b board) {
			for _, n := range []string{"Bear One", "Bear Two"} {
				if err := b.g.TapTargetForEffect(find8833B(b.T, b.g, n).InstanceID); err != nil {
					b.Fatal(err)
				}
			}
		}, func(b board) {
			if find8833B(b.T, b.g, "Bear One").Tapped || !find8833B(b.T, b.g, "Bear Two").Tapped {
				b.Error("want Bear One untapped and Bear Two still tapped")
			}
		}},
		{"Adaptive Training Post", "Sorcery", func(b board) {
			if err := b.g.AddCounterForEffect(find8833B(b.T, b.g, "Adaptive Training Post").InstanceID, "charge", 2); err != nil {
				b.Fatal(err)
			}
		}, func(b board) {
			cast8833(b.T, b.g, b.me, "Sorcery")
			if n := find8833B(b.T, b.g, "Adaptive Training Post").Counters["charge"]; n != 3 {
				b.Errorf("%d charge counters after two casts from 2, want 3", n)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := board8833(t, types8833B, tc.name)
			b := board{t, g, me, g.Seats[1]}
			if tc.before != nil {
				tc.before(b)
			}
			cast8833(t, g, me, tc.spell)
			tc.check(b)
		})
	}
}

// "Whenever you tap an untapped creature an opponent controls" still sees
// the tap a declared step makes.
func TestADeclaredTapIsMadeByItsController(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Gadwick, the Wizened", "Niblis of Frost"} { // Niblis: TapAndFreeze
		g, me := board8833(t, nil, name, "Icewrought Sentry")
		before := find8833B(t, g, "Icewrought Sentry").CurrentPower()
		cast8833(t, g, me, "Sorcery")
		if !find8833B(t, g, "Foe One").Tapped {
			t.Fatalf("%s tapped nothing", name)
		}
		if got := find8833B(t, g, "Icewrought Sentry").CurrentPower() - before; got != 2 {
			t.Errorf("Icewrought Sentry got +%d power from %s's tap, want +2", got, name)
		}
	}
}

// The "you may pay" rows do their step once the mana is paid.
func TestPaidTargetedCastTriggers(t *testing.T) {
	for _, tc := range []struct {
		name, spell string
		mana        []string
		ok          func(t *testing.T, g *game.Game) bool
	}{
		{"Nurturer Initiate", "Creature — Bear", []string{"C"}, func(t *testing.T, g *game.Game) bool {
			c := find8833B(t, g, "Bear One")
			return c.CurrentPower() == 3 && c.CurrentToughness() == 3
		}},
		{"Shu Yun, the Silent Tempest", "Sorcery", []string{"R", "W"}, func(t *testing.T, g *game.Game) bool {
			c := find8833B(t, g, "Bear One")
			return game.HasKeyword(&c, "double strike")
		}},
		{"Quiet Contemplation", "Sorcery", []string{"C"}, func(t *testing.T, g *game.Game) bool {
			return find8833B(t, g, "Foe One").Tapped
		}},
		{"Leyline of Lightning", "Sorcery", []string{"C"}, func(_ *testing.T, g *game.Game) bool {
			return slices.ContainsFunc(g.Seats, func(p *game.Player) bool { return p.Life == 39 })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := board8833(t, types8833B, tc.name)
			c := game.Card{InstanceID: uuid.New(), Name: "Divination", TypeLine: tc.spell, ManaCost: "{0}",
				OracleID: effectstest.DivinationOracle, Owner: me.ID, Controller: me.ID, Colors: []string{"U"}}
			if tc.spell != "Sorcery" {
				c.Name, c.OracleID, c.Power, c.Toughness, c.Colors = "Grizzly Bears", "", 2, 2, []string{"G"}
			}
			me.Hand.PushTop(c)
			if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
				t.Fatal(err)
			}
			effectstest.ApaMana(me, tc.mana...)
			paid := false
			for i := 0; i < 40 && !paid; i++ {
				if len(g.PendingChoices) == 0 {
					if err := g.PassPriority(); err != nil {
						t.Fatal(err)
					}
					continue
				}
				p := g.PendingChoices[0]
				var err error
				switch p.Kind {
				case game.PendingChoicePayUnless:
					paid, err = true, g.ResolvePayUnless(p.ID, p.Chooser, true)
				case game.PendingChoiceTriggerOrder:
					err = g.ResolveTriggerOrder(p.ID, p.Chooser, p.TriggerOrderIDs)
				case game.PendingChoicePickTarget:
					refs := []game.TargetRef{}
					if len(p.PickTargetCards) > 0 {
						refs = effectstest.CardRefs(p.PickTargetCards[0])
					} else {
						refs = append(refs, game.TargetRef{Kind: game.TargetPlayer, ID: p.PickTargetPlayers[0]})
					}
					err = g.ResolvePickTargets(p.ID, p.Chooser, refs)
				default:
					t.Fatalf("a %q prompt", p.Kind)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if !paid || !tc.ok(t, g) {
				t.Errorf("offered %v, and the paid step did not do what it says", paid)
			}
		})
	}
}
