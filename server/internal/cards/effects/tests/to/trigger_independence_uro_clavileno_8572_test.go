package teststo

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_uro_clavileno_8572_test.go — #8572's last two rows.
//
// Uro, Titan of Nature's Wrath asked for an order for its own pair on
// every hard cast: "sacrifice it unless it escaped" beside "gain 3 life,
// draw a card, then you may put a land" (11601000 t7 and t8, 11601002 t8,
// 11601003 t5). Clavileño's Demon grant asked beside Glass-Cast Heart's
// Blood token (11600102 t5, 11600103 t5). Each is now described. The land
// is read off its player's hand and library together, so the pair still
// asks when that deck has a land whose entry the order can change.

type t8572Land struct{ name, typeLine string }

func TestUroAndClavilenoDeclareFootprints(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Uro, Titan of Nature's Wrath", 0, []game.FootprintKind{game.FootprintSacrificeSourceUnlessEscaped}},
		{"Uro, Titan of Nature's Wrath", 1, []game.FootprintKind{game.FootprintGainLife, game.FootprintDraw, game.FootprintPutLandFromHand}},
		{"Phlage, Titan of Fire's Fury", 0, []game.FootprintKind{game.FootprintSacrificeSourceUnlessEscaped}},
		{"Clavileño, First of the Blessed", 0, []game.FootprintKind{game.FootprintGrantTargets}},
		{"Simic Growth Chamber", 0, []game.FootprintKind{game.FootprintReturnLandYouControl}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row {
			t.Errorf("%s has %d rows, want row %d", c.name, len(rows), c.row)
			continue
		}
		var got []game.FootprintKind
		for _, s := range rows[c.row].Footprint {
			got = append(got, s.Kind)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s row %d declares %v, want %v", c.name, c.row, got, c.want)
		}
	}
}

// t8572Uro puts Uro onto the battlefield (it did not escape) with the
// given lands in my hand and library, and runs the stack out. A trigger
// order is answered as offered, or reversed. Uro's land drop puts the
// named land. It returns the number of order prompts and the end of the
// game as a string that two runs can be compared by.
func t8572Uro(t *testing.T, mode game.TriggerOrderMode, reversed bool, put string, hand, library []t8572Land, board func(g *game.Game, me *game.Player)) (int, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	for _, name := range []string{"Island", "Forest", "Wastes"} {
		effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+strings.Replace(name, "Wastes", "", 1), "", false)
	}
	if board != nil {
		board(g, me)
	}
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	for _, l := range hand {
		effectstest.HandCardForTest(me, l.name, l.typeLine, effectstest.OracleByName(l.name))
	}
	for _, l := range library {
		// Under the cards the test draws.
		me.Library.Cards = append([]game.Card{{InstanceID: uuid.New(), Name: l.name, TypeLine: l.typeLine,
			OracleID: effectstest.OracleByName(l.name), Owner: me.ID, Controller: me.ID}}, me.Library.Cards...)
	}
	uro := effectstest.SeedGraveyardCard(t, g, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", uroOracle)
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if c := &me.Graveyard.Cards[i]; c.InstanceID == uro {
				c.Power, c.Toughness = 6, 6
			}
		}
		if err := g.ReturnFromGraveyardForEffect(uro, game.ZoneBattlefield); err != nil {
			t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
		}
	})

	named := func(ids []uuid.UUID, name string) []uuid.UUID {
		for _, id := range ids {
			if c, ok := g.LookupCardForEffect(id); ok && c.Name == name {
				return []uuid.UUID{id}
			}
		}
		return nil
	}
	asked := 0
	for i := 0; ; i++ {
		if i > 96 {
			t.Fatal("the stack never settled")
		}
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				asked++
				order := slices.Clone(c.TriggerOrderIDs)
				if reversed {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, order)
			case game.PendingChoiceChooseCards:
				err = g.ResolveChooseCards(c.ID, c.Chooser, named(c.ChooseCards, put))
			case game.PendingChoiceEntryPayLife:
				err = g.ResolveEntryPayLife(c.ID, c.Chooser, true)
			case game.PendingChoiceOwnPermanents:
				err = g.ResolveOwnPermanents(c.ID, c.Chooser, named(c.ChooseCards, "Wastes"))
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoiceScry:
				err = g.ResolveScry(c.ID, c.Chooser, c.ScryCards, nil)
			case game.PendingChoicePickTarget:
				// Mortuary Mire: my creature card, if I have one.
				if len(c.PickTargetCards) == 0 {
					t.Fatalf("a target prompt with no card: %+v", c)
				}
				err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]})
			default:
				t.Fatalf("a %q prompt this test does not answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	names := func(z *game.Zone) string {
		var out []string
		for _, c := range z.Cards {
			out = append(out, fmt.Sprintf("%s/%v", c.Name, c.Tapped))
		}
		sort.Strings(out)
		return strings.Join(out, ", ")
	}
	return asked, fmt.Sprintf("life %d | hand %s | battlefield %s | graveyard %s | library %d", me.Life, names(me.Hand), names(g.Battlefield), names(me.Graveyard), me.Library.Size())
}

