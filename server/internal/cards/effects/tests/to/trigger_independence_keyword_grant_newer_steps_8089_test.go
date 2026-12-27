package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_keyword_grant_newer_steps_8089_test.go — #8089,
// #8488: the keyword write class beside the steps and the static field of
// ADR 0018's eighty-sixth and eighty-seventh amendments (#8616, #8572).
// None is on its lists, so each keeps the prompt.

var (
	k8089CounterOff = k8089("Counter Off Probe", k8089Cast("Counter Off Probe — remove a slumber counter", effects.CounterOffThis{Kind: "slumber", N: 1}))
	k8089Sacrifice  = k8089("Sacrifice Probe", k8089Cast("Sacrifice Probe — sacrifice it unless it escaped", effects.SacrificeThisUnlessItEscapedStep{}))
	k8089PutLand    = k8089("Put Land Probe", k8089Cast("Put Land Probe — put a land from your hand", effects.MayPutALandFromHand("Put Land Probe")))
	k8089ReturnLand = k8089("Return Land Probe", k8089Cast("Return Land Probe — return a land you control", effects.ReturnALandYouControl{Question: "Return a land"}))
	k8089Becomes    = k8089("Becomes Probe", k8089Target("Becomes Probe — target creature becomes a Demon", effects.TargetCreature("target creature"),
		effects.TheTargetBecomesAndGains{Subtype: "Demon", Keys: []string{k8089StaticBundle}, Label: "Becomes Probe"}))
	k8089IfLands = k8089("If Lands Probe", k8089Cast("If Lands Probe — if you control no land, draw a card", effects.If{
		Cond: effects.CondLands{Name: "no land", Test: func(*effects.Context) bool { return true }}, Then: []effects.Applier{effects.DrawCards{N: 1}}}))

	// Changes types while a counter is on it, and also declares that it
	// reads no keyword: only its layer refuses it beside a locked set.
	k8089Slumberer = k8089("Slumberer Probe", nil, k8089WhileSlumbering(game.StaticAbility{Label: "Is a land while it slumbers.", Layer: game.Layer4Type,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Types = []string{"Land"} }}))

	// Its copy would bring a keyword static that a counter switches.
	o8488Slumberer = o8488Lord("Slumbering Lord Probe", k8089WhileSlumbering(game.StaticAbility{Label: "Has first strike while it slumbers.", Layer: game.Layer6Ability,
		GrantsKeywords: []string{"first strike"},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Abilities = game.AppendKeywordAbility(c.Abilities, "first strike")
		}}))
)

func k8089WhileSlumbering(st game.StaticAbility) game.StaticAbility {
	st.SelfOnly, st.WhileOwnCounter, st.KeywordBlind = true, "slumber", true
	st.AppliesTo = func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && target.Counters["slumber"] > 0
	}
	return st
}

// k8089SlumberCounters puts three slumber counters on each permanent of
// that name.
func k8089SlumberCounters(name string) func(*testing.T, *game.Game, *game.Player, *game.Player, uuid.UUID) {
	return func(t *testing.T, g *game.Game, _, _ *game.Player, _ uuid.UUID) {
		t.Helper()
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if c := g.Battlefield.Cards[i]; c.Name == name {
					if err := g.AddCounterForEffect(c.InstanceID, "slumber", 3); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

func TestAKeywordGrantBesideTheNewerStepsStillAsks(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		setup        func(*testing.T, *game.Game, *game.Player, *game.Player, uuid.UUID)
	}{
		{"Counter Off Probe", k8089CounterOff, k8089SlumberCounters("Counter Off Probe")},
		{"Sacrifice Probe", k8089Sacrifice, nil},
		{"Put Land Probe", k8089PutLand, nil},
		{"Return Land Probe", k8089ReturnLand, nil},
		{"Becomes Probe", k8089Becomes, nil},
		{"If Lands Probe", k8089IfLands, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := k8089Board{probes: []string{k8089Flying, c.oracle}, setup: c.setup}
			if got, want := k8089Why(t, b), k8089CantCompare(c.name); got != want {
				t.Errorf("reason %q, want %q", got, want)
			}
		})
	}
}

// Arixmethes, Slumbering Isle is a creature or a land by its counters, so
// who gains the keyword could change. Its declaration (WhileOwnCounter)
// says nothing of that.
func TestAKeywordGrantBesideAWhileOwnCounterStaticStillAsks(t *testing.T) {
	const arixmethes = "Arixmethes, Slumbering Isle"
	for _, c := range []struct{ name, oracle string }{
		{arixmethes, effectstest.OracleByName(arixmethes)},
		{"Slumberer Probe", k8089Slumberer},
	} {
		// Yours could join the set; an opponent's is refused all the same.
		for _, mine := range []bool{true, false} {
			b := k8089Board{probes: []string{k8089Flying, k8089Life}, setup: k8089SlumberCounters(c.name)}
			if mine {
				b.creatures = []string{c.oracle}
			} else {
				b.foe = []string{c.oracle}
			}
			// Arixmethes' own "you may" is the caster's: only the opponent's
			// stays out of the batch.
			if mine && c.name == arixmethes {
				b.probes = b.probes[:1]
			}
			if got, want := k8089Why(t, b), k8089CouldChange(c.name); got != want {
				t.Errorf("%s, mine %v: reason %q, want %q", c.name, mine, got, want)
			}
		}
	}
}

func TestOffspringWhoseCopyBringsAWhileOwnCounterStaticStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	o8488Cast(t, g, me, "Slumbering Lord Probe", "Creature — Test", "{2}{W}", o8488Slumberer, 1, 1, 0)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil || ch.TriggerOrderWhy != k8089CantCompare("Slumbering Lord Probe") {
		t.Errorf("prompt %+v, want one that can't compare Slumbering Lord Probe", ch)
	}
}

