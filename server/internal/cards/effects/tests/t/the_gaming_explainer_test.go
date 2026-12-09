package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gamingExplainerOracle = "f541febe-c0bb-4e52-ae6b-b5d436bada1f"
	gamingExplainerSplit  = "452e3f5f-ce17-4682-966b-5cc100210aee" // Bonesplitter
)

func TestTheGamingExplainerRegistered(t *testing.T) {
	effectstest.StdRegisteredFull(t, gamingExplainerOracle, "The Gaming Explainer")
}

// gamingExplainerTable is seat 0 in its main phase with The Gaming
// Explainer at 5 loyalty.
func gamingExplainerTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var pw uuid.UUID
	g.WithWriteLock(func() { pw = effectstest.PushWalkerForTest(g, me.ID, "The Gaming Explainer", gamingExplainerOracle, 5) })
	return g, me, pw
}

// gamingExplainerPlusOne activates the +1, resolves it and names red for
// its two mana.
func gamingExplainerPlusOne(t *testing.T, g *game.Game, me *game.Player, pw uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(me.ID, pw, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceMana)
	if c == nil {
		t.Fatal("no mana pick open after the +1")
	}
	if err := g.ResolveManaChoice(c.ID, me.ID, "R"); err != nil {
		t.Fatalf("naming red: %v", err)
	}
}

// handCardWithReminder puts a sorcery in me's hand whose printing has (or
// has not) reminder text.
func handCardWithReminder(g *game.Game, me *game.Player, name string, reminder bool) uuid.UUID {
	id := effectstest.HandCardFull(me, name, "Sorcery", "{2}", "", nil)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].Printed = &game.PrintedFacts{SetCode: "tst", ReminderText: reminder}
			}
		}
	})
	return id
}

// The +1 draws a card and adds two mana of one colour, which pays for a
// spell with reminder text and not for one without.
func TestTheGamingExplainerPlusOneManaPaysOnlyForReminderText(t *testing.T) {
	g, me, pw := gamingExplainerTable(t)
	plain := handCardWithReminder(g, me, "Plain Sorcery", false)
	reminded := handCardWithReminder(g, me, "Reminded Sorcery", true)
	hand := len(me.Hand.Cards)
	gamingExplainerPlusOne(t, g, me, pw)
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d after drawing a card", got, hand+1)
	}
	if got := effectstest.LoyaltyOf(g, pw); got != 6 {
		t.Errorf("loyalty %d, want 6", got)
	}
	if n := me.ManaPool.CountColor("R"); n != 2 {
		t.Fatalf("pool has %d {R}, want 2", n)
	}
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a spell without reminder text cannot be paid with this mana")
	}
	if err := g.CastSpell(me.ID, reminded, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a spell with reminder text: %v", err)
	}
}

// The mana pays for an activated ability whose own printed line has
// reminder text (Equip with its explanation) and not for one whose line
// has none.
func TestTheGamingExplainerManaPaysAbilitiesWithReminderText(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		ok   bool
	}{
		{"with reminder text", "Equipped creature gets +2/+0.\nEquip {1} ({1}: Attach to target creature you control. Equip only as a sorcery.)", true},
		{"without reminder text", "Equipped creature gets +2/+0.\nEquip {1}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
				gamingExplainerSplit: {Name: "Bonesplitter", Text: tc.text, Keywords: []string{"Equip"}},
			})
			g, me, pw := gamingExplainerTable(t)
			split := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", "Artifact — Equipment", gamingExplainerSplit, false)
			bear := effectstest.FreeSpellPermanent(g, me.ID, "Bear", "Creature — Bear")
			gamingExplainerPlusOne(t, g, me, pw)
			err := g.ActivateCatalogAbility(me.ID, split, 0, game.ActivateAbilityParams{Strict: true,
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
			if tc.ok && err != nil {
				t.Fatalf("equip paid with the Explainer's mana: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("an ability without reminder text cannot be paid with this mana")
			}
		})
	}
}

// The −3 returns, for each player, up to one nonland permanent without
// reminder text; a permanent with reminder text is not a legal target.
func TestTheGamingExplainerMinusThreeBouncesPermanentsWithoutReminderText(t *testing.T) {
	g, me, pw := gamingExplainerTable(t)
	opp := g.Seats[1]
	mine := effectstest.FreeSpellPermanent(g, me.ID, "My Bear", "Creature — Bear")
	theirs := effectstest.FreeSpellPermanent(g, opp.ID, "Their Bear", "Creature — Bear")
	marked := effectstest.FreeSpellPermanent(g, opp.ID, "Reminded Bear", "Creature — Bear")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == marked {
				g.Battlefield.Cards[i].Printed = &game.PrintedFacts{SetCode: "tst", ReminderText: true}
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, pw, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: marked, Slot: 1}}}); err == nil {
		t.Fatal("a permanent with reminder text is not a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, pw, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mine, Slot: 0}, {Kind: game.TargetCard, ID: theirs, Slot: 1}}}); err != nil {
		t.Fatalf("−3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, mine); ok {
		t.Error("my permanent should be returned to my hand")
	}
	if _, ok := effectstest.BattlefieldCard(g, theirs); ok {
		t.Error("their permanent should be returned to their hand")
	}
	if _, ok := effectstest.BattlefieldCard(g, marked); !ok {
		t.Error("the untargeted permanent stays")
	}
	if got := effectstest.LoyaltyOf(g, pw); got != 2 {
		t.Errorf("loyalty %d, want 2", got)
	}
}

// The −7 exiles the top seven and offers free casts of the spells among
// them that have reminder text only.
func TestTheGamingExplainerMinusSevenCastsOnlySpellsWithReminderText(t *testing.T) {
	g, me, _ := gamingExplainerTable(t)
	var pw uuid.UUID
	g.WithWriteLock(func() { pw = effectstest.PushWalkerForTest(g, me.ID, "The Gaming Explainer", gamingExplainerOracle, 7) })
	var reminded, plain uuid.UUID
	g.WithWriteLock(func() {
		for i := 0; i < 5; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
		}
		plain = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: plain, Name: "Plain Sorcery", TypeLine: "Sorcery", ManaCost: "{5}", Owner: me.ID, Controller: me.ID,
			Printed: &game.PrintedFacts{SetCode: "tst"}})
		reminded = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: reminded, Name: "Reminded Sorcery", TypeLine: "Sorcery", ManaCost: "{5}", Owner: me.ID, Controller: me.ID,
			Printed: &game.PrintedFacts{SetCode: "tst", ReminderText: true}})
	})
	if err := g.ActivateCatalogAbility(me.ID, pw, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−7: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Error("a spell without reminder text is not offered")
	}
	if err := g.CastSpell(me.ID, reminded, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("a spell with reminder text, free: %v", err)
	}
}
