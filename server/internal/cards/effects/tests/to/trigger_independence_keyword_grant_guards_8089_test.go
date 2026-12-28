package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_keyword_grant_guards_8089_test.go — #8089, #8488:
// the refusals of the keyword write class (game/trigger_keyword_grant.go)
// one at a time. Each case holds the REASON the prompt gives, so a batch
// that asks on some other account does not pass for the guard.

const (
	k8089Humility      = "ed7bdb3e-5c51-4547-9266-76a791e0b2b0"
	k8089Archetype     = "a5458de0-0f61-49a3-a013-d90f92559809"
	k8089BlightPriest  = "814b87fe-2a75-4ff2-8637-7e69e3fb285b"
	k8089StaticBundle  = "test-8089-bundle-with-static"
	k8089BundleGranter = "test-8089-bundle-granter"
)

func k8089Never(*game.Card, *game.Game, *game.Card) bool { return false }

func k8089Nothing(*game.Characteristic, *game.Card, *game.Game, *game.Card) {}

// k8089Fliers counts the fliers in play.
func k8089Fliers(g *game.Game) int {
	n := 0
	for i := range g.Battlefield.Cards {
		if game.HasKeyword(&g.Battlefield.Cards[i], "flying") {
			n++
		}
	}
	return n
}

var (
	k8089IfFlier = k8089("If Flier Probe", k8089Cast("If Flier Probe — if there is a flier, draw a card", effects.If{
		Cond: effects.CondBoard{Name: "a flier", Test: func(ctx *effects.Context) bool { return k8089Fliers(ctx.Game) > 0 }},
		Then: []effects.Applier{effects.DrawCards{N: 1}}}))
	k8089IfGained = k8089("If Gained Probe", k8089Cast("If Gained Probe — if you gained life this turn, draw a card", effects.If{
		Cond: effects.CondLifeGained{AtLeast: 1}, Then: []effects.Applier{effects.DrawCards{N: 1}}}))
	k8089Tap = k8089("Tap Probe", k8089Target("Tap Probe — tap target creature", effects.TargetCreature("target creature"), effects.TapChosenTargetAndFreeze{Label: "Tap Probe"}))

	// These statics carry KeywordBlind, so only the field named refuses them.
	k8089Remover = k8089("Remover Probe", nil, game.StaticAbility{Label: "Loses all abilities.", Layer: game.Layer6Ability,
		KeywordBlind: true, RemovesAbilities: true, AppliesTo: k8089Never, Apply: k8089Nothing})
	k8089CantGain = k8089("Cant Gain Probe", nil, game.StaticAbility{Label: "Can't gain abilities.", Layer: game.Layer6Ability,
		KeywordBlind: true, CantGainAbilities: true, AppliesTo: k8089Never, Apply: k8089Nothing})

	k8089FlierCount = k8089("Flier Count Probe", nil, game.StaticAbility{Label: "Power is the number of fliers.", Layer: game.Layer7PT, SubLayer: game.SubLayer7A_CDA,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) { c.Power = k8089Fliers(g) }})
)

func init() {
	// The bundle's static reads flying; the granter that hands it out
	// carries KeywordBlind, so only its GrantAbilities refuses it.
	effects.Register(effects.Spec{OracleID: k8089BundleGranter, Name: "Bundle Granter Probe",
		Grants: []effects.AbilityGrant{{Key: k8089StaticBundle, Text: "This creature gets +1/+1 as long as it has flying.",
			Static: []game.StaticAbility{{Label: "Gets +1/+1 as long as it has flying.", Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.InstanceID == source.InstanceID && game.HasKeyword(target, "flying")
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power++; c.Toughness++ }}}}},
		Static: []game.StaticAbility{{Label: "Creatures have the bundle.", Layer: game.Layer6Ability, KeywordBlind: true,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.Name == "Theirs" },
			Apply:     k8089Nothing, GrantAbilities: []string{k8089StaticBundle}}}})
}

