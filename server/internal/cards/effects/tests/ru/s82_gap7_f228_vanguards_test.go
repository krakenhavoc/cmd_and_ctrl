package testsru

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f228_vanguards_test.go — the MTGO Vanguard avatars of batch f228
// (S82 GAP7 #6479, seam S7-20, ADR 0232), each played from its real catalog
// entry while it sits in its owner's command zone (CR 902.7).

const (
	f228InkEyes   = "ea8a4fe4-d595-4d82-acb9-17f8734f3fe2"
	f228Jaya      = "cda2022b-900e-4273-8aed-0951ec2155fb"
	f228Karona    = "83f800e5-c168-4fb5-b03d-5bef5d0d0ee6"
	f228Loxodon   = "53d302d0-92b4-408f-a22a-6a17116e441b"
	f228Lyzolda   = "c5f82905-ffdf-4eb3-85b4-e54789364dd7"
	f228Maralen   = "c1b6a621-acce-4789-87eb-d3ec932d3608"
	f228BoltOracl = "4457ed35-7c10-48c8-9776-456485fdf070"
)

func TestF228VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f228InkEyes: "Ink-Eyes, Servant of Oni Avatar", f228Jaya: "Jaya Ballard Avatar",
		f228Karona: "Karona, False God Avatar", f228Loxodon: "Loxodon Hierarch Avatar",
		f228Lyzolda: "Lyzolda, the Blood Witch Avatar", f228Maralen: "Maralen of the Mornsong Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f228PregameTable starts a four-seat game and returns it before any hand is
// kept, so a vanguard given now is there as the game begins.
func f228PregameTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func f228KeepAll(t *testing.T, g *game.Game) {
	t.Helper()
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
}

// f228Answer answers whatever the vanguard's beginning-of-game ability asks
// of who, in the way the closure says, until nothing is waiting.
func f228Answer(t *testing.T, g *game.Game, who uuid.UUID, number int, pick uuid.UUID) {
	t.Helper()
	for i := 0; i < 24; i++ {
		acted := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch {
			case c.Kind == game.PendingChoicePickTarget && c.Chooser == who:
				if err := g.ResolvePickTarget(c.ID, who, game.TargetRef{Kind: game.TargetPlayer, ID: pick}); err != nil {
					t.Fatalf("ResolvePickTarget: %v", err)
				}
				acted = true
			case c.Kind == game.PendingChoicePayAmount && c.Chooser == who:
				if err := g.ResolvePayAmount(c.ID, who, number); err != nil {
					t.Fatalf("ResolveChooseNumber: %v", err)
				}
				acted = true
			case c.Kind == game.PendingChoiceTriggerOrder && c.Chooser == who:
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
	t.Fatal("did not settle")
}

// "At the beginning of the game, look at target opponent's hand and choose a
// nonland card from it. That player discards that card."
func TestF228InkEyesAvatarMakesAnOpponentDiscardAtTheBeginningOfTheGame(t *testing.T) {
	g := f228PregameTable(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f228InkEyes, 0, -3)
	spell := effectstest.PushHandCardOfType(opp, "Their Spell", "Instant")
	before := opp.Hand.Size()
	f228KeepAll(t, g)
	f228Answer(t, g, me.ID, 0, opp.ID)
	pick := effectstest.OpenPick(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{spell}); err != nil {
		t.Fatalf("pick: %v (offered %v)", err, pick.DiscardOptions)
	}
	g.SettleResolution()
	f228Answer(t, g, me.ID, 0, opp.ID)
	if opp.Hand.Size() != before-1 {
		t.Errorf("the opponent's hand went from %d to %d, want one fewer", before, opp.Hand.Size())
	}
	for _, c := range opp.Hand.Cards {
		if c.InstanceID == spell {
			t.Errorf("the chosen nonland card is still in hand")
		}
	}
}

// "{X}, Pay X life: Put target creature card with mana value X from an
// opponent's graveyard onto the battlefield under your control."
func TestF228InkEyesAvatarReanimatesAnOpponentsCreatureOfManaValueX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f228InkEyes, 0, -3)
	three := effectstest.PushGraveyardCardForTest(opp, "Three Drop")
	two := effectstest.PushGraveyardCardForTest(opp, "Two Drop")
	g.WithWriteLock(func() {
		for i := range opp.Graveyard.Cards {
			c := &opp.Graveyard.Cards[i]
			c.TypeLine = "Creature — Bear"
			c.Power, c.Toughness = 2, 2
			switch c.InstanceID {
			case three:
				c.ManaCost = "{2}{B}"
			case two:
				c.ManaCost = "{1}{B}"
			}
		}
	})
	life := me.Life
	effectstest.B06AddMana(me, "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: two}}}); err == nil {
		t.Fatal("a mana value 2 creature was taken for X=3")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: three}}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-3 {
		t.Errorf("life %d, want %d", me.Life, life-3)
	}
	if !g.Battlefield.Contains(three) {
		t.Fatal("the creature did not come back")
	}
	if c := effectstest.FindCardAnywhere(t, g, three); c.Controller != me.ID {
		t.Errorf("the creature is under %v's control, want mine", c.Controller)
	}
}