const o8616PrintedOnly = "test-8488-printed-offspring-only"

func init() {
	effects.Register(effects.Spec{
		OracleID:      o8616PrintedOnly,
		Name:          "Printed Offspring Only Probe",
		OptionalCosts: []game.AdditionalCost{effects.Offspring("{2}")},
		Triggered:     []game.TriggeredAbility{effects.OffspringToken("Printed Offspring Only Probe")},
	})
}

// Salinae copies the creature SPELL, and the check reads that copy by the
// code offspring's token is read by. Neither of offspring's allowances
// holds there: the copy of a spell whose offspring cost was paid was paid
// for too, so its own row can fire, and a keyword static is not read.
func TestSalinaesCopyGetsNoneOfOffspringsAllowances(t *testing.T) {
	cast := func(t *testing.T, name, typeLine, oracle string, paid bool) (*game.Game, *game.PendingChoice) {
		t.Helper()
		g, me, _ := t8616SalinaeAndArixmethes(t, 4)
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{2}{W}", OracleID: oracle,
				Power: 1, Toughness: 1, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
		})
		effectstest.FloatMana(t, g, me, "{W}{W}{W}{W}{W}")
		params := game.CastSpellParams{Strict: true}
		if paid {
			params.OptionalCosts = []int{0}
		}
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatal(err)
		}
		return g, effectstest.SettleUntilOrderPrompt(t, g)
	}
	for _, c := range []struct {
		what, name, typeLine, oracle string
		paid                         bool
	}{
		{"a keyword static", "Blade Splicer", "Creature — Phyrexian Human Artificer", o8488BladeSplicer, false},
		{"a paid offspring row", "Printed Offspring Only Probe", "Creature — Test", o8616PrintedOnly, true},
		{"an unpaid offspring row", "Printed Offspring Only Probe", "Creature — Test", o8616PrintedOnly, false},
	} {
		t.Run(c.what, func(t *testing.T) {
			g, ch := cast(t, c.name, c.typeLine, c.oracle, c.paid)
			if ch == nil {
				t.Fatal("no trigger-order prompt opened")
			}
			if want := k8089CantCompare("Salinae"); ch.TriggerOrderWhy != want {
				t.Errorf("reason %q, want %q", ch.TriggerOrderWhy, want)
			}
			if !c.paid {
				return
			}
			// The rule the refusal rests on: the copy's own row does fire.
			t8616Settle(t, g)
			if cards, tokens := t8616Named(g, c.name); cards != 1 || tokens != 3 {
				t.Errorf("%d cards and %d tokens, want 1 and 3: Salinae's copy and an offspring of each", cards, tokens)
			}
		})
	}
}

// Beside a locked set Salinae's copy is a creature that gains the keyword
// or not by the order.
func TestAKeywordGrantBesideSalinaesCopyStillAsks(t *testing.T) {
	play := func(reversed bool) (why, final string) {
		g, me := t8616Game(t)
		pushUpkeepCard(t, g, me, "Salinae, the Ocean Mother", "Legendary Creature — Whale God")
		effectstest.PushCatalogPermanent(g, me.ID, "Flying Grant Probe", "Enchantment", k8089Flying, false)
		effectstest.ToMain(t, g)
		id := t61CastCreature(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatal("no trigger-order prompt opened")
		}
		why = ch.TriggerOrderWhy
		k8089Settle(t, g, id, reversed)
		return why, k8089Final(g)
	}
	why, first := play(false)
	if want := k8089CantCompare("Salinae"); why != want {
		t.Errorf("reason %q, want %q", why, want)
	}
	if _, second := play(true); first == second {
		t.Errorf("both orders give one game, so this case shows no choice:\n%s", first)
	}
}
