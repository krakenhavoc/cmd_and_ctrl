package teststo

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_keyword_grant_8089_test.go — #8089, ADR 0018's
// ninety-ninth amendment: "creatures you control gain <keyword> until end
// of turn" beside another trigger is asked about only if the other could
// read the keyword or change who gains it. Ten Wizards Mountain's own pair
// is in tests/p; here the grant stands beside one probe trigger at a time,
// on one board at a time.

// k8089 registers a probe permanent with the one triggered row (when it is
// given) and statics, and returns its oracle ID.
func k8089(name string, row *game.TriggeredAbility, statics ...game.StaticAbility) string {
	id := "test-8089-" + strings.ReplaceAll(strings.ToLower(name), " ", "-")
	spec := effects.Spec{OracleID: id, Name: name, Static: statics}
	if row != nil {
		spec.Triggered = []game.TriggeredAbility{*row}
	}
	effects.Register(spec)
	return id
}

// k8089Cast is "whenever a player casts a noncreature spell, <steps>", so
// a second player's probes trigger on the same cast.
func k8089Cast(label string, steps ...effects.Applier) *game.TriggeredAbility {
	t := effects.On(game.EventCast, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }, label, effects.Do(steps...))
	return &t
}

func k8089Target(label string, spec *game.TargetSpec, steps ...effects.Applier) *game.TriggeredAbility {
	t := effects.Targeting(*k8089Cast(label, steps...), spec)
	return &t
}

func k8089Grant(name string, keywords ...string) string {
	return k8089(name, k8089Cast(name+" — creatures you control gain it", effects.CreaturesYouControlGainUntilEOT{Keywords: keywords, Label: name}))
}

func k8089Any(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.Controller == source.Controller
}

var (
	k8089Flying      = k8089Grant("Flying Grant Probe", "flying")
	k8089CombatWords = k8089Grant("Combat Words Grant Probe", "reach", "menace", "vigilance", "trample", "first strike", "double strike", "haste")
	// Registered once with the rest, so the test that seats it can run
	// with -count above 1 (#9917's churn rule).
	k8089Hexproof = k8089Grant("Hexproof Grant Probe", "hexproof")

	k8089Counter       = k8089("Counter Probe", k8089Target("Counter Probe — a +1/+1 counter on target creature", effects.TargetCreature("target creature"), effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 1}))
	k8089OnWalkers     = k8089("Grounded Counter Probe", k8089Target("Grounded Counter Probe — a +1/+1 counter on target creature without flying", effects.TargetCreature("target creature without flying", effects.WithoutKeyword("flying")), effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 1}))
	k8089MinusCounter  = k8089("Minus Counter Probe", k8089Target("Minus Counter Probe — a -1/-1 counter on target creature", effects.TargetCreature("target creature"), effects.CounterOnChosenTarget{Kind: game.CounterMinusOne, N: 1}))
	k8089FlyingCounter = k8089("Flying Counter Probe", k8089Target("Flying Counter Probe — a flying counter on target creature", effects.TargetCreature("target creature"), effects.CounterOnChosenTarget{Kind: "flying", N: 1}))
	k8089Exile         = k8089("Exile Probe", k8089Target("Exile Probe — exile target creature", effects.TargetCreature("target creature"), effects.ExileChosenTarget{}))
	k8089EachCounter   = k8089("Each Counter Probe", k8089Cast("Each Counter Probe — a +1/+1 counter on each creature you control", effects.CounterOnEachCreatureYouControl{N: 1}))
	k8089Life          = k8089("Life Probe", k8089Cast("Life Probe — gain 2 life", effects.GainLife{Amount: 2}))
	k8089Draw          = k8089("Draw Probe", k8089Cast("Draw Probe — draw a card", effects.DrawCards{N: 1}))
	k8089Drain         = k8089("Drain Probe", k8089Cast("Drain Probe — each opponent loses 1 life", effects.EachOpponentLosesLife{N: 1}))
	k8089Bear          = k8089("Bear Probe", k8089Cast("Bear Probe — create a 2/2 Bear", effects.CreateToken{Template: game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}, N: 1}))
	k8089Trinket       = k8089("Trinket Probe", k8089Cast("Trinket Probe — create a colorless Trinket artifact", effects.CreateToken{Template: game.Card{Name: "Trinket", TypeLine: "Token Artifact — Trinket"}, N: 1}))
	k8089Damage        = k8089("Damage Probe", k8089Cast("Damage Probe — 1 damage to each opponent", effects.DamageEachOpponent{N: 1}))
	k8089Closure       = k8089("Closure Probe", func() *game.TriggeredAbility {
		t := effects.On(game.EventCast, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
			"Closure Probe — count the fliers", func(*game.Game, *game.StackItem) error { return nil })
		return &t
	}())

	k8089Lord      = k8089("Lord Probe", nil, effects.TribalAnthem(effects.TribeFilter{YoursOnly: true}, 1, 1), effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "lifelink"))
	k8089FlierLord = k8089("Flier Lord Probe", nil, game.StaticAbility{Label: "Creatures you control with flying get +1/+1.", Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify, AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
		return k8089Any(target, g, source) && game.HasKeyword(target, "flying")
	}, Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power++; c.Toughness++ }})
	k8089Grounding = k8089("Grounding Probe", nil, game.StaticAbility{Label: "Creatures you control lose flying.", Layer: game.Layer6Ability, AppliesTo: k8089Any, Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
		c.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), func(k string) bool { return k == "flying" })
	}})
	k8089Animator = k8089("Animator Probe", nil, game.StaticAbility{Label: "Artifacts you control are creatures.", Layer: game.Layer4Type, KeywordBlind: true, AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsArtifact() && target.Controller == source.Controller
	}, Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
		c.Types = append(slices.Clone(c.Types), "Creature")
	}})
	k8089Thief   = k8089("Thief Probe", nil, game.StaticAbility{Label: "You control enchanted creature.", Layer: game.Layer2Control, KeywordBlind: true, AppliesTo: func(*game.Card, *game.Game, *game.Card) bool { return false }, Apply: func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {}})
	k8089Doubler = func() string {
		// Watches nothing the batch does: only its being there counts.
		effects.Register(effects.Spec{OracleID: "test-8089-doubler", Name: "Doubler Probe", Replacements: []game.ReplacementEffect{{
			Label: "Doubler Probe", Watches: []game.EventKind{game.EventMill},
			AppliesTo: func(*game.ReplacementEvent, *game.Game, *game.Card) bool { return false },
			Replace:   func(*game.ReplacementEvent, *game.Game, *game.Card) error { return nil },
		}}})
		return "test-8089-doubler"
	}()
	k8089Undeclared = k8089("Undeclared Static Probe", nil, game.StaticAbility{Label: "Creatures you control get +0/+1.", Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify, AppliesTo: k8089Any, Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Toughness++ }})
)

