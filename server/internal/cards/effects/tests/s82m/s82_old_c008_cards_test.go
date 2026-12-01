package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	c008Reflection = "362b7838-3b70-4a00-8c26-1c8b8a3b6acf"
	c008Angel      = "275f70e9-a5b8-4eeb-935d-8f4cffc3293b"
	c008Skin       = "c4dee5fe-36f0-4155-9437-2c0504feba2c"
	c008Reckless   = "45bee121-0beb-4901-9473-20e4704ba6dc"
	c008Savage     = "5268518e-7631-4149-8eea-c2475b9b14df"
	c008Living     = "206f7eaf-1e0b-48ea-9c40-38902e109e4f"
	c008Far        = "2ef797ef-c05f-4309-85c7-1bd151dac3fa"
	c008Hunting    = "e9bc324e-c200-45ef-8b9b-52a61d0f7374"
	c008Dragon     = "3535daf2-7dce-4fda-92ce-ad2a1ee95197"
)

func TestC008CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		c008Reflection: "Dawn's Reflection", c008Angel: "Pristine Angel", c008Skin: "Skinthinner",
		c008Reckless: "Reckless Charge", c008Savage: "Savage Twister", c008Living: "Living Twister",
		c008Far: "Far Wanderings", c008Hunting: "Hunting Wilds", c008Dragon: "Dragon Breath",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s (%s) is not registered", name, oracle)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestC008DawnsReflectionAddsTwoManaOfAnyColorsWhenTheEnchantedLandTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	forest := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	other := effectstest.B31Push(g, me.ID, "Island", "Basic Land — Island", "", "", 0, 0)
	effectstest.PushAuraOnLand(t, g, me.ID, "Dawn's Reflection", c008Reflection, forest)
	effectstest.TapForMana(t, g, me.ID, other)
	if got := len(effectstest.PoolColors(me)); got != 1 {
		t.Errorf("an unenchanted land gave %d mana, want 1", got)
	}
	effectstest.TapForMana(t, g, me.ID, forest)
	for i := 0; i < 2; i++ {
		pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
		if pick == nil {
			t.Fatalf("mana pick %d missing", i+1)
		}
		if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
			t.Fatalf("ResolveManaChoice: %v", err)
		}
	}
	if got := effectstest.SortedPool(me); len(got) != 4 || got[0] != "G" || got[1] != "R" || got[2] != "R" || got[3] != "U" {
		t.Errorf("pool = %v, want the Island's {U}, the Forest's {G} and two chosen {R}", got)
	}
}

func TestC008PristineAngelHasProtectionOnlyWhileUntappedAndMayUntapOnACast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	angel := effectstest.B12Push(g, me.ID, "Pristine Angel", "Creature — Angel", c008Angel, 4, 4)
	for _, kw := range []string{"flying", "protection from artifacts", "protection from white", "protection from blue",
		"protection from black", "protection from red", "protection from green"} {
		if !effectstest.HasKeywordOf(g, angel, kw) {
			t.Errorf("an untapped Angel lacks %q", kw)
		}
	}
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(angel) })
	if effectstest.HasKeywordOf(g, angel, "protection from red") || effectstest.HasKeywordOf(g, angel, "protection from artifacts") {
		t.Error("a tapped Angel still has protection")
	}
	if !effectstest.HasKeywordOf(g, angel, "flying") {
		t.Error("a tapped Angel lost flying")
	}
	spell := effectstest.DstHand(me, "Any Spell", "Sorcery", "", "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PermanentTapped(g, angel) {
		t.Error("the Angel stayed tapped after the cast trigger")
	}
	if !effectstest.HasKeywordOf(g, angel, "protection from red") {
		t.Error("the untapped Angel lacks protection again")
	}
}

func TestC008SkinthinnerDestroysANonblackCreatureWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ogre", 4, 4)
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Zombie", TypeLine: "Creature — Zombie",
		Power: 1, Toughness: 1, Colors: []string{"B"}, Owner: opp.ID, Controller: opp.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Skinthinner", TypeLine: "Creature — Zombie", OracleID: c008Skin, Power: 2, Toughness: 1, Colors: []string{"B"}, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph"}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("B", "B", "C", "C", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil && effectstest.HasID(p.PickTargetCards, black) {
		t.Error("a black creature was offered as the target")
	}
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, victim) {
		t.Error("the nonblack creature survived")
	}
	if !effects.OnBattlefield(g, black) {
		t.Error("the black creature was destroyed")
	}
}