func uroOrdersAgree(t *testing.T, put string, hand, library []t8572Land, board func(g *game.Game, me *game.Player)) (string, string) {
	t.Helper()
	n, a := t8572Uro(t, game.TriggerOrderAlways, false, put, hand, library, board)
	m, b := t8572Uro(t, game.TriggerOrderAlways, true, put, hand, library, board)
	if n == 0 || m == 0 {
		t.Fatalf("Always ask asked %d and %d times: the orders were not both played", n, m)
	}
	return a, b
}

// The land drops of the deck the four games were played with: each is
// put in with both orders played, which must give the same game, and
// with "when it matters", which must not ask.
func TestUrosOwnPairDoesNotAskWhateverItsPlainLand(t *testing.T) {
	parallelUnlessRace(t)
	// Seven names with the Field itself: its trigger makes a Zombie.
	sevenNames := func(g *game.Game, me *game.Player) {
		for _, n := range []string{"Karoo A", "Karoo B", "Karoo C"} {
			effectstest.PushCatalogPermanent(g, me.ID, n, "Land", "", false)
		}
	}
	for _, c := range []struct {
		land  t8572Land
		board func(g *game.Game, me *game.Player)
		want  string
	}{
		{t8572Land{"Forest", "Basic Land — Forest"}, nil, "Forest/false, Forest/false"},
		{t8572Land{"Breeding Pool", "Land — Forest Island"}, nil, "Breeding Pool/false"},
		{t8572Land{"Hinterland Harbor", "Land"}, nil, "Hinterland Harbor/false"},
		{t8572Land{"Dreamroot Cascade", "Land"}, nil, "Dreamroot Cascade/false"},
		{t8572Land{"Rejuvenating Springs", "Land"}, nil, "Rejuvenating Springs/false"},
		{t8572Land{"Temple of Mystery", "Land"}, nil, "Temple of Mystery/true"},
		{t8572Land{"Simic Growth Chamber", "Land"}, nil, "Simic Growth Chamber/true"},
		{t8572Land{"Path of Ancestry", "Land"}, nil, "Path of Ancestry/true"},
		{t8572Land{"City of Brass", "Land"}, nil, "City of Brass/false"},
		{t8572Land{"Field of the Dead", "Land"}, sevenNames, "Zombie/false"},
	} {
		t.Run(c.land.name, func(t *testing.T) {
			hand := []t8572Land{c.land}
			a, b := uroOrdersAgree(t, c.land.name, hand, nil, c.board)
			if a != b {
				t.Fatalf("the order shows:\n%s\n%s", a, b)
			}
			if !strings.Contains(a, c.want) {
				t.Errorf("want %q on the battlefield, so the land did what the check reads: %s", c.want, a)
			}
			asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, c.land.name, hand, nil, c.board)
			if asked != 0 {
				t.Errorf("Uro's own pair asked %d times", asked)
			}
			if got != a {
				t.Errorf("the unasked game differs:\n%s\n%s", got, a)
			}
		})
	}
}

