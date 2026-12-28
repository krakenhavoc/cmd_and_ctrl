package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 122.5: moving a counter takes it off one object and puts it on another,
// and if either isn't possible neither happens. "Can't have" may name one kind
// (Blightbeetle, Melira) or all (Solemnity), and "can't be removed" is Fear of
// Sleep Paralysis, whose ruling (2024-09-20) says of a moved stun counter: "No
// stun counters will be removed from or put onto anything."

const (
	mciSolemnity    = "f0b4331b-ddd3-4f11-ba16-67c651c8954c"
	mciBlightbeetle = "b4cd7e4e-4b63-41a1-bfad-2840a96f84bb"
	mciMelira       = "a6f72f15-d103-49fb-a808-054b278d00a8"
	mciFear         = "a3a1f149-febe-4ff6-9e34-8b82ef21c2ee"
	mciFateTransfer = "7a07451f-70b3-4bfd-af54-6b4182369652"
	mciBioshift     = "3da604fc-68e9-4749-98f9-6fbcebcab9b6"
	mciPanther      = "48deff27-b421-430b-a484-55b4a593010a"
	mciGoldberry    = "fca3545a-2956-49f9-8465-1c8937deb294"
	mciRootKin      = "c9ed4397-e7b7-469c-94e3-8fc70d88664f"
	mciLeechBonder  = "3f03d0e6-c7c0-484c-bb65-b8cbf0bd802b"
)

func mciPush(g *game.Game, seat int, name, typeLine, oracle string, counters map[string]int) uuid.UUID {
	who := g.Seats[seat].ID
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Power: 5, Toughness: 5,
		Owner: who, Controller: who, Counters: counters,
	})
}

func mciWant(t *testing.T, g *game.Game, what string, id uuid.UUID, kind string, want int) {
	t.Helper()
	if n := effectstest.CountersOn(g, id, kind); n != want {
		t.Errorf("%s: %d %s counters, want %d", what, n, kind, want)
	}
}

func mciActivate(t *testing.T, g *game.Game, id uuid.UUID, idx int, targets ...uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(g.Seats[0].ID, id, idx, game.ActivateAbilityParams{Targets: effectstest.CardRefs(targets...)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func plusOnes(n int) map[string]int { return map[string]int{game.CounterPlusOne: n} }

func TestBioshiftMovesNothingOntoACreatureThatCantHaveTheCounters(t *testing.T) {
	for name, oracle := range map[string]string{"Solemnity": mciSolemnity, "Blightbeetle": mciBlightbeetle} {
		g := effectstest.NewCatalogGame(t)
		typeLine := "Creature — Insect"
		if name == "Solemnity" {
			typeLine = "Enchantment"
		}
		mciPush(g, 1, name, typeLine, oracle, nil)
		from := mciPush(g, 0, "From", "Creature — Bear", "", plusOnes(3))
		to := mciPush(g, 0, "To", "Creature — Bear", "", nil)
		effectstest.CastCatalogSpell(t, g, "Bioshift", "Instant", mciBioshift, effectstest.CardRefs(from, to))
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerNumber(t, g, g.Seats[0].ID, 2)
		mciWant(t, g, name+": first creature", from, game.CounterPlusOne, 3)
		mciWant(t, g, name+": second creature", to, game.CounterPlusOne, 0)
	}
}

func TestFateTransferLeavesOnlyTheKindThatCantBePut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	mciPush(g, 0, "Melira, Sylvok Outcast", "Legendary Creature — Human Scout", mciMelira, nil)
	from := mciPush(g, 1, "From", "Creature — Bear", "", map[string]int{game.CounterMinusOne: 2, "charge": 1})
	to := mciPush(g, 0, "To", "Creature — Bear", "", nil)
	effectstest.CastCatalogSpell(t, g, "Fate Transfer", "Instant", mciFateTransfer, effectstest.CardRefs(from, to))
	effectstest.PassPriorityAroundTable(t, g)
	mciWant(t, g, "first creature", from, game.CounterMinusOne, 2)
	mciWant(t, g, "first creature", from, "charge", 0)
	mciWant(t, g, "second creature", to, game.CounterMinusOne, 0)
	mciWant(t, g, "second creature", to, "charge", 1)
}

func TestBlackPantherGainsNothingWhenNoCounterMoves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mciPush(g, 1, "Blightbeetle", "Creature — Insect", mciBlightbeetle, nil)
	panther := mciPush(g, 0, "Black Panther, Wakandan King", "Legendary Creature — Human Noble Hero", mciPanther, nil)
	land := mciPush(g, 0, "Forest", "Basic Land — Forest", "", plusOnes(3))
	bear := mciPush(g, 0, "Bear", "Creature — Bear", "", nil)
	life, hand := me.Life, me.Hand.Size()
	mciActivate(t, g, panther, 0, land, bear)
	mciWant(t, g, "land", land, game.CounterPlusOne, 3)
	mciWant(t, g, "Bear", bear, game.CounterPlusOne, 0)
	if me.Life != life || me.Hand.Size() != hand {
		t.Errorf("no counter moved, yet life went %d to %d and hand %d to %d", life, me.Life, hand, me.Hand.Size())
	}
}

func TestGoldberryDrawsNothingWhenNoCounterMoves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mciPush(g, 1, "Blightbeetle", "Creature — Insect", mciBlightbeetle, nil)
	goldberry := mciPush(g, 0, "Goldberry, River-Daughter", "Legendary Creature — Nymph", mciGoldberry, plusOnes(2))
	bear := mciPush(g, 0, "Bear", "Creature — Bear", "", nil)
	hand := me.Hand.Size()
	mciActivate(t, g, goldberry, 1, bear)
	effectstest.AnswerNumber(t, g, me.ID, 1)
	mciWant(t, g, "Goldberry", goldberry, game.CounterPlusOne, 2)
	mciWant(t, g, "Bear", bear, game.CounterPlusOne, 0)
	if me.Hand.Size() != hand {
		t.Errorf("no counter moved, yet the hand went %d to %d", hand, me.Hand.Size())
	}
}

