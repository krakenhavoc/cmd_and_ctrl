package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f229_vanguards_test.go — the MTGO Vanguard avatars of batch f229
// (S82 GAP7 #6479, seam S7-20, ADR 0232), each played from its real catalog
// entry while it sits in its owner's command zone (CR 902.7).

const (
	f229Maro       = "116ef292-7d5e-4b67-b8a2-fcec92d3d4e3"
	f229Master     = "f6e87b33-499a-4396-9935-6a9fc94dcb45"
	f229Mayael     = "9d16007e-c119-43f9-bdb8-4ea3adf7b135"
	f229Mirri      = "85c35371-a607-47fb-be61-446fb497dc88"
	f229Mirror     = "a3b19bb9-57a4-4e5f-84b6-0d4d4707871e"
	f229Morinfen   = "a3406efc-9926-44df-ac29-e91f1ff42e90"
	f229Redcap     = "7e93a3f3-ee5e-4ff0-bd52-90639d8e2811"
	f229Necro      = "635a872f-50ca-4e9b-841d-21d844058270"
	f229Nekrataal  = "61ec9b93-8c0c-4d8b-9fc1-f5205965a3b7"
	f229Hangarback = "dde55256-5259-44e7-a267-fca45a7f0d04"
)

func TestF229VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f229Maro: "Maro Avatar", f229Master: "Master of the Wild Hunt Avatar", f229Mayael: "Mayael the Anima Avatar",
		f229Mirri: "Mirri the Cursed Avatar", f229Mirror: "Mirror Entity Avatar", f229Morinfen: "Morinfen Avatar",
		f229Redcap: "Murderous Redcap Avatar", f229Necro: "Necropotence Avatar", f229Nekrataal: "Nekrataal Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f229Settle answers every prompt of me with the first sensible answer (a
// target pick with `pick`, a "yes", an order) and passes priority until the
// stack is empty.
func f229Settle(t *testing.T, g *game.Game, who uuid.UUID, pick game.TargetRef, yes bool) {
	t.Helper()
	for i := 0; i < 24; i++ {
		acted := false
		for _, c := range g.PendingChoices {
			if c == nil || c.Chooser != who {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceConfirm:
				if err := g.ResolveConfirm(c.ID, who, yes); err != nil {
					t.Fatalf("ResolveConfirm: %v", err)
				}
				acted = true
			case game.PendingChoiceTriggerPrompt:
				if err := g.ResolveTriggerPrompt(c.ID, who, yes); err != nil {
					t.Fatalf("ResolveTriggerPrompt: %v", err)
				}
				acted = true
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, who, pick); err != nil {
					t.Fatalf("ResolvePickTarget: %v", err)
				}
				acted = true
			case game.PendingChoiceTriggerOrder:
				if err := g.ResolveTriggerOrder(c.ID, who, append([]uuid.UUID(nil), c.TriggerOrderIDs...)); err != nil {
					t.Fatalf("ResolveTriggerOrder: %v", err)
				}
				acted = true
			}
			if acted {
				break
			}
		}
		if acted {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack did not settle")
}

// f229ToStep walks the turn cursor to the named step of the seat's turn. A
// trigger waiting on a prompt makes the step that began it report an
// unanswered prompt; that is where this stops.
func f229ToStep(t *testing.T, g *game.Game, seat int, step game.Step) {
	t.Helper()
	for i := 0; i < 400; i++ {
		_, err := g.AdvanceStep()
		if g.Turn.Step == step && g.Turn.ActiveSeat == seat {
			return
		}
		if err != nil && g.Turn.ActiveSeat == seat && len(g.PendingChoices) > 0 {
			return
		}
		if err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	t.Fatalf("never reached step %v of seat %d", step, seat)
}

// "Tap an untapped creature you control, Discard a card: Target creature you
// control gets +X/+X until end of turn, where X is the number of cards in
// your hand."
func TestF229MaroAvatarPumpsByTheCardsLeftInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f229Maro, 2, -7)
	tapper := effectstest.B12Creature(g, me.ID, "Tapper", "Creature — Bear", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hand := me.Hand.Size()
	if hand < 2 {
		t.Fatalf("hand of %d", hand)
	}
	discard := me.Hand.Cards[0].InstanceID
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{
		Strict: true, TapIDs: []uuid.UUID{tapper}, DiscardIDs: []uuid.UUID{discard},
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	x := hand - 1
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 2+x || tough != 2+x {
		t.Errorf("the Bear is %d/%d, want %d/%d", p, tough, 2+x, 2+x)
	}
	if c := effectstest.FindCardAnywhere(t, g, tapper); !c.Tapped {
		t.Errorf("the creature was not tapped")
	}
}

// "{2}{G}: Create a green creature token that's a 2/2 Wolf, a 2/3 Antelope
// with forestwalk, a 3/2 Cat with shroud, or a 4/4 Rhino with trample,
// chosen at random."
func TestF229MasterOfTheWildHuntAvatarMakesOneOfFourTokens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f229Master, 1, 3)
	want := map[string][2]int{"Wolf": {2, 2}, "Antelope": {2, 3}, "Cat": {3, 2}, "Rhino": {4, 4}}
	seen := map[string]bool{}
	for i := 0; i < 24; i++ {
		effectstest.B06AddMana(me, "G", "G", "G")
		before := len(g.Battlefield.Cards)
		effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.Battlefield.Cards) != before+1 {
			t.Fatalf("activation %d made %d tokens", i, len(g.Battlefield.Cards)-before)
		}
		tok := g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
		pt, ok := want[tok.Name]
		if !ok || tok.Power != pt[0] || tok.Toughness != pt[1] || tok.Controller != me.ID {
			t.Fatalf("token %q %d/%d under %v", tok.Name, tok.Power, tok.Toughness, tok.Controller)
		}
		seen[tok.Name] = true
	}
	if len(seen) < 3 {
		t.Errorf("only %d of the four kinds turned up in 24 tries: %v", len(seen), seen)
	}
}