// k8089Board puts probes for me onto a fresh board with a 2/2 Mine and an
// opponent's 2/2 Theirs, and returns the game.
type k8089Board struct {
	probes []string
	// foe are an opponent's probes.
	foe []string
	// creatures are me's creatures that carry a definition.
	creatures []string
	setup     func(t *testing.T, g *game.Game, me, opp *game.Player, mine uuid.UUID)
}

// k8089Play casts a noncreature spell and settles the table, each target
// Mine. mode "" is the default "ask only when the order matters"; "offered"
// and "reversed" always ask and answer that way. It reports whether a
// trigger-order prompt opened, and the final game.
func k8089Play(t *testing.T, b k8089Board, mode string) (asked bool, final string) {
	t.Helper()
	g, mine := k8089Table(t, b, mode)
	asked = k8089Settle(t, g, mine, mode == "reversed")
	return asked, k8089Final(g)
}

// k8089Table is k8089Play's table with the spell cast and nothing settled.
func k8089Table(t *testing.T, b k8089Board, mode string) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	put := func(p *game.Player, typeLine string, oracles []string) {
		for _, o := range oracles {
			spec, ok := effects.Lookup(o)
			if !ok {
				t.Fatalf("%s is not registered", o)
			}
			effectstest.PushCatalogPermanent(g, p.ID, spec.Name, typeLine, o, false)
		}
	}
	put(me, "Enchantment", b.probes)
	put(me, "Creature — Test", b.creatures)
	put(opp, "Enchantment", b.foe)
	if b.setup != nil {
		b.setup(t, g, me, opp, mine)
	}
	if mode != "" {
		for _, p := range []*game.Player{me, opp} {
			if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderAlways); err != nil {
				t.Fatal(err)
			}
		}
	}
	effectstest.CastNoncreature(t, g)
	return g, mine
}