func k8089CantCompare(card string) string {
	return "The game can't yet compare " + card + "'s trigger with the others, so it can't tell whether the order matters."
}

func k8089CouldChange(card string) string {
	return card + " could change how these triggers resolve."
}

// k8089Why is the sentence of the trigger-order prompt the board opens, or
// "" when none opens. Targets are answered with Mine on the way.
func k8089Why(t *testing.T, b k8089Board) string {
	t.Helper()
	g, mine := k8089Table(t, b, "")
	for i := 0; i < 32; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch.TriggerOrderWhy
		}
		if len(g.PendingChoices) > 0 {
			effectstest.AnswerPickTarget(t, g, mine)
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return ""
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack never settled")
	return ""
}

func k8089Theirs(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Theirs" {
			return c.InstanceID
		}
	}
	t.Fatal("Theirs is not on the battlefield")
	return uuid.Nil
}

func TestAKeywordGrantBesideAnIfAnInducedItemOrATapStillAsks(t *testing.T) {
	for name, c := range map[string]struct {
		probes  []string
		gained  bool // me gained life earlier this turn
		why     string
		differs bool
	}{
		// The draw happens only if the grant came first.
		"an if that reads flying":      {probes: []string{k8089Flying, k8089IfFlier}, why: k8089CantCompare("If Flier Probe"), differs: true},
		"an if that reads no keyword":  {probes: []string{k8089Flying, k8089IfGained}, gained: true, why: k8089CantCompare("If Gained Probe")},
		"the item a life gain induces": {probes: []string{k8089Flying, k8089Life, k8089BlightPriest}, why: k8089CantCompare("Marauding Blight-Priest")},
		// Two taps of one target commute with each other (the eighty-fifth
		// amendment), and since #9903 a tap is a step that reads no
		// keyword: vigilance is read only as attackers are declared, and
		// the probe's "target creature" clause declares KeywordBlind. So
		// beside a flying grant the batch no longer asks.
		"two taps of one target, which no longer ask (#9903)": {probes: []string{k8089Flying, k8089Tap, k8089Tap}, why: ""},
	} {
		t.Run(name, func(t *testing.T) {
			b := k8089Board{probes: c.probes}
			if c.gained {
				b.setup = func(t *testing.T, g *game.Game, me, _ *game.Player, mine uuid.UUID) {
					g.WithWriteLock(func() {
						card, _ := g.LookupCardForEffect(mine)
						if err := (effects.GainLife{Amount: 1}).Apply(effects.NewContext(g, game.NewTriggeredItem(&card, "gain"))); err != nil {
							t.Fatal(err)
						}
					})
				}
			}
			if got := k8089Why(t, b); got != c.why {
				t.Errorf("reason %q, want %q", got, c.why)
			}
			if !c.differs {
				return
			}
			_, first := k8089Play(t, b, "offered")
			_, second := k8089Play(t, b, "reversed")
			if first == second {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", first)
			}
		})
	}
	if got := k8089Why(t, k8089Board{probes: []string{k8089Life, k8089Draw, k8089BlightPriest}}); got != "" {
		t.Errorf("with no grant the induced item asks for another reason: %q", got)
	}
}

func TestAKeywordGrantBesideAnAbilityRemoverOrKeywordReaderStillAsks(t *testing.T) {
	for name, c := range map[string]struct{ card, oracle string }{
		"loses all abilities":                  {"Humility", k8089Humility},
		"loses all abilities, declared blind":  {"Remover Probe", k8089Remover},
		"can't have or gain":                   {"Archetype of Imagination", k8089Archetype},
		"can't gain abilities, declared blind": {"Cant Gain Probe", k8089CantGain},
		"grants a bundle with a static":        {"Bundle Granter Probe", k8089BundleGranter},
		"a CDA that counts fliers":             {"Flier Count Probe", k8089FlierCount},
	} {
		t.Run(name, func(t *testing.T) {
			b := k8089Board{probes: []string{k8089Flying, k8089Life}, foe: []string{c.oracle}}
			if got, want := k8089Why(t, b), k8089CouldChange(c.card); got != want {
				t.Errorf("reason %q, want %q", got, want)
			}
		})
	}
}

