package teststo

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_upkeep_rows_9494_test.go — #9494: upkeep triggers of
// the #9311 audit beside each other, in one seat's upkeep at a four-seat
// table. Each real card stands beside one probe or real card at a time: the
// batches whose order can't matter open no prompt and end in one state in
// both orders, and those whose order can matter still ask.

func u9494(name string, steps ...effects.Applier) string {
	row := effects.AtYourUpkeep(name+" — at the beginning of your upkeep", effects.Do(steps...))
	return k8089("Upkeep "+name, &row)
}

func u9494Target(name string, spec *game.TargetSpec, steps ...effects.Applier) string {
	row := effects.Targeting(effects.AtYourUpkeep(name+" — at the beginning of your upkeep", effects.Do(steps...)), spec)
	return k8089("Upkeep "+name, &row)
}

var (
	u9494Life    = u9494("Life Probe", effects.GainLife{Amount: 5})
	u9494Draw    = u9494("Draw Probe", effects.DrawCards{N: 1})
	u9494Scry    = u9494("Scry Probe", effects.Scry{N: 1})
	u9494Mill    = u9494("Mill Probe", effects.MillCards{N: 2})
	u9494MillOpp = u9494("Opponent Mill Probe", effects.MillEachOpponent{N: 2})
	u9494Drain   = u9494("Drain Probe", effects.EachOpponentLosesLife{N: 1})
	u9494Spirit  = u9494("Spirit Probe", effects.CreateToken{Template: game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1}, N: 1})
	u9494Costly  = u9494("Costly Token Probe", effects.CreateToken{Template: game.Card{Name: "Costly", TypeLine: "Token Creature — Knight", ManaCost: "{W}{B}", Power: 1, Toughness: 1}, N: 1})
	u9494Rock    = u9494("Treasure Probe", effects.CreateToken{Template: effects.TreasureToken(), N: 1})
	u9494Team    = u9494("Team Counter Probe", effects.CounterOnEachCreatureYouControl{N: 1})
	u9494Closure = u9494("Closure Probe", effects.Instruction(func(*effects.Context) error { return nil }))
	u9494Pay     = u9494("Payment Probe", effects.MayPay{Cost: "{1}", Question: "Pay {1}?",
		Then: effects.MayPayStep("test/9494-may-pay-draw", effects.DrawCards{N: 1})})
	u9494Destroy = u9494Target("Destroy Probe", effects.TargetPermanent("target permanent"), effects.DestroyChosenTarget{})
	u9494Counter = u9494Target("Counter Probe", effects.TargetCreature("target creature"), effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 1})

	u9494DeathWatch = func() string {
		row := effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Kind == game.EventLTB
		}, "Death Watch Probe — draw a card", effects.Do(effects.DrawCards{N: 1}))
		return k8089("Upkeep Death Watch Probe", &row)
	}()
	u9494MillWatch = func() string {
		row := effects.On(game.EventMill, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
			"Mill Watch Probe — gain 1 life", effects.Do(effects.GainLife{Amount: 1}))
		return k8089("Upkeep Mill Watch Probe", &row)
	}()
	u9494Lifelink = k8089("Upkeep Lifelink Probe", nil, effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "lifelink"))
)

// u9494Board is one upkeep: the cards' oracle IDs, on a board with me's 3/3
// Mine, an artifact Relic, and a 2/2 for each opponent. aim names the
// permanent a target clause picks.
type u9494Board struct {
	cards []string
	aim   string
	setup func(t *testing.T, g *game.Game, me *game.Player)
}

func u9494Set(g *game.Game, id uuid.UUID, change func(c *game.Card)) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				change(&g.Battlefield.Cards[i])
			}
		}
	})
}

func u9494ID(g *game.Game, name string) (id uuid.UUID) {
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == name {
				id = g.Battlefield.Cards[i].InstanceID
				return
			}
		}
	})
	return id
}

// u9494SeatAfter is the player n seats after me.
func u9494SeatAfter(g *game.Game, me uuid.UUID, n int) *game.Player {
	for i, p := range g.Seats {
		if p.ID == me {
			return g.Seats[(i+n)%len(g.Seats)]
		}
	}
	return nil
}

// u9494Devout gives me's Relic a cost of white mana symbols.
func u9494Devout(n int) func(*testing.T, *game.Game, *game.Player) {
	return func(_ *testing.T, g *game.Game, _ *game.Player) {
		u9494Set(g, u9494ID(g, "Relic"), func(c *game.Card) { c.ManaCost = strings.Repeat("{W}", n) })
	}
}