// k8089Settle passes priority until the stack is empty, aims every target
// at the given card and answers each trigger-order prompt in the offered
// order or its reverse.
func k8089Settle(t *testing.T, g *game.Game, target uuid.UUID, reversed bool) (asked bool) {
	t.Helper()
	for i := 0; i < 96; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked = true
				order := slices.Clone(ch.TriggerOrderIDs)
				if reversed {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, order)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetCard, ID: target})
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false
}

// k8089Final is the game as its players see it, with no object identities:
// each permanent through the layers, each player's life and zones, and the
// turn's record of fliers that entered.
func k8089Final(g *game.Game) string {
	var out []string
	g.ReadSnapshot(func() {
		seat := map[uuid.UUID]int{}
		for i, p := range g.Seats {
			seat[p.ID] = i
			var yard []string
			for _, c := range p.Graveyard.Cards {
				yard = append(yard, c.Name)
			}
			sort.Strings(yard)
			out = append(out, fmt.Sprintf("seat %d: life %d hand %d library %d graveyard %v out %v", i, p.Life, len(p.Hand.Cards), len(p.Library.Cards), yard, p.Eliminated))
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			ch := c.Effective()
			kws := slices.Clone(ch.Abilities)
			sort.Strings(kws)
			out = append(out, fmt.Sprintf("%s (token %v) seat %d %v %v %d/%d %v counters %v tapped %v", c.Name, c.IsToken(), seat[c.Controller],
				ch.Types, ch.Subtypes, ch.Power, ch.Toughness, kws, c.Counters, c.Tapped))
		}
		for _, c := range g.Exile.Cards {
			out = append(out, "exiled "+c.Name)
		}
		out = append(out, fmt.Sprintf("fliers entered %d", len(g.TurnTally.EnteredFliers)))
	})
	sort.Strings(out)
	return strings.Join(out, "\n")
}

// k8089Same holds a skipped batch to giving the game either answer gives.
func k8089Same(t *testing.T, play func(mode string) (bool, string)) {
	t.Helper()
	asked, skipped := play("")
	if asked {
		t.Error("a trigger-order prompt opened")
	}
	for _, mode := range []string{"offered", "reversed"} {
		asked, final := play(mode)
		if !asked {
			t.Fatalf("%s: always ask did not ask, so the orders are not compared", mode)
		}
		if final != skipped {
			t.Errorf("the %s order gives another game:\n%s\n\nskipped:\n%s", mode, final, skipped)
		}
	}
}

func TestAKeywordGrantBesideStepsThatCommuteDoesNotAsk(t *testing.T) {
	for name, b := range map[string]k8089Board{
		"a +1/+1 counter on a creature that gains it": {probes: []string{k8089Flying, k8089Counter}},
		"every other keyword on the list":             {probes: []string{k8089CombatWords, k8089Counter}},
		"a counter on each of the same creatures":     {probes: []string{k8089Flying, k8089EachCounter}},
		"another grant":                           {probes: []string{k8089Flying, k8089CombatWords}},
		"a life gain":                             {probes: []string{k8089Flying, k8089Life}},
		"a draw":                                  {probes: []string{k8089Flying, k8089Draw}},
		"a noncreature token":                     {probes: []string{k8089Flying, k8089Trinket}},
		"a drain nobody can die to":               {probes: []string{k8089Flying, k8089Drain}},
		"three triggers":                          {probes: []string{k8089Flying, k8089Counter, k8089Life}},
		"a lord whose statics read no keyword":    {probes: []string{k8089Flying, k8089Counter, k8089Lord}},
		"a lord among the creatures that gain it": {probes: []string{k8089Flying, k8089Life}, creatures: []string{k8089Lord}},
		// Each player orders their own (CR 603.3b); neither is asked.
		"both players' triggers": {probes: []string{k8089Flying, k8089Counter}, foe: []string{k8089CombatWords, k8089EachCounter}},
	} {
		t.Run(name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) { return k8089Play(t, b, mode) })
		})
	}
}