// Every land of the stock deck those games were played with, which is the
// pool the check reads: one it can't describe would bring the prompt back
// for the whole deck.
func TestEveryLandOfTheSimicRampDeckIsDescribed(t *testing.T) {
	parallelUnlessRace(t)
	lands := 0
	d, ok := decks.Lookup("simic-ramp")
	if !ok {
		t.Fatal("no simic-ramp deck")
	}
	for _, c := range d.Mainboard {
		if c.Basic || !t8572LandNames[c.Name] {
			continue
		}
		lands++
		if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "", nil, []t8572Land{{c.Name, "Land"}}, nil); asked != 0 {
			t.Errorf("%s: Uro's pair asked", c.Name)
		}
	}
	if lands != len(t8572LandNames) {
		t.Errorf("found %d of the deck's %d lands", lands, len(t8572LandNames))
	}
}

var t8572LandNames = map[string]bool{
	"Breeding Pool": true, "Tropical Island": true, "Hinterland Harbor": true, "Yavimaya Coast": true,
	"Dreamroot Cascade": true, "Rejuvenating Springs": true, "Simic Growth Chamber": true, "Temple of Mystery": true,
	"Command Tower": true, "Exotic Orchard": true, "Reflecting Pool": true, "City of Brass": true,
	"Mana Confluence": true, "Path of Ancestry": true, "Misty Rainforest": true, "Verdant Catacombs": true,
	"Polluted Delta": true, "Prismatic Vista": true, "Evolving Wilds": true, "Terramorphic Expanse": true,
	"Fabled Passage": true, "Myriad Landscape": true, "Strip Mine": true, "Flooded Grove": true, "Field of the Dead": true,
}

// Two lands whose entry the order does change. Mortuary Mire's target can
// be Uro only once it has been sacrificed; Rivendell enters untapped only
// while Uro is there. Both must ask, from the hand and from the library
// alike: which of the two it is would tell the table what the hand holds.
func TestUrosPairStillAsksForALandTheOrderChanges(t *testing.T) {
	parallelUnlessRace(t)
	for _, l := range []t8572Land{{"Mortuary Mire", "Land"}, {"Rivendell", "Legendary Land"}} {
		t.Run(l.name, func(t *testing.T) {
			if a, b := uroOrdersAgree(t, l.name, []t8572Land{l}, nil, nil); a == b {
				t.Errorf("both orders gave %s: this land is no example", a)
			}
			if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, l.name, []t8572Land{l}, nil, nil); asked != 1 {
				t.Errorf("in hand: asked %d times, want 1", asked)
			}
			if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "", nil, []t8572Land{l}, nil); asked != 1 {
				t.Errorf("in the library: asked %d times, want 1", asked)
			}
		})
	}
	// High Market could eat Uro before the sacrifice does.
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "", []t8572Land{{"High Market", "Land"}}, nil, nil); asked != 1 {
		t.Errorf("with High Market in the deck: asked %d times, want 1", asked)
	}
}

// The Ring's "your Ring-bearer is legendary" never reaches a permanent as
// it enters, so an opponent's emblem doesn't bring the prompt back (seen in
// a data116 replay). Life and Limb, which makes the land a creature, does.
func TestUrosPairReadsPastTheRingButNotLifeAndLimb(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	for _, c := range []struct {
		name  string
		board func(g *game.Game, me *game.Player)
		want  int
	}{
		{"The Ring", func(g *game.Game, me *game.Player) {
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			opp.Emblems.PushTop(game.Card{InstanceID: uuid.New(), Name: "The Ring", TypeLine: "Emblem", OracleID: game.RingEmblemKey, Owner: opp.ID, Controller: opp.ID})
		}, 0},
		{"Life and Limb", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Life and Limb", "Enchantment", effectstest.OracleByName("Life and Limb"), false)
		}, 1},
	} {
		if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, c.board); asked != c.want {
			t.Errorf("%s: asked %d times, want %d", c.name, asked, c.want)
		}
	}
}

// Beside a reader of what the pair changes: Elemental Bond's draw comes
// before or after the land is picked, and Tatyova sees the land enter.
func TestUrosPairStillAsksBesideAReader(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	for _, c := range [][2]string{{"Elemental Bond", "Enchantment"}, {"Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid"}} {
		asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], effectstest.OracleByName(c[0]), false)
		})
		if asked == 0 {
			t.Errorf("Uro's pair beside %s did not ask", c[0])
		}
	}
}