// The scoped records in play are read by the kind of each mod and by how
// they end. The records here are on the opponent's creature, which the
// batch never touches.
func TestAKeywordGrantBesideAScopedRecordItCantReadStillAsks(t *testing.T) {
	const source = "Record Source"
	record := func(d func(ctx *effects.Context, src uuid.UUID) game.Duration, mods ...game.Mod) func(*testing.T, *game.Game, *game.Player, *game.Player, uuid.UUID) {
		return func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
			t.Helper()
			src := effectstest.PushCatalogPermanent(g, me.ID, source, "Enchantment", "", false)
			target := k8089Theirs(t, g)
			g.WithWriteLock(func() {
				card, _ := g.LookupCardForEffect(src)
				ctx := effects.NewContext(g, game.NewTriggeredItem(&card, "record"))
				if err := (effects.ScopedEffectFor{Target: target, Mods: mods, Duration: d(ctx, src), Label: "record"}).Apply(ctx); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	eot := func(ctx *effects.Context, _ uuid.UUID) game.Duration { return effects.DurationUntilEndOfTurn(ctx) }
	whileSource := func(ctx *effects.Context, src uuid.UUID) game.Duration {
		d, ok := effects.DurationWhileSourceRemains(ctx, src)
		if !ok {
			t.Fatal("no duration")
		}
		return d
	}
	for name, c := range map[string]struct {
		setup func(*testing.T, *game.Game, *game.Player, *game.Player, uuid.UUID)
		asks  bool
	}{
		"a pump, which it can read":          {setup: record(eot, game.ModifyPTMod(1, 1))},
		"a type":                             {setup: record(eot, game.AddTypesMod("Artifact")), asks: true},
		"a creature type":                    {setup: record(eot, game.AddSubtypesMod("Elf")), asks: true},
		"loses all abilities":                {setup: record(eot, game.LoseAllAbilitiesMod()), asks: true},
		"a granted bundle with a static":     {setup: record(eot, game.GrantAbilitiesMod(k8089StaticBundle)), asks: true},
		"a pump and an unread mod":           {setup: record(eot, game.ModifyPTMod(1, 1), game.AddTypesMod("Artifact")), asks: true},
		"a pump for as long as a card stays": {setup: record(whileSource, game.ModifyPTMod(1, 1)), asks: true},
	} {
		t.Run(name, func(t *testing.T) {
			want := ""
			if c.asks {
				want = k8089CouldChange(source)
			}
			if got := k8089Why(t, k8089Board{probes: []string{k8089Flying, k8089Life}, setup: c.setup}); got != want {
				t.Errorf("reason %q, want %q", got, want)
			}
		})
	}
}

// Printed and granted offspring both paid make two copies, and each brings
// a static. Two of those are not compared.
func TestTwoOffspringCopiesThatBringAStaticStillAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Printed Offspring Probe", TypeLine: "Creature — Test", ManaCost: "{2}{W}",
			OracleID: o8488Printed, Power: 2, Toughness: 2, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{W}{W}{W}{W}{W}{W}{W}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0, 1}, Strict: true}); err != nil {
		t.Fatalf("cast with both offspring costs: %v", err)
	}
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no trigger-order prompt opened")
	}
	if want := k8089CantCompare("Printed Offspring Probe"); len(ch.TriggerOrderIDs) != 3 || ch.TriggerOrderWhy != want {
		t.Errorf("%d triggers, reason %q; want 3 and %q", len(ch.TriggerOrderIDs), ch.TriggerOrderWhy, want)
	}
}
