package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_06_mana_dice_test.go — S8-06 (#6479): mana abilities that roll a
// die or flip a coin (game/mana_random.go), and the g016 cards.

const (
	s806Jack     = "86c3c5b5-fdc0-4562-ba7b-be84f6b027b6"
	s806Screw    = "fc1b9c05-6ec0-4d00-9fa4-01d7d2976585"
	s806Majig    = "cfbd861c-6903-4de0-af9a-00d8a3bc3f3c"
	s806JackName = "Jack-in-the-Mox"
)

func TestSeam8_06CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s806Jack:  s806JackName,
		s806Screw: "Mana Screw",
		s806Majig: "Everythingamajig",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func s806Pool(g *game.Game, p *game.Player) map[string]int {
	out := map[string]int{}
	g.WithWriteLock(func() {
		for _, c := range []string{"W", "U", "B", "R", "G", "C"} {
			if n := p.ManaPool.CountColor(c); n > 0 {
				out[c] = n
			}
		}
	})
	return out
}

// Jack-in-the-Mox: one d6, settled at once; 2–6 add their colour, 1
// sacrifices it and costs 5 life. Many activations cover every face.
func TestJackInTheMoxRollsAndHasTheIndicatedEffect(t *testing.T) {
	want := map[int]string{2: "W", 3: "U", 4: "B", 5: "R", 6: "G"}
	seen := map[int]bool{}
	for i := 0; i < 200 && len(seen) < 6; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		g.SetRNGKeyForTest([32]byte{byte(i) + 1, 7, 1})
		jack := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: s806JackName, TypeLine: "Artifact", OracleID: s806Jack, Owner: me.ID, Controller: me.ID,
		})
		life := me.Life
		from := len(g.Events)
		if err := g.ActivateManaAbility(me.ID, jack, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		rolls := effectstest.S5682Rolls(t, g, from, me.ID, jack, 6)
		if len(rolls) != 1 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		if len(g.PendingChoices) > 0 {
			t.Fatalf("the mana ability left a question: %+v", g.PendingChoices[0])
		}
		r := rolls[0]
		seen[r] = true
		pool := s806Pool(g, me)
		if r == 1 {
			if g.Battlefield.Contains(jack) || me.Life != life-5 || len(pool) != 0 {
				t.Fatalf("a 1: on the battlefield %v, life %d (was %d), pool %v", g.Battlefield.Contains(jack), me.Life, life, pool)
			}
			continue
		}
		if len(pool) != 1 || pool[want[r]] != 1 || me.Life != life || !g.Battlefield.Contains(jack) {
			t.Fatalf("a %d: pool %v, life %d, want one %s", r, pool, me.Life, want[r])
		}
	}
	if len(seen) < 6 {
		t.Logf("faces seen: %v", seen)
	}
}

// The die is a replaceable roll, settled: with Squid Fire Knight's shield
// on the activator two dice are rolled, nobody is asked, and the die the
// shield added is the one ignored.
func TestJackInTheMoxRollIsSettledUnderAShield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	jack := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: s806JackName, TypeLine: "Artifact", OracleID: s806Jack, Owner: me.ID, Controller: me.ID,
	})
	var ok bool
	g.WithWriteLock(func() { ok = g.RollExtraDieNextTimeForEffect(uuid.New(), opp.ID, me.ID, "Squid Fire Knight") })
	if !ok {
		t.Fatal("no shield")
	}
	from := len(g.Events)
	if err := g.ActivateManaAbility(me.ID, jack, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if c := effectstest.SfkPrompt(g, "dice/ignore-roll"); c != nil {
		t.Fatal("the mana ability's roll asked a question")
	}
	if rolls := effectstest.S5682Rolls(t, g, from, me.ID, jack, 6); len(rolls) != 1 {
		t.Fatalf("announced %v, want the one kept die", rolls)
	}
}

// The auto-tapper never plans a die or a coin.
func TestJackInTheMoxIsNotPlannedByTheAutoTapper(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: s806JackName, TypeLine: "Artifact", OracleID: s806Jack, Owner: me.ID, Controller: me.ID,
	})
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spell", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a {1} spell was paid with Jack-in-the-Mox's die")
	}
}

func s806CoinPrompt(g *game.Game) *game.PendingChoice {
	return effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
}