func u9494Play(t *testing.T, b u9494Board, mode string) (asked bool, final string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	effectstest.PushVanillaCreature(g, me.ID, "Mine", 3, 3)
	effectstest.PushCatalogPermanent(g, me.ID, "Relic", "Artifact", "", false)
	for _, p := range g.Seats {
		if p.ID != me.ID {
			effectstest.PushVanillaCreature(g, p.ID, "Theirs", 2, 2)
		}
		p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Bear", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
	}
	for _, o := range b.cards {
		spec, ok := effects.Lookup(o)
		if !ok {
			t.Fatalf("%s is not registered", o)
		}
		line, pow, tou := "Enchantment", 0, 0
		switch spec.Name {
		case "Karn, Legacy Reforged":
			line = "Legendary Artifact Creature — Golem"
		case "Cinder Giant":
			line, pow, tou = "Creature — Giant", 5, 3
		case "Hag of Scoured Thoughts":
			line, pow, tou = "Creature — Hag Warlock", 2, 4
		}
		id := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, line, o, false)
		u9494Set(g, id, func(c *game.Card) {
			c.Power, c.Toughness = pow, tou
			if spec.Name == "Karn, Legacy Reforged" {
				c.ManaCost = "{5}"
			}
		})
	}
	if b.setup != nil {
		b.setup(t, g, me)
	}
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	if mode != "" {
		me.TriggerOrder = game.TriggerOrderAlways
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked = true
				order := slices.Clone(ch.TriggerOrderIDs)
				if mode == "reversed" {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, order)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetCard, ID: u9494ID(g, b.aim)})
			case game.PendingChoiceScry:
				err = g.ResolveScry(ch.ID, ch.Chooser, ch.ScryCards, nil)
			case game.PendingChoicePayUnless:
				err = g.ResolvePayUnless(ch.ID, ch.Chooser, false)
			case game.PendingChoiceCommanderReturn:
				err = g.ResolveCommanderReturn(ch.ID, ch.Chooser, true)
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) || g.State != game.StateActive {
			return asked, u9494Final(g)
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false, ""
}

// u9494Final is k8089Final with the mana pools and the damage marked.
func u9494Final(g *game.Game) string {
	var damage []string
	out := k8089Final(g)
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			out += fmt.Sprintf("\nseat %d mana %d", i, p.ManaPool.Total())
		}
		for i := range g.Battlefield.Cards {
			damage = append(damage, fmt.Sprintf("%s damage %d", g.Battlefield.Cards[i].Name, g.Battlefield.Cards[i].DamageMarked))
		}
	})
	slices.Sort(damage)
	return out + "\n" + strings.Join(damage, "\n")
}

type u9494Asks struct {
	b u9494Board
	// differs marks a board whose two orders really end differently.
	differs bool
}

func u9494Check(t *testing.T, quiet map[string]u9494Board, asks map[string]u9494Asks) {
	t.Helper()
	for name, b := range quiet {
		t.Run("quiet beside "+name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) { return u9494Play(t, b, mode) })
		})
	}
	for name, c := range asks {
		t.Run("asks beside "+name, func(t *testing.T) {
			if asked, _ := u9494Play(t, c.b, ""); !asked {
				t.Error("no trigger-order prompt opened")
			}
			_, a := u9494Play(t, c.b, "offered")
			_, b := u9494Play(t, c.b, "reversed")
			if c.differs && a == b {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", a)
			}
		})
	}
}

func u9494Row(oracle string) func(others ...string) u9494Board {
	return func(others ...string) u9494Board {
		return u9494Board{cards: append([]string{oracle}, others...), aim: "Mine"}
	}
}

func (b u9494Board) with(setup func(*testing.T, *game.Game, *game.Player)) u9494Board {
	b.setup = setup
	return b
}

func (b u9494Board) at(aim string) u9494Board {
	b.aim = aim
	return b
}