// "At the beginning of your upkeep, reveal the top card of your library. If
// it's a creature card with power 5 or greater, put it into your hand.
// Otherwise, you may put it on the bottom of your library."
func TestF229MayaelAvatarTakesABigCreatureAndMayBottomTheRest(t *testing.T) {
	for _, tc := range []struct {
		name         string
		power        int
		typ          string
		yes          bool
		wantHand     bool
		wantOnBottom bool
	}{
		{"a power 5 creature goes to hand", 5, "Creature — Giant", true, true, false},
		{"a power 4 creature may go to the bottom", 4, "Creature — Bear", true, false, true},
		{"a land stays on top when declined", 0, "Basic Land", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.GiveVanguard(t, g, me, f229Mayael, 1, 5)
			effectstest.CeSeedLibrary(g, me.ID, 5)
			top := uuid.New()
			g.WithWriteLock(func() {
				me.Library.PushTop(game.Card{InstanceID: top, Name: "Top", TypeLine: tc.typ, Power: tc.power, Toughness: tc.power, Owner: me.ID, Controller: me.ID})
			})
			f229ToStep(t, g, 0, game.StepUpkeep)
			f229Settle(t, g, me.ID, game.TargetRef{}, tc.yes)
			inHand := false
			for _, c := range me.Hand.Cards {
				if c.InstanceID == top {
					inHand = true
				}
			}
			if inHand != tc.wantHand {
				t.Errorf("in hand = %v, want %v", inHand, tc.wantHand)
			}
			onBottom := me.Library.Cards[0].InstanceID == top
			if onBottom != tc.wantOnBottom {
				t.Errorf("on the bottom = %v, want %v", onBottom, tc.wantOnBottom)
			}
		})
	}
}

// "Creatures you control have '{T}: Another target creature gets -1/-1 until
// end of turn. Put a +1/+1 counter on this creature.'"
func TestF229MirriAvatarGivesYourCreaturesATapShrink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f229Mirri, -2, -3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 3, 3)
	effectstest.AdvanceToMain(t, g)
	idx, _ := effectstest.GrantedActivatedIndex(t, g, mine)
	if idx < 0 {
		t.Fatal("my creature has no granted ability")
	}
	if tidx, _ := effectstest.GrantedActivatedIndex(t, g, theirs); tidx >= 0 {
		t.Fatal("an opponent's creature has the granted ability")
	}
	effectstest.B16Activate(t, g, me.ID, mine, idx, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("their creature is %d/%d, want 2/2", p, tough)
	}
	if n := effectstest.CounterCountOf(t, g, mine, game.CounterPlusOne); n != 1 {
		t.Errorf("my creature has %d +1/+1 counters, want 1", n)
	}
	if c := effectstest.FindCardAnywhere(t, g, mine); !c.Tapped {
		t.Errorf("the creature did not tap")
	}
}

// "{X}: Choose a creature type. Until end of turn, creatures you control of
// the chosen type have base power and toughness X/X and gain all creature
// types."
func TestF229MirrorEntityAvatarMakesTheChosenTypeXByX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f229Mirror, 1, -2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.B06AddMana(me, "U", "U", "U", "U")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 4})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Bear")
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 4/4", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, elf); p != 1 || tough != 1 {
		t.Errorf("the Elf is %d/%d, want 1/1", p, tough)
	}
}

