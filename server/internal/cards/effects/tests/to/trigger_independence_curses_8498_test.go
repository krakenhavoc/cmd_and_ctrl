package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_curses_8498_test.go — #8498 item 3: the Curse
// family's "you <do X>. Each opponent attacking that player does the
// same." declared no footprint, so Vengeful Ancestor's ping beside Curse
// of Opulence asked every combat (data108, 10810602 r2–r6). The live row
// is now Do(mine, theirs), the attacking opponent's half a step of its
// own (effects.TheAttackingOpponent*).

const (
	t147BountyOracle      = "b6689782-08d8-48e1-a05d-cd040dfe85bc"
	t147VerbosityOracle   = "c6f76fa7-095e-4bfe-a38c-5c4531880880"
	t147VitalityOracle    = "6d2eb412-e09b-4ab3-8653-b458e9f38eff"
	t147DisturbanceOracle = "6cbd36d9-de47-41b0-9ef4-a72ca01adccd"
)

// t147CursedGoadedAttack is t72GoadedAttack with the named Curse: the
// goader's Vengeful Ancestor and Curse on the seat after it, which my
// goaded 2/2 attacks. Every player has three cards in library, and board,
// if set, arranges more before the attack.
func t147CursedGoadedAttack(t *testing.T, curse, oracle string, board ...func(g *game.Game, me, goader, victim *game.Player)) (*game.Game, *game.Player, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	goader := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Card", "Instant")
		}
	}
	effectstest.PushCatalogPermanent(g, goader.ID, "Vengeful Ancestor", "Creature — Spirit Dragon", t72VengefulOracle, false)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: curse, TypeLine: effectstest.CurseAuraTypeLine, OracleID: oracle,
		Owner: goader.ID, Controller: goader.ID, AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID},
	})
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() { g.GoadForEffect(bear, goader.ID) })
	for _, f := range board {
		f(g, me, goader, victim)
	}
	declareAt(t, g, map[uuid.UUID]uuid.UUID{bear: victim.ID})
	return g, me, goader, victim
}

// On develop this asked "Vengeful Ancestor watches permanents entering
// the battlefield" and, before that, named Curse of Opulence as a
// closure. Both Golds and the ping are the same in either order.
func TestVengefulAncestorBesideCurseOfOpulenceDoesNotAsk(t *testing.T) {
	g, me, goader, _ := t147CursedGoadedAttack(t, "Curse of Opulence", effectstest.CurseOpulenceOracle)
	life := me.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range []*game.Player{goader, me} {
		if n := effectstest.TokensNamedControlledBy(g, "Gold", p.ID); n != 1 {
			t.Errorf("seat %d has %d Golds, want 1", p.Seat, n)
		}
	}
	if me.Life != life-1 {
		t.Errorf("my life %d → %d, want the goaded attacker's 1 damage", life, me.Life)
	}
}

func TestVengefulAncestorBesideCurseOfVerbosityDoesNotAsk(t *testing.T) {
	g, me, goader, _ := t147CursedGoadedAttack(t, "Curse of Verbosity", t147VerbosityOracle)
	mine, theirs := me.Hand.Size(), goader.Hand.Size()
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != mine+1 || goader.Hand.Size() != theirs+1 {
		t.Errorf("hands %d → %d and %d → %d, want a card each", mine, me.Hand.Size(), theirs, goader.Hand.Size())
	}
}

func TestVengefulAncestorBesideCurseOfVitalityDoesNotAsk(t *testing.T) {
	g, me, goader, _ := t147CursedGoadedAttack(t, "Curse of Vitality", t147VitalityOracle)
	mine, theirs := me.Life, goader.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine+2-1 || goader.Life != theirs+2 {
		t.Errorf("life %d → %d and %d → %d, want +1 (2 gained, 1 pinged) and +2", mine, me.Life, theirs, goader.Life)
	}
}

// A watcher of creatures entering still asks: the check reads Soul's
// Attendant's "you may" as reacting to both halves' Zombies.
func TestCurseOfDisturbanceBesideSoulsAttendantStillAsks(t *testing.T) {
	g, _, _, _ := t147CursedGoadedAttack(t, "Curse of Disturbance", t147DisturbanceOracle, func(g *game.Game, _, _, victim *game.Player) {
		effectstest.PushCatalogPermanent(g, victim.ID, "Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant"), false)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt: Soul's Attendant watches the Zombies entering")
	}
}

// Where the order can matter it still asks: at 1 life the goaded
// attacker's ping kills its controller unless Curse of Vitality's 2 life
// comes first.
func TestCurseOfVitalityBesideALethalPingStillAsks(t *testing.T) {
	g, _, _, _ := t147CursedGoadedAttack(t, "Curse of Vitality", t147VitalityOracle, func(_ *game.Game, me, _, _ *game.Player) {
		me.Life = 1
	})
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt: the order decides whether the attacking player survives")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want the elimination reason, not an undescribed row", ch.TriggerOrderWhy)
	}
}

// The Curse's controller attacking the enchanted player is no opponent
// attacking: the second half does nothing, and the check declares nothing
// for it.
func TestTheAttackingOpponentStepsDoNothingForTheController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	var source game.Card
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == src {
			source = c
		}
	}
	item := game.NewTriggeredItem(&source, "probe")
	item.ID = uuid.New()
	item.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventAttack, CardID: uuid.New(), Actor: me.ID, Target: opp.ID}}
	hand, life, golds := me.Hand.Size(), me.Life, effectstest.TokensNamedControlledBy(g, "Gold", me.ID)
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, item)
		for _, s := range []effects.Applier{
			effects.TheAttackingOpponentDraws{N: 1},
			effects.TheAttackingOpponentGainsLife{N: 2},
			effects.TheAttackingOpponentCreates{Template: effects.GoldToken(), N: 1},
		} {
			if err := s.Apply(ctx); err != nil {
				t.Fatalf("%T: %v", s, err)
			}
		}
	})
	if me.Hand.Size() != hand || me.Life != life || effectstest.TokensNamedControlledBy(g, "Gold", me.ID) != golds {
		t.Errorf("the controller's attack did something: hand %d → %d, life %d → %d", hand, me.Hand.Size(), life, me.Life)
	}
}

// Curse of Bounty's untaps and Curse of Opulence's Golds, both the
// goader's on one player, touch nothing of each other's: a Gold enters
// untapped.
func TestCurseOfBountyBesideCurseOfOpulenceDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	cursor := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, c := range [][2]string{{"Curse of Bounty", t147BountyOracle}, {"Curse of Opulence", effectstest.CurseOpulenceOracle}} {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: c[0], TypeLine: effectstest.CurseAuraTypeLine, OracleID: c[1],
			Owner: cursor.ID, Controller: cursor.ID, AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID},
		})
	}
	rock := uuid.New()
	g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: rock, Name: "Tapped Rock", TypeLine: "Artifact",
		Owner: cursor.ID, Controller: cursor.ID, Tapped: true})
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{bear: victim.ID})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range []*game.Player{cursor, me} {
		if n := effectstest.TokensNamedControlledBy(g, "Gold", p.ID); n != 1 {
			t.Errorf("seat %d has %d Golds, want 1", p.Seat, n)
		}
	}
	for _, c := range g.Battlefield.Cards {
		if (c.InstanceID == rock || c.InstanceID == bear) && c.Tapped {
			t.Errorf("%s is still tapped, want Curse of Bounty's untap", c.Name)
		}
	}
}