func TestMarchOfTheCanonizedAsksOnlyWhereDevotionCanChange(t *testing.T) {
	march := u9494Row(effectstest.OracleByName("March of the Canonized"))
	seven := u9494Devout(7)
	u9494Check(t, map[string]u9494Board{
		"a life gain":                    march(u9494Life).with(seven),
		"a scry":                         march(u9494Scry).with(seven),
		"a creature token":               march(u9494Spirit).with(seven),
		"a Treasure":                     march(u9494Rock).with(seven),
		"Awakening Zone":                 march(effectstest.OracleByName("Awakening Zone")).with(seven),
		"an anthem no creature needs":    march(u9494Spirit, k8089Lord).with(seven),
		"Karn, whose P/T entries raise":  march(effectstest.OracleByName("Karn, Legacy Reforged")).with(seven),
		"a creature token at six, twice": march(u9494Spirit, u9494Life).with(seven),
	}, map[string]u9494Asks{
		"a token with a mana cost":         {b: march(u9494Costly).with(seven)},
		"the devout permanent's exit":      {b: march(u9494Destroy).at("Relic").with(seven), differs: true},
		"a static that declares nothing":   {b: march(u9494Spirit, k8089Undeclared).with(seven)},
		"a control-changing static":        {b: march(u9494Spirit, k8089Thief).with(seven)},
		"a trigger the check can't read":   {b: march(u9494Closure).with(seven)},
		"a counter on one of its creature": {b: march(u9494Counter).with(seven)},
		"an opponent who could lose": {b: march(u9494Drain).with(func(t *testing.T, g *game.Game, me *game.Player) {
			seven(t, g, me)
			u9494SeatAfter(g, me.ID, 1).Life = 1
		})},
	})
}

func TestAwakeningZoneAsksOnlyBesideAReaderOfItsToken(t *testing.T) {
	zone := u9494Row(effectstest.OracleByName("Awakening Zone"))
	u9494Check(t, map[string]u9494Board{
		"a life gain": zone(u9494Life),
		"a draw":      zone(u9494Draw),
		"a Treasure":  zone(u9494Rock),
	}, map[string]u9494Asks{
		"a mana payment":                {b: zone(u9494Pay)},
		"a counter on each creature":    {b: zone(u9494Team), differs: true},
		"damage to each other creature": {b: zone(effectstest.OracleByName("Cinder Giant")), differs: true},
	})
}

func TestKarnLegacyReforgedAsksOnlyWhereArtifactsCanChange(t *testing.T) {
	karn := u9494Row(effectstest.OracleByName("Karn, Legacy Reforged"))
	u9494Check(t, map[string]u9494Board{
		"a life gain":                 karn(u9494Life),
		"a draw":                      karn(u9494Draw),
		"a scry":                      karn(u9494Scry),
		"a mill":                      karn(u9494Mill),
		"a drain":                     karn(u9494Drain),
		"a creature token":            karn(u9494Spirit),
		"Awakening Zone":              karn(effectstest.OracleByName("Awakening Zone")),
		"Hag of Scoured Thoughts":     karn(effectstest.OracleByName("Hag of Scoured Thoughts")),
		"an anthem no creature needs": karn(u9494Spirit, k8089Lord),
	}, map[string]u9494Asks{
		"a Treasure":                      {b: karn(u9494Rock), differs: true},
		"Descent into Avernus":            {b: karn(effectstest.OracleByName("Descent into Avernus")), differs: true},
		"an artifact's exit":              {b: karn(u9494Destroy).at("Relic"), differs: true},
		"a creature that may be artifact": {b: karn(u9494Counter)},
		"a mana payment":                  {b: karn(u9494Pay)},
		"a type-changing static":          {b: karn(u9494Spirit, k8089Animator)},
		"a trigger the check can't read":  {b: karn(u9494Closure)},
		"an opponent who could lose": {b: karn(u9494Drain).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			u9494SeatAfter(g, me.ID, 1).Life = 1
		})},
	})
}

func TestHagOfScouredThoughtsAsksOnlyBesideOpponentsCards(t *testing.T) {
	hag := u9494Row(effectstest.OracleByName("Hag of Scoured Thoughts"))
	u9494Check(t, map[string]u9494Board{
		"a life gain":      hag(u9494Life),
		"your own draw":    hag(u9494Draw),
		"your own scry":    hag(u9494Scry),
		"your own mill":    hag(u9494Mill),
		"a creature token": hag(u9494Spirit),
		"a drain":          hag(u9494Drain),
		// #10063: an anthem in a graveyard functions only from the
		// battlefield (CR 113.6), so exiling it changes no rule.
		"a battlefield anthem in a graveyard": hag(u9494Life).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			p := u9494SeatAfter(g, me.ID, 1)
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lord Probe", OracleID: k8089Lord, TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
		}),
	}, map[string]u9494Asks{
		"another mill of theirs":         {b: hag(u9494MillOpp), differs: true},
		"a watcher of milling":           {b: hag(u9494Life, u9494MillWatch)},
		"a trigger the check can't read": {b: hag(u9494Closure)},
		// Destroyed first, their creature's card is exiled with the rest.
		"a creature of theirs destroyed": {b: hag(u9494Destroy).at("Theirs"), differs: true},
		// Anger's haste works from its owner's graveyard (CR 113.6, #10063).
		"a card that shapes the rules from a graveyard": {b: hag(u9494Life).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			p := u9494SeatAfter(g, me.ID, 1)
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Anger", OracleID: effectstest.OracleByName("Anger"), TypeLine: "Creature — Incarnation", Owner: p.ID, Controller: p.ID})
		})},
		"a commander in a graveyard": {b: hag(u9494Life).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			p := u9494SeatAfter(g, me.ID, 1)
			p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Their Commander", TypeLine: "Legendary Creature — Bear", IsCommander: true, Owner: p.ID, Controller: p.ID})
		})},
		"an opponent who could lose": {b: hag(u9494Drain).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			u9494SeatAfter(g, me.ID, 1).Life = 1
		})},
	})
}