// Uro that escaped is not sacrificed, so beside Blood Artist, which sees
// a creature die, only the one that did not escape asks.
func TestAnEscapedUrosPairDoesNotAskBesideADeathWatcher(t *testing.T) {
	for _, escaped := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		for _, p := range g.Seats {
			p.TriggerOrder = game.TriggerOrderWhenItMatters
		}
		effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.OracleByName("Blood Artist"), false)
		effectstest.ToMain(t, g)
		uro := effectstest.SeedGraveyardCard(t, g, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", uroOracle)
		g.WithWriteLock(func() {
			for i := range me.Graveyard.Cards {
				if c := &me.Graveyard.Cards[i]; c.InstanceID == uro {
					c.Power, c.Toughness = 6, 6
				}
			}
			if err := g.ReturnFromGraveyardForEffect(uro, game.ZoneBattlefield); err != nil {
				t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
			}
			if !escaped {
				return
			}
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == uro {
					c.Provenance.AltCost = game.AltCostKeyEscape
				}
			}
		})
		if asked := effectstest.SettleUntilOrderPrompt(t, g) != nil; asked == escaped {
			t.Errorf("escaped %v: asked %v", escaped, asked)
		}
		if escaped && !g.Battlefield.Contains(uro) {
			t.Error("the escaped Uro was sacrificed")
		}
	}
}

// t8572Clavileno attacks with Clavileño at home, a Vampire and whatever
// extra adds, and returns the first order prompt with the stack settled.
func t8572Clavileno(t *testing.T, extra func(g *game.Game, me *game.Player), attacker, attackerOracle string) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Clavileño, First of the Blessed", "Legendary Creature — Vampire Cleric", effectstest.OracleByName("Clavileño, First of the Blessed"), false)
	vamp := effectstest.B21Push(g, me.ID, attacker, "Creature — Vampire", attackerOracle, 2, 2)
	if extra != nil {
		extra(g, me)
	}
	effectstest.DeclareAttack(t, g, opp.ID, vamp)
	return g, vamp, t8572SettleTargets(t, g)
}

// t8572SettleTargets is t8341Settle answering a target prompt with its
// first card.
func t8572SettleTargets(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 8; i++ {
		if len(g.PendingChoices) == 0 || g.PendingChoices[0].Kind != game.PendingChoicePickTarget {
			break
		}
		c := g.PendingChoices[0]
		if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]}); err != nil {
			t.Fatalf("target: %v", err)
		}
	}
	return t8341Settle(t, g)
}

func t8572IsDemon(g *game.Game, id uuid.UUID) (demon bool) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				demon = c.HasSubtype("Demon")
			}
		}
	})
	return demon
}

// The issue's batch: Clavileño's grant beside Glass-Cast Heart's Blood
// token. No prompt, and both happened.
func TestClavilenoBesideGlassCastHeartDoesNotAsk(t *testing.T) {
	g, vamp, first := t8572Clavileno(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Glass-Cast Heart", "Artifact", effectstest.OracleByName("Glass-Cast Heart"), false)
	}, "Conclave Blade", "")
	if first != nil {
		t.Fatalf("Clavileño beside Glass-Cast Heart asked: %q", first.TriggerOrderWhy)
	}
	if !t8572IsDemon(g, vamp) {
		t.Error("the attacking Vampire is no Demon")
	}
	if got := effectstest.CountOnBattlefield(g, "Blood", g.Seats[0].ID); got != 1 {
		t.Errorf("%d Blood tokens, want Glass-Cast Heart's one", got)
	}
	// The granted trigger is there: the Vampire dies, and a Demon comes.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(vamp); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	t8341Settle(t, g)
	if got := effectstest.CountOnBattlefield(g, "Vampire Demon", g.Seats[0].ID); got != 1 {
		t.Errorf("%d Vampire Demon tokens after it died, want 1", got)
	}
}

// Beside a trigger that changes the same Vampire (Operations Officer's
// counter on itself, the attacker a Vampire here) the batch still asks.
func TestClavilenoBesideItsTargetsOwnCounterStillAsks(t *testing.T) {
	_, vamp, first := t8572Clavileno(t, nil, "Operations Officer", effectstest.OracleByName("Operations Officer"))
	if vamp == uuid.Nil || first == nil {
		t.Fatal("Clavileño's grant beside its target's own counter did not ask")
	}
}