func TestC008RecklessChargePumpsAndGivesHasteThenFlashesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Reckless Charge", "Sorcery", c008Reckless, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 5 {
		t.Errorf("power %d, want 5", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "haste") {
		t.Error("no haste")
	}
	charge := effectstest.SeedGraveyardCard(t, g, "Reckless Charge", "Sorcery", c008Reckless)
	effectstest.OdyB1Flashback(t, g, charge, "{2}{R}", effectstest.CardTarget(bear)...)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 8 {
		t.Errorf("power %d after the flashback, want 8", p)
	}
}

func TestC008SavageTwisterDealsXToEveryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 3, 3)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ogre", 5, 5)
	effectstest.FloatMana(t, g, me, "{R}{G}{C}{C}{C}")
	if err := effectstest.CastX(t, g, "Savage Twister", "Sorcery", c008Savage, 3, nil); err != nil {
		t.Fatalf("CastX: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, small) || effects.OnBattlefield(g, theirs) {
		t.Error("a creature with toughness 3 or less survived 3 damage")
	}
	if !effects.OnBattlefield(g, big) {
		t.Error("the 5/5 died")
	}
	if me.Life != 40 || opp.Life != 40 {
		t.Errorf("a player lost life (%d, %d): it hits creatures only", me.Life, opp.Life)
	}
}