func TestCinderGiantAsksOnlyWhereItsCreaturesCanChange(t *testing.T) {
	giant := u9494Row(effectstest.OracleByName("Cinder Giant"))
	small := func(_ *testing.T, g *game.Game, me *game.Player) {
		effectstest.PushVanillaCreature(g, me.ID, "Small", 2, 2)
	}
	u9494Check(t, map[string]u9494Board{
		"a life gain":                    giant(u9494Life),
		"a draw":                         giant(u9494Draw),
		"a scry, as a creature dies":     giant(u9494Scry).with(small),
		"a draw, as a creature dies":     giant(u9494Draw).with(small),
		"a drain, as a creature dies":    giant(u9494Drain).with(small),
		"a Treasure, as a creature dies": giant(u9494Rock).with(small),
		"Descent into Avernus":           giant(effectstest.OracleByName("Descent into Avernus")).with(small),
		// Lifelink's gain is declared (#8726): nothing here reads it.
		"a lifelink grant": giant(u9494Life, u9494Lifelink),
	}, map[string]u9494Asks{
		"a creature token":                    {b: giant(u9494Spirit), differs: true},
		"a counter that saves a creature":     {b: giant(u9494Counter).at("Small").with(small), differs: true},
		"a counter on each creature":          {b: giant(u9494Team).with(small), differs: true},
		"a second Cinder Giant":               {b: giant(effectstest.OracleByName("Cinder Giant"))},
		"your own mill, as one dies":          {b: giant(u9494Mill).with(small)},
		"a watcher of deaths":                 {b: giant(u9494Life, u9494DeathWatch).with(small)},
		"a lifelink grant and a gain watcher": {b: giant(u9494Life, u9494Lifelink, effectstest.B24AjanisPridemateOracle)},
		"a trigger the check can't read":      {b: giant(u9494Closure)},
		"a commander that would die": {b: giant(u9494Life).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			u9494Set(g, effectstest.PushVanillaCreature(g, me.ID, "Boss", 2, 2), func(c *game.Card) { c.IsCommander = true })
		})},
	})
}

func TestDescentIntoAvernusAsksOnlyWhereItsTreasuresOrDamageShow(t *testing.T) {
	descent := u9494Row(effectstest.OracleByName("Descent into Avernus"))
	life := func(seat, n int) func(*testing.T, *game.Game, *game.Player) {
		return func(_ *testing.T, g *game.Game, me *game.Player) { u9494SeatAfter(g, me.ID, seat).Life = n }
	}
	u9494Check(t, map[string]u9494Board{
		"a life gain":                     descent(u9494Life),
		"a life gain, at 3 life":          descent(u9494Life).with(life(0, 3)),
		"a draw":                          descent(u9494Draw),
		"a drain":                         descent(u9494Drain),
		"a creature token":                descent(u9494Spirit),
		"a counter on a creature":         descent(u9494Counter),
		"Awakening Zone":                  descent(effectstest.OracleByName("Awakening Zone")),
		"Hag of Scoured Thoughts":         descent(effectstest.OracleByName("Hag of Scoured Thoughts")),
		"a second Descent into Avernus":   descent(effectstest.OracleByName("Descent into Avernus")),
		"a replacement that doesn't care": descent(u9494Life, k8089Doubler),
	}, map[string]u9494Asks{
		"a life gain, at 2 life":           {b: descent(u9494Life).with(life(0, 2)), differs: true},
		"an opponent's last life and mill": {b: descent(u9494MillOpp).with(life(1, 2))},
		"a mana payment":                   {b: descent(u9494Pay)},
		"the enchantment destroyed":        {b: descent(u9494Destroy).at("Descent into Avernus"), differs: true},
		"a trigger the check can't read":   {b: descent(u9494Closure)},
		"a doubler of counters": {b: descent(u9494Life).with(func(_ *testing.T, g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Doubling Season", "Enchantment", effectstest.OracleByName("Doubling Season"), false)
		})},
	})
}