// Mana Screw: {1}, then the coin is called; a won flip adds {C}{C}, a lost
// one nothing. The open call is a restore point.
func TestManaScrewCallsACoinAndAddsTwoOnAWin(t *testing.T) {
	wins, losses := 0, 0
	for i := 0; i < effectstest.D5681Keys && (wins == 0 || losses == 0); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		g.SetRNGKeyForTest(effectstest.D5681SearchKey(i))
		screw := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Mana Screw", TypeLine: "Artifact", OracleID: s806Screw, Owner: me.ID, Controller: me.ID,
		})
		g.WithWriteLock(func() { me.ManaPool.AddMana(game.ManaToken{Color: "R"}) })
		if err := g.ActivateManaAbility(me.ID, screw, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if p := s806Pool(g, me); len(p) != 0 {
			t.Fatalf("pool %v before the call, want the {1} paid and nothing added", p)
		}
		c := s806CoinPrompt(g)
		if c == nil || c.Chooser != me.ID {
			t.Fatalf("no coin call for the activator: %+v", c)
		}
		restored := effectstest.RestoreRoundTrip(t, g, true)
		rc := s806CoinPrompt(restored)
		if rc == nil {
			t.Fatal("the call did not survive a restore")
		}
		if err := restored.ResolveCoinCall(rc.ID, me.ID, "heads"); err != nil {
			t.Fatalf("call: %v", err)
		}
		var won bool
		restored.WithWriteLock(func() {
			for _, ev := range restored.Events {
				if ev.Kind == game.EventFlipCoin && ev.Source == screw {
					won = ev.Won
				}
			}
		})
		rme := restored.Seats[restored.Turn.ActiveSeat]
		pool := s806Pool(restored, rme)
		if won {
			wins++
			if pool["C"] != 2 || len(pool) != 1 {
				t.Fatalf("a won flip: pool %v, want {C}{C}", pool)
			}
		} else {
			losses++
			if len(pool) != 0 {
				t.Fatalf("a lost flip: pool %v, want nothing", pool)
			}
		}
	}
	if wins == 0 || losses == 0 {
		t.Logf("wins %d losses %d", wins, losses)
	}
}

// "Activate only as an instant": not while a spell is being paid for.
func TestManaScrewIsNotActivatableWithoutPriority(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	screw := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Mana Screw", TypeLine: "Artifact", OracleID: s806Screw, Owner: opp.ID, Controller: opp.ID,
	})
	g.WithWriteLock(func() { opp.ManaPool.AddMana(game.ManaToken{Color: "R"}) })
	_ = me
	if err := g.ActivateManaAbility(opp.ID, screw, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("activated without priority")
	}
}

// Everythingamajig: the coin, the discard during your turn, and the X/X.
func TestEverythingamajigAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	majig := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Everythingamajig", TypeLine: "Artifact", OracleID: s806Majig, Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() { me.ManaPool.AddMana(game.ManaToken{Color: "R"}) })
	if err := g.ActivateManaAbility(me.ID, majig, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate the coin: %v", err)
	}
	c := s806CoinPrompt(g)
	if c == nil {
		t.Fatal("no coin call")
	}
	if err := g.ResolveCoinCall(c.ID, me.ID, "tails"); err != nil {
		t.Fatalf("call: %v", err)
	}
	// {X} with X = 3.
	g.WithWriteLock(func() {
		for range 3 {
			me.ManaPool.AddMana(game.ManaToken{Color: "R"})
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, majig, 1, game.ActivateAbilityParams{XValue: 3, Strict: true}); err != nil {
		t.Fatalf("activate {X}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	m := effectstest.CardByID(g, majig)
	if !m.IsCreature() || m.CurrentPower() != 3 || m.CurrentToughness() != 3 || !m.HasSubtype("Construct") {
		t.Fatalf("after {X}=3: creature %v, %d/%d, Construct %v", m.IsCreature(), m.CurrentPower(), m.CurrentToughness(), m.HasSubtype("Construct"))
	}
	// {3}, {T}: target player discards a card.
	g.WithWriteLock(func() {
		for range 3 {
			me.ManaPool.AddMana(game.ManaToken{Color: "R"})
		}
		opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	})
	hand := len(opp.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, majig, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate the discard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrDiscard(t, g, opp)
	if len(opp.Hand.Cards) != hand-1 {
		t.Errorf("hand %d, want %d", len(opp.Hand.Cards), hand-1)
	}
}