// Everything that could read the keyword, or change who gains it, keeps
// the prompt. differs marks the ones whose two orders end differently on
// this very board: there a skip would have taken a real choice.
func TestAKeywordGrantStillAsksWhereTheOrderCouldShow(t *testing.T) {
	aura := func(t *testing.T, g *game.Game, me, _ *game.Player, mine uuid.UUID) {
		id := effectstest.PushCatalogPermanent(g, me.ID, "Test Aura", "Enchantment — Aura", "", false)
		effectstest.AttachForTest(t, g, id, mine)
	}
	for name, c := range map[string]struct {
		b       k8089Board
		differs bool
	}{
		// Who gains it: the set is locked in as the grant resolves.
		"a creature token":                           {b: k8089Board{probes: []string{k8089Flying, k8089Bear}}, differs: true},
		"a member exiled":                            {b: k8089Board{probes: []string{k8089Flying, k8089Exile}}},
		"a -1/-1 counter on a member":                {b: k8089Board{probes: []string{k8089Flying, k8089MinusCounter}}},
		"a type-changing static":                     {b: k8089Board{probes: []string{k8089Flying, k8089Trinket, k8089Animator}}, differs: true},
		"a type-changing static, beside a life gain": {b: k8089Board{probes: []string{k8089Flying, k8089Life, k8089Animator}}},
		"an opponent who could lose": {b: k8089Board{probes: []string{k8089Flying, k8089Drain},
			setup: func(_ *testing.T, _ *game.Game, _, opp *game.Player, _ uuid.UUID) { opp.Life = 1 }}},
		"a control-changing static": {b: k8089Board{probes: []string{k8089Flying, k8089Life, k8089Thief}}},
		"a replacement in play":     {b: k8089Board{probes: []string{k8089Flying, k8089Life, k8089Doubler}}},
		// What reads it.
		"a target without flying":                    {b: k8089Board{probes: []string{k8089Flying, k8089OnWalkers}}, differs: true},
		"a flying counter":                           {b: k8089Board{probes: []string{k8089Flying, k8089FlyingCounter}}},
		"damage from a source":                       {b: k8089Board{probes: []string{k8089Flying, k8089Damage}}},
		"a trigger the check can't read":             {b: k8089Board{probes: []string{k8089Flying, k8089Closure}}},
		"creatures with flying get +1/+1":            {b: k8089Board{probes: []string{k8089Flying, k8089Counter, k8089FlierLord}}},
		"the same static on a member":                {b: k8089Board{probes: []string{k8089Flying, k8089Life}, creatures: []string{k8089FlierLord}}},
		"creatures lose flying":                      {b: k8089Board{probes: []string{k8089Flying, k8089Life, k8089Grounding}}},
		"a static that declares nothing":             {b: k8089Board{probes: []string{k8089Flying, k8089Life, k8089Undeclared}}},
		"an opponent's static that declares nothing": {b: k8089Board{probes: []string{k8089Flying, k8089Life}, foe: []string{k8089Undeclared}}},
		"an Aura on a member":                        {b: k8089Board{probes: []string{k8089Flying, k8089Life}, setup: aura}},
	} {
		t.Run(name, func(t *testing.T) {
			if asked, _ := k8089Play(t, c.b, ""); !asked {
				t.Error("no trigger-order prompt opened")
			}
			_, a := k8089Play(t, c.b, "offered")
			_, b := k8089Play(t, c.b, "reversed")
			if c.differs && a == b {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", a)
			}
		})
	}
}

// Only the listed keywords are described. Each of these is read between
// two resolutions: by damage, destruction, targeting or state-based
// actions, or because it is a triggered ability. Indestructible is
// described since #9903, but only beside items that destroy nothing and
// deal no damage (Salvation Colossus beside Hellrider still asks:
// trigger_independence_salvation_colossus_9903_test.go).
func TestAGrantOfAnotherKeywordStillAsks(t *testing.T) {
	for _, kw := range []string{"hexproof", "shroud", "lifelink", "deathtouch", "infect", "wither", "protection from red",
		"undying", "persist", "prowess", "changeling", "defender", "islandwalk", "Flying"} {
		t.Run(kw, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushBattlefieldCreature(g, me.ID)
			source, _ := g.LookupCardForEffect(src)
			item := game.NewTriggeredItem(&source, "probe")
			item.ID = uuid.New()
			for _, kws := range [][]string{{kw}, {"flying", kw}} {
				step, ok := effects.CreaturesYouControlGainUntilEOT{Keywords: kws, Label: "probe"}.Footprint()
				if !ok {
					t.Fatal("no footprint")
				}
				g.WithWriteLock(func() {
					if _, ok := g.FootprintDeclarationForTest(item, step); ok {
						t.Errorf("a grant of %v is described", kws)
					}
				})
			}
		})
	}
	hexproof := k8089Hexproof
	if asked, _ := k8089Play(t, k8089Board{probes: []string{hexproof, k8089Counter}}, ""); !asked {
		t.Error("a hexproof grant beside a targeted counter did not ask")
	}
}