func TestC008LivingTwisterDiscardsALandForTwoDamageAndBouncesATappedLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tw := effectstest.B12Push(g, me.ID, "Living Twister", "Creature — Elemental", c008Living, 2, 5)
	land := effectstest.HandCardFull(me, "Forest", "Basic Land — Forest", "", "", nil)
	spell := effectstest.HandSpell(me, "Spell", "Sorcery", "")
	effectstest.FloatMana(t, g, me, "{C}{R}")
	if err := g.ActivateCatalogAbility(me.ID, tw, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{spell}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err == nil {
		t.Fatal("discarded a nonland card")
	}
	before := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, tw, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{land}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-2 {
		t.Errorf("life %d, want %d", opp.Life, before-2)
	}
	untapped := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	tapped := effectstest.B12Permanent(g, me.ID, "Mountain", "Basic Land — Mountain")
	effectstest.TapCard(g, tapped)
	effectstest.FloatMana(t, g, me, "{G}")
	effectstest.P7Activate(t, g, me, tw, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID); c != nil {
		if effectstest.HasID(c.ChooseCards, untapped) {
			t.Error("an untapped land was offered")
		}
		if err := g.ResolveOwnPermanents(c.ID, me.ID, []uuid.UUID{tapped}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(tapped) || !effects.OnBattlefield(g, untapped) {
		t.Error("the tapped land did not return to hand (or the untapped one did)")
	}
}

func TestC008FarWanderingsFetchesOneBasicOrThreeWithThreshold(t *testing.T) {
	for _, tc := range []struct{ graveyard, want int }{{6, 1}, {7, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		var f []uuid.UUID
		for i := 0; i < 4; i++ {
			id := uuid.New()
			me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
			f = append(f, id)
		}
		for i := 0; i < tc.graveyard; i++ {
			me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spent", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		}
		effectstest.CastCatalogSpell(t, g, "Far Wanderings", "Sorcery", c008Far, nil)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.SearchChoiceFor(g, me.ID)
		if c == nil {
			t.Fatal("no search prompt")
		}
		effectstest.BeginSearchIfAsked(t, g, c)
		if err := g.ResolveSearchLibrary(c.ID, me.ID, f[:tc.want+1]); err == nil {
			t.Errorf("graveyard %d: %d lands were accepted", tc.graveyard, tc.want+1)
		}
		if err := g.ResolveSearchLibrary(c.ID, me.ID, f[:tc.want]); err != nil {
			t.Fatalf("graveyard %d: %d basics refused: %v", tc.graveyard, tc.want, err)
		}
		for _, id := range f[:tc.want] {
			if !g.Battlefield.Contains(id) || !effectstest.PermanentTapped(g, id) {
				t.Errorf("graveyard %d: a fetched Forest is not on the battlefield tapped", tc.graveyard)
			}
		}
	}
}

func TestC008HuntingWildsFetchesTwoForestsAndKickedMakesThemHasteCreatures(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		var f []uuid.UUID
		for i := 0; i < 2; i++ {
			id := uuid.New()
			me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
			f = append(f, id)
		}
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Hunting Wilds", TypeLine: "Sorcery", OracleID: c008Hunting, ManaCost: "{3}{G}", Owner: me.ID, Controller: me.ID})
		pool := "{C}{C}{C}{G}"
		params := game.CastSpellParams{}
		if kicked {
			pool = "{C}{C}{C}{G}{C}{C}{C}{G}"
			params.OptionalCosts = []int{0}
		}
		effectstest.FloatMana(t, g, me, pool)
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatalf("CastSpell (kicked=%v): %v", kicked, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.SearchChoiceFor(g, me.ID)
		if c == nil {
			t.Fatal("no search prompt")
		}
		effectstest.BeginSearchIfAsked(t, g, c)
		if err := g.ResolveSearchLibrary(c.ID, me.ID, f); err != nil {
			t.Fatalf("two Forests refused: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, fid := range f {
			if !g.Battlefield.Contains(fid) {
				t.Fatalf("kicked=%v: a Forest did not enter", kicked)
			}
			isCreature := effectstest.LayeredCard(t, g, fid).IsCreature()
			tapped := effectstest.PermanentTapped(g, fid)
			if kicked && (!isCreature || tapped) {
				t.Errorf("kicked: a Forest is a creature=%v tapped=%v, want an untapped creature", isCreature, tapped)
			}
			if !kicked && (isCreature || !tapped) {
				t.Errorf("unkicked: a Forest is a creature=%v tapped=%v, want a tapped plain land", isCreature, tapped)
			}
			if kicked {
				if p, tough := effectstest.EffectivePTOf(t, g, fid); p != 3 || tough != 3 {
					t.Errorf("a kicked Forest is %d/%d, want 3/3", p, tough)
				}
				if !effectstest.HasKeywordOf(g, fid, "haste") {
					t.Error("a kicked Forest lacks haste")
				}
				if cols := effectstest.EffectiveColors(t, g, fid); len(cols) != 1 || cols[0] != "G" || !effectstest.LayeredCard(t, g, fid).IsLand() {
					t.Errorf("a kicked Forest has colours %v, want green, and must still be a land", cols)
				}
			}
		}
	}
}

func TestC008DragonBreathGivesHasteFirebreathesAndReturnsForAnyBigCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.AuraCast(t, g, "Dragon Breath", c008Dragon, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOf(g, bear, "haste") {
		t.Fatal("the enchanted creature lacks haste")
	}
	effectstest.FloatMana(t, g, me, "{R}")
	effectstest.P7Activate(t, g, me, aura, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 3 {
		t.Errorf("power %d, want 3", p)
	}

	// In the graveyard: a big creature entering under ANY player's control brings it back.
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: dragon, Name: "Dragon Breath", TypeLine: effectstest.AuraTypeLine, OracleID: c008Dragon, Owner: me.ID, Controller: me.ID})
	small := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Five Drop", TypeLine: "Creature — Giant",
		ManaCost: "{4}{R}", Power: 5, Toughness: 5, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: small, Actor: opp.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dragon) {
		t.Fatal("a mana value 5 creature brought it back")
	}
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Six Drop", TypeLine: "Creature — Giant",
		ManaCost: "{5}{R}", Power: 6, Toughness: 6, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: big, Actor: opp.ID}) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dragon) {
		t.Fatal("Dragon Breath did not return")
	}
	if host := effectstest.AttachmentHostOf(t, g, dragon); host.Kind != game.TargetCard || host.ID != big {
		t.Errorf("attached to %+v, want the big creature", host)
	}
}