func TestGraftKeepsItsCounterWhenTheOtherCreatureCantHaveIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mciPush(g, 1, "Blightbeetle", "Creature — Insect", mciBlightbeetle, nil)
	rootKin := mciPush(g, 0, "Cytoplast Root-Kin", "Creature — Elemental Mutant", mciRootKin, plusOnes(4))
	bear := effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	mciWant(t, g, "Root-Kin", rootKin, game.CounterPlusOne, 4)
	mciWant(t, g, "Bear", bear, game.CounterPlusOne, 0)
}

// Neither card may leave the stun counters and put copies of them elsewhere.
func TestAStunCounterThatCantBeRemovedIsntMoved(t *testing.T) {
	board := func() (g *game.Game, theirs, mine uuid.UUID) {
		g = effectstest.NewCatalogGame(t)
		mciPush(g, 0, "Fear of Sleep Paralysis", "Enchantment Creature — Nightmare", mciFear, nil)
		theirs = mciPush(g, 1, "Theirs", "Creature — Bear", "", map[string]int{game.CounterStun: 2})
		mine = mciPush(g, 0, "Mine", "Creature — Bear", "", nil)
		return g, theirs, mine
	}
	g, theirs, mine := board()
	effectstest.CastCatalogSpell(t, g, "Fate Transfer", "Instant", mciFateTransfer, effectstest.CardRefs(theirs, mine))
	effectstest.PassPriorityAroundTable(t, g)
	mciWant(t, g, "Fate Transfer: theirs", theirs, game.CounterStun, 2)
	mciWant(t, g, "Fate Transfer: mine", mine, game.CounterStun, 0)

	g, theirs, mine = board()
	bonder := mciPush(g, 0, "Leech Bonder", "Creature — Merfolk Soldier", mciLeechBonder, nil)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, bonder).Tapped = true })
	mciActivate(t, g, bonder, 0, theirs, mine)
	mciWant(t, g, "Leech Bonder: theirs", theirs, game.CounterStun, 2)
	mciWant(t, g, "Leech Bonder: mine", mine, game.CounterStun, 0)
}