// "{X}: ... deals an amount of damage chosen at random from 0 to X to any
// target. Activate only once each turn."
func TestF228JayaBallardAvatarDealsZeroToXOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f228Jaya, 0, 1)
	life := opp.Life
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	tgt := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 4, Targets: tgt})
	effectstest.PassPriorityAroundTable(t, g)
	if d := life - opp.Life; d < 0 || d > 4 {
		t.Errorf("dealt %d damage, want 0 to 4", d)
	}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 1, Targets: tgt}); err == nil {
		t.Errorf("activated twice in a turn")
	}
}

// "At the beginning of your upkeep, exchange control of a permanent you
// control chosen at random and a permanent target opponent controls chosen
// at random."
func TestF228KaronaAvatarSwapsRandomPermanentsAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f228Karona, -1, 8)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 3, 3)
	f225Karona(t, g, me, opp)
	if c := effectstest.FindCardAnywhere(t, g, mine); c.Controller != opp.ID {
		t.Errorf("my permanent is still mine")
	}
	if c := effectstest.FindCardAnywhere(t, g, theirs); c.Controller != me.ID {
		t.Errorf("their permanent was not taken")
	}
}

func f225Karona(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	for i := 0; i < 300; i++ {
		_, err := g.AdvanceStep()
		if g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == me.Seat {
			break
		}
		if err != nil && g.Turn.ActiveSeat == me.Seat && len(g.PendingChoices) > 0 {
			break
		}
		if err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	f228Answer(t, g, me.ID, 0, opp.ID)
}

// "Sacrifice a permanent: Regenerate target creature you control."
func TestF228LoxodonHierarchAvatarRegeneratesForASacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f228Loxodon, 0, 12)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fodder) {
		t.Error("the permanent was not sacrificed")
	}
	effectstest.B27Kill(g, bear)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(bear) {
		t.Errorf("the Bear was not regenerated")
	}
}

// Hellbent: double damage from a source you control while your hand is
// empty, and each opponent discards at your end step.
func TestF228LyzoldaAvatarDoublesDamageWhileHellbent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f228Lyzolda, -1, -1)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	life := opp.Life
	effectstest.CastFromSeat(t, g, me, "Lightning Bolt", "Instant", f228BoltOracl, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-6 {
		t.Errorf("hellbent Bolt left the opponent at %d, want %d", opp.Life, life-6)
	}
}

func TestF228LyzoldaAvatarDoesNotDoubleWithCardsInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f228Lyzolda, -1, -1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PushHandCardOfType(me, "Spare", "Instant")
	life := opp.Life
	effectstest.CastFromSeat(t, g, me, "Lightning Bolt", "Instant", f228BoltOracl, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("Bolt left the opponent at %d, want %d", opp.Life, life-3)
	}
}

// "At the beginning of the game, you may pay any amount of life. You can't
// draw cards. At the beginning of your draw step, look at the top X cards of
// your library. Put one of them into your hand, then shuffle."
func TestF228MaralenAvatarPaysLifeAtTheBeginningOfTheGameAndCantDraw(t *testing.T) {
	g := f228PregameTable(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f228Maralen, 0, -3)
	f228KeepAll(t, g)
	life := me.Life
	f228Answer(t, g, me.ID, 5, uuid.Nil)
	if me.Life != life-5 {
		t.Errorf("life %d, want %d after paying 5", me.Life, life-5)
	}
	var vid uuid.UUID
	g.WithWriteLock(func() {
		v, _ := g.VanguardOf(me.ID)
		vid = v.InstanceID
	})
	g.WithWriteLock(func() {
		if got := g.VanguardCountersForEffect(vid, "life paid"); got != 5 {
			t.Errorf("remembered %d life paid, want 5", got)
		}
	})
	if g.CanDrawForEffect(me.ID) {
		t.Errorf("the owner can draw a card")
	}
	if !g.CanDrawForEffect(g.Seats[1].ID) {
		t.Errorf("an opponent can't draw")
	}
}