// "At the beginning of your upkeep, you lose 1 life for each permanent you
// control."
func TestF229MorinfenAvatarCostsALifePerPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f229Morinfen, 0, 30)
	for i := 0; i < 3; i++ {
		effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	}
	effectstest.B12Creature(g, g.Seats[1].ID, "Theirs", "Creature — Bear", 1, 1)
	life := me.Life
	f229ToStep(t, g, 0, game.StepUpkeep)
	f229Settle(t, g, me.ID, game.TargetRef{}, true)
	if me.Life != life-3 {
		t.Errorf("life %d, want %d", me.Life, life-3)
	}
}

// "Whenever a creature you control enters with a counter on it, you may have
// it deal damage equal to its power to any target."
func TestF229MurderousRedcapAvatarShootsForACreatureThatEntersWithACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f229Redcap, 0, -2)
	effectstest.AdvanceToMain(t, g)
	walker := game.Card{Name: "Hangarback Walker", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}", OracleID: f229Hangarback, Power: 0, Toughness: 0}
	if err := effectstest.SocB19CastWithPool(g, me, walker, "G", 4, game.CastSpellParams{XValue: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	life := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	f229Settle(t, g, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, true)
	if opp.Life != life-2 {
		t.Errorf("opponent at %d, want %d (a Walker with two counters is 2/2)", opp.Life, life-2)
	}
	// A creature that enters with no counter does not trigger it.
	life = opp.Life
	bear := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	if err := effectstest.SocB19CastWithPool(g, me, bear, "G", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || opp.Life != life {
		t.Errorf("a creature with no counter triggered the vanguard")
	}
}

// "Creature spells you cast cost {B} less to cast. This effect reduces only
// the amount of colored mana you pay."
func TestF229NekrataalAvatarReducesOnlyTheBlackOfACreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f229Nekrataal, -1, -4)
	effectstest.AdvanceToMain(t, g)
	giant := func() game.Card {
		return game.Card{Name: "Dark Giant", TypeLine: "Creature — Giant", ManaCost: "{2}{B}", Colors: []string{"B"}, Power: 3, Toughness: 3}
	}
	if err := effectstest.SocB19CastWithPool(g, me, giant(), "R", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("a {2}{B} creature spell for {2}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The generic part is not reduced: {1}{B} cannot be paid with {B}... {1} alone.
	cheap := game.Card{Name: "Dark Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 2, Toughness: 2}
	if err := effectstest.SocB19CastWithPool(g, me, cheap, "R", 0, game.CastSpellParams{}); err == nil {
		t.Errorf("a {1}{B} creature spell was free")
	}
	// An instant is not a creature spell.
	bolt := game.Card{Name: "Dark Ritual Bolt", TypeLine: "Instant", ManaCost: "{B}", Colors: []string{"B"}}
	if err := effectstest.SocB19CastWithPool(g, me, bolt, "R", 0, game.CastSpellParams{}); err == nil {
		t.Errorf("a {B} instant was free")
	}
}

// "Skip your draw step. At the beginning of your end step, if it's not the
// first turn of the game, put a death counter on Necropotence Avatar. You
// draw X cards and you lose X life, where X is the number of death counters
// on it."
func TestF229NecropotenceAvatarGrowsItsDrawEveryTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f229Necro, 0, 4)
	effectstest.CeSeedLibrary(g, me.ID, 20)
	// The first turn of the game: no counter, no draw.
	hand, life := me.Hand.Size(), me.Life
	f229ToStep(t, g, 0, game.StepEnd)
	f229Settle(t, g, me.ID, game.TargetRef{}, true)
	if got := g.VanguardCountersForEffect(v, "death"); got != 0 || me.Hand.Size() != hand || me.Life != life {
		t.Fatalf("the first turn's end step: %d counters, hand %d->%d, life %d->%d", got, hand, me.Hand.Size(), life, me.Life)
	}
	// Seat 0's second turn: one counter, one card, one life.
	f229ToStep(t, g, 0, game.StepEnd)
	f229Settle(t, g, me.ID, game.TargetRef{}, true)
	if got := g.VanguardCountersForEffect(v, "death"); got != 1 {
		t.Fatalf("death counters %d, want 1", got)
	}
	if me.Hand.Size() != hand+1 || me.Life != life-1 {
		t.Errorf("hand %d (from %d), life %d (from %d): want one card and one life", me.Hand.Size(), hand, me.Life, life)
	}
}
