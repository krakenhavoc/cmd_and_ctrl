package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8461_test.go — #8461 (data108): four
// triggered closures with no footprint asked for an order every turn
// beside items that touch none of what they touch. Murmuration's Storm
// Crows beside the monarch's draw (seed 10810300 r6–r9, r13), Arvinox's
// face-down exile beside Brightcap Badger's Saproling and the monarch's
// draw (10810300 r12–r14), Drana's counters on attackers (10810200
// r8–r10) and Vengeful Ancestor's ping from a goaded attacker (10810602
// r2–r6). Each is now a Do step that declares its footprint.

const (
	t72MurmurationOracle = "84e7be36-b8cd-4111-a91b-3628f421d5d5"
	t72ArvinoxOracle     = "9abecd23-a2d9-43c7-8d01-f8afdc53026e"
	t72BadgerOracle      = "f61c0fc0-7241-455e-bbf5-f1f3862d46e3"
	t72DranaOracle       = "89b24b5f-d837-4274-8877-8ff7dc2708ba"
	t72VengefulOracle    = "f3b3173b-f7ae-420e-84ec-ea61414674a0"
	t72SeekerOracle      = "ad5b83c0-4c9a-4d1b-9eaa-5d0b3ab1fe02"
)

func TestTheFour8461RowsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		row          int
		kind         game.FootprintKind
	}{
		{"Murmuration", t72MurmurationOracle, 0, game.FootprintCreateToken},
		{"Arvinox, the Mind Flail", t72ArvinoxOracle, 0, game.FootprintExileBottomEachOpponent},
		{"Drana, Liberator of Malakir", t72DranaOracle, 0, game.FootprintCounterOnEachCreature},
		{"Vengeful Ancestor", t72VengefulOracle, 1, game.FootprintEventAttackerDamagesController},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) <= c.row {
			t.Errorf("%s: %d rows", c.name, len(rows))
			continue
		}
		fp := rows[c.row].Footprint
		if len(fp) != 1 || fp[0].Kind != c.kind {
			t.Errorf("%s: footprint %+v, want one %s step", c.name, fp, c.kind)
		}
	}
}

// t72EndStepTable is the active player as the monarch, with the named
// permanents, three cards in every library, and spells cast this turn.
func t72EndStepTable(t *testing.T, spells int, perms ...[3]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Card", "Creature — Bear")
		}
	}
	for _, o := range perms {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	g.Monarch = me.ID
	if spells > 0 {
		g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{me.ID: {Total: spells}}
	}
	effectstest.AdvanceToEndStep(t, g)
	return g, me
}

func t72ExiledFaceDown(g *game.Game) int {
	n := 0
	for _, c := range g.Exile.Cards {
		if c.FaceDown {
			n++
		}
	}
	return n
}

// Murmuration's Crows and the monarch's draw touch different things.
func TestMurmurationBesideTheMonarchsDrawDoesNotAsk(t *testing.T) {
	g, me := t72EndStepTable(t, 2, [3]string{"Murmuration", "Enchantment", t72MurmurationOracle})
	hand := me.Hand.Size()
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Storm Crow", me.ID); got != 2 {
		t.Errorf("%d Storm Crows, want one per spell cast (2)", got)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want the monarch's card", hand, me.Hand.Size())
	}
}

// Arvinox takes the bottom of each opponent's library; the Badger's
// Saproling and the monarch's draw from my own library touch neither.
func TestArvinoxBesideBadgerAndTheMonarchsDrawDoesNotAsk(t *testing.T) {
	g, me := t72EndStepTable(t, 0,
		[3]string{"Arvinox, the Mind Flail", "Legendary Enchantment Creature — Horror", t72ArvinoxOracle},
		[3]string{"Brightcap Badger", "Creature — Badger Druid", t72BadgerOracle},
	)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := t72ExiledFaceDown(g); got != len(g.Seats)-1 {
		t.Errorf("%d cards exiled, want one per opponent (%d)", got, len(g.Seats)-1)
	}
	if got := effectstest.CountOnBattlefield(g, "Saproling", me.ID); got != 1 {
		t.Errorf("%d Saprolings, want the Badger's one", got)
	}
}

// t72DranaAttack is Drana and a 2/2 attacking the next seat, with Ohran
// Frostfang beside them, combat run to its first-strike damage: Drana's
// counters and Ohran's draw trigger on Drana's damage.
func t72DranaAttack(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Card", "Instant")
		}
	}
	drana := effectstest.PushCatalogPermanent(g, me.ID, "Drana, Liberator of Malakir", "Legendary Creature — Vampire Ally", t72DranaOracle, false)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Ohran Frostfang", "Legendary Creature — Snake", t8346OhranOracle, false)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{drana: opp.ID, bear: opp.ID})
	effectstest.AdvanceTo(t, g, game.StepFirstStrikeDamage)
	return g, me, drana, bear
}

// Drana's counters go on the attackers; Ohran's draw touches my library.
func TestDranaBesideOhranFrostfangDoesNotAsk(t *testing.T) {
	g, me, drana, bear := t72DranaAttack(t)
	hand := me.Hand.Size()
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{drana, bear} {
		if got := t64Counters(g, id); got != 1 {
			t.Errorf("%s has %d +1/+1 counters, want Drana's 1", id, got)
		}
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want Ohran's card", hand, me.Hand.Size())
	}
}

// t72GoadedAttack is Vengeful Ancestor under the next seat, which goads
// my 2/2, and Curse of Opulence of that seat's on the seat after it, which
// my 2/2 attacks. Both of the goader's triggers go on the stack together.
func t72GoadedAttack(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	goader := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, goader.ID, "Vengeful Ancestor", "Creature — Spirit Dragon", t72VengefulOracle, false)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Curse of Opulence", TypeLine: effectstest.CurseAuraTypeLine, OracleID: effectstest.CurseOpulenceOracle,
		Owner: goader.ID, Controller: goader.ID, AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID},
	})
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() { g.GoadForEffect(bear, goader.ID) })
	declareAt(t, g, map[uuid.UUID]uuid.UUID{bear: victim.ID})
	return g, me, goader
}

// Vengeful Ancestor's ping is described now. Curse of Opulence's
// "create a Gold token; the attacking opponent does the same" is still a
// closure (effects.CurseYouAndEachAttackingOpponent), so the batch asks,
// naming the Curse rather than the Ancestor; on develop it named the
// Ancestor.
func TestVengefulAncestorBesideCurseOfOpulenceNamesOnlyTheCurse(t *testing.T) {
	g, _, _ := t72GoadedAttack(t)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt: Curse of Opulence has no footprint, so the batch should still ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "Vengeful Ancestor") || !strings.Contains(ch.TriggerOrderWhy, "Curse of Opulence") {
		t.Errorf("asked %q, want it to name Curse of Opulence only", ch.TriggerOrderWhy)
	}
}
