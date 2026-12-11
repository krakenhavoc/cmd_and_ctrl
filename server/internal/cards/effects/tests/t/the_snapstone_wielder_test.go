package testst

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_snapstone_wielder_test.go — S82 GAP12 (#6479), owner answer Q35: The
// Snapstone Wielder's commander rule (starting hand four, a mana counter each
// upkeep, a pool of that much mana of any color each of its owner's turns)
// and its random cast, every choice made at random.

const (
	snapstoneOracle    = "405df512-6739-4ad7-a3e4-43196545ce43"
	snapstoneBolt      = "4457ed35-7c10-48c8-9776-456485fdf070" // Lightning Bolt
	snapstoneKCommand  = "45f1e957-09f0-4d46-8e32-238f26060a87" // Kolaghan's Command
	snapstoneForked    = "e0548f0d-4aec-4c39-8c34-52bfa2bf7c60" // Forked Bolt
	snapstoneBears     = "14c8f55d-d177-4c25-a931-ebeb9e6062a0" // Grizzly Bears
	snapstoneShatter   = "84d32e68-72b9-432d-a023-7bc6a26b8ad0" // Shatter
	snapstoneManaCount = "mana"
)

// snapstoneResolveTop passes priority until the top object of the stack has
// left it, and no further.
func snapstoneResolveTop(t *testing.T, g *game.Game) {
	t.Helper()
	var top *game.StackItem
	for _, item := range g.StackMeta {
		if item != nil && (top == nil || item.Seq > top.Seq) {
			top = item
		}
	}
	if top == nil {
		t.Fatal("the stack is empty")
	}
	for range 16 {
		if _, on := g.StackMeta[top.ID]; !on {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatalf("%s never resolved", top.Label)
}

func TestTheSnapstoneWielderIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(snapstoneOracle)
	if !ok || spec.Name != "The Snapstone Wielder" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v as %q (%v, caveats %v)", ok, spec.Name, spec.Completeness, spec.Caveats)
	}
	if len(spec.Triggered) != 1 {
		t.Errorf("%d triggered rows, want one (\"enters or attacks\" is one ability)", len(spec.Triggered))
	}
}

// snapstoneCommander puts the Wielder in p's command zone as p's commander.
func snapstoneCommander(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{
			InstanceID: id, OracleID: snapstoneOracle, Name: "The Snapstone Wielder",
			TypeLine: "Legendary Creature — Human Gamer", ManaCost: "{W}{U}{B}{R}{G}",
			ColorIdentity: []string{"W", "U", "B", "R", "G"}, Power: 5, Toughness: 5,
			Owner: p.ID, Controller: p.ID,
		})
		g.MakeCommanderForEffect(p.ID, id)
	})
	return id
}

// snapstoneLandlessDeck replaces p's library and hand with nonland cards.
func snapstoneLandlessDeck(g *game.Game, p *game.Player) {
	g.WithWriteLock(func() {
		p.Hand.Cards = nil
		p.Library.Cards = nil
		for range 20 {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: snapstoneBears, Owner: p.ID, Controller: p.ID, Power: 2, Toughness: 2})
		}
	})
}

func snapstoneHandSizes(g *game.Game, p *game.Player) (start, maxHand int) {
	g.ReadSnapshot(func() {
		start = g.StartingHandSizeForEffect(p)
		maxHand = g.EffectiveMaxHandSizeLocked(p)
	})
	return
}

func snapstoneOffer(g *game.Game, p *game.Player, source uuid.UUID) (game.PlayerManaAbilityOffer, bool) {
	var out game.PlayerManaAbilityOffer
	found := false
	g.ReadSnapshot(func() {
		for _, o := range g.PlayerManaAbilitiesLocked(p.ID) {
			if o.Source == source {
				out, found = o, true
			}
		}
	})
	return out, found
}

func snapstonePoolLeft(g *game.Game, p *game.Player) int {
	n := 0
	g.ReadSnapshot(func() { n = g.ManaCounterPoolLeftForEffect(p.ID) })
	return n
}

// With no land card in the deck, the Wielder as commander makes the starting
// hand four (the maximum hand size stays seven) and installs the rest-of-game
// rule; a deck with a land card gets none of it, and neither does an opponent.
func TestTheSnapstoneWielderLandlessDeckStartsWithFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wielder := snapstoneCommander(g, me)
	snapstoneLandlessDeck(g, me)
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	// A Forest in the deck: the rule does not apply.
	if start, _ := snapstoneHandSizes(g, me); start != 7 {
		t.Fatalf("with land cards in the deck the starting hand size is %d, want 7", start)
	}
	g.ApplyCommanderPregameForTest(me.ID)
	if _, ok := snapstoneOffer(g, me, wielder); ok {
		t.Fatal("a deck with land cards got the mana counter pool")
	}
	snapstoneLandlessDeck(g, me)
	if start, maxHand := snapstoneHandSizes(g, me); start != 4 || maxHand != 7 {
		t.Fatalf("a landless deck: starting %d, maximum %d; want 4 and 7", start, maxHand)
	}
	if start, _ := snapstoneHandSizes(g, opp); start != 7 {
		t.Errorf("an opponent's starting hand size is %d, want 7", start)
	}
	g.ApplyCommanderPregameForTest(me.ID)
	if _, ok := snapstoneOffer(g, me, wielder); !ok {
		t.Fatal("no mana counter pool after the start-of-game rule")
	}
	if _, maxHand := snapstoneHandSizes(g, me); maxHand != 7 {
		t.Errorf("the rule set the maximum hand size to %d; it sets none", maxHand)
	}
	// Applied twice (a second deal), it is still one pool and one trigger.
	g.ApplyCommanderPregameForTest(me.ID)
	n := 0
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.SourceCardID == wielder {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d upkeep triggers queued, want 1", n)
	}
	// A land card in the hand is in the deck too.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	snapstoneCommander(g2, me2)
	snapstoneLandlessDeck(g2, me2)
	g2.WithWriteLock(func() {
		me2.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me2.ID, Controller: me2.ID})
	})
	if start, _ := snapstoneHandSizes(g2, me2); start != 7 {
		t.Errorf("a Forest in the hand: starting hand size %d, want 7", start)
	}
}

// For the rest of the game, at the beginning of its owner's upkeep (and no one
// else's), the owner gets a mana counter, through the stack.
func TestTheSnapstoneWielderGivesAManaCounterEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	snapstoneCommander(g, me)
	snapstoneLandlessDeck(g, me)
	g.ApplyCommanderPregameForTest(me.ID)
	for want := 1; want <= 2; want++ {
		effectstest.AdvanceToUpkeepOfSeat(t, g, me.Seat)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Counters[snapstoneManaCount]; got != want {
			t.Fatalf("after upkeep %d: %d mana counters, want %d", want, got, want)
		}
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, (me.Seat+1)%len(g.Seats))
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Counters[snapstoneManaCount]; got != 2 {
		t.Errorf("an opponent's upkeep gave a mana counter: %d", got)
	}
}

// During each of its owner's turns the pool holds as much mana of any color as
// the owner has mana counters (the upkeep's counter included); each use adds
// one mana of the chosen color, the pool refuses once spent, refills next
// turn, is closed on an opponent's turn, and the counters stay.
func TestTheSnapstoneWielderPoolIsSpentPerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wielder := snapstoneCommander(g, me)
	snapstoneLandlessDeck(g, me)
	g.ApplyCommanderPregameForTest(me.ID)
	g.WithWriteLock(func() {
		if err := g.AddPlayerCounterForEffect(me.ID, snapstoneManaCount, 1); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AdvanceToUpkeepOfSeat(t, g, me.Seat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMainOf(t, g, me.Seat)
	if left := snapstonePoolLeft(g, me); left != 2 {
		t.Fatalf("pool %d with two mana counters, want 2", left)
	}
	if o, _ := snapstoneOffer(g, me, wielder); !o.Payable || o.Produced != "{W|U|B|R|G}" {
		t.Fatalf("offer %+v, want a payable one-mana-of-any-color offer", o)
	}
	for _, color := range []string{"B", "G"} {
		if err := g.ActivatePlayerManaAbility(me.ID, wielder); err != nil {
			t.Fatalf("use of the pool: %v", err)
		}
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMana, me.ID)
		if c == nil || len(c.ColorOptions) != 5 {
			t.Fatalf("no five-color pick after a use (%+v)", c)
		}
		if err := g.ResolveManaChoice(c.ID, me.ID, color); err != nil {
			t.Fatalf("ResolveManaChoice %s: %v", color, err)
		}
	}
	if me.ManaPool.CountColor("B") != 1 || me.ManaPool.CountColor("G") != 1 {
		t.Fatalf("pool after two uses: %+v", me.ManaPool)
	}
	if err := g.ActivatePlayerManaAbility(me.ID, wielder); !errors.Is(err, game.ErrCantActivate) {
		t.Fatalf("a third use with two counters: %v, want ErrCantActivate", err)
	}
	if o, _ := snapstoneOffer(g, me, wielder); o.Payable {
		t.Error("the spent pool is still offered as payable")
	}
	if got := me.Counters[snapstoneManaCount]; got != 2 {
		t.Errorf("spending removed counters: %d left, want 2", got)
	}
	// An opponent's turn: closed.
	effectstest.AdvanceToMainOf(t, g, (me.Seat+1)%len(g.Seats))
	if left := snapstonePoolLeft(g, me); left != 0 {
		t.Errorf("pool %d on an opponent's turn, want 0", left)
	}
	if err := g.ActivatePlayerManaAbility(me.ID, wielder); !errors.Is(err, game.ErrCantActivate) {
		t.Errorf("a use on an opponent's turn: %v, want ErrCantActivate", err)
	}
	// The next turn of mine: refilled, plus that upkeep's counter.
	effectstest.AdvanceToUpkeepOfSeat(t, g, me.Seat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMainOf(t, g, me.Seat)
	if left := snapstonePoolLeft(g, me); left != 3 {
		t.Errorf("pool %d on my next turn with three counters, want 3", left)
	}
}

// snapstonePool is a stand-in catalog pool for the random draw.
type snapstonePool struct{ cards []game.Card }

func (p snapstonePool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p snapstonePool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func snapstoneWithPool(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = snapstonePool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

var (
	snapstoneForest  = game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", OracleID: "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"}
	snapstoneBoltRow = game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}, OracleID: snapstoneBolt}
)

// snapstoneEnter casts the Wielder from hand and lets its enters trigger
// resolve, returning the spell the trigger cast (nil for none) still on the
// stack.
func snapstoneEnter(t *testing.T, g *game.Game, me *game.Player) (uuid.UUID, *game.StackItem) {
	t.Helper()
	effectstest.AdvanceToMainOf(t, g, me.Seat)
	g.WithWriteLock(func() {
		me.ManaPool.AddMana(game.ManaToken{Color: "W"}, game.ManaToken{Color: "U"}, game.ManaToken{Color: "B"}, game.ManaToken{Color: "R"}, game.ManaToken{Color: "G"})
	})
	wielder := effectstest.CastFromHandForTest(t, g, me, "The Snapstone Wielder", "Legendary Creature — Human Gamer", "{W}{U}{B}{R}{G}", snapstoneOracle, game.CastSpellParams{Strict: true})
	// The creature spell, then its enters trigger.
	for range 2 {
		snapstoneResolveTop(t, g)
	}
	return wielder, snapstoneSpellOnStack(g, me)
}

func snapstoneSpellOnStack(g *game.Game, me *game.Player) *game.StackItem {
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemSpell && item.Controller == me.ID {
			return item
		}
	}
	return nil
}

// Entering casts the random card at once, nobody asked: a lone Lightning Bolt
// in the pool is on the stack aimed at a legal target, cast from outside the
// game with nothing paid, and resolves.
func TestTheSnapstoneWielderCastsTheRandomCardWithARandomTarget(t *testing.T) {
	snapstoneWithPool(t, snapstoneForest, snapstoneBoltRow)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	_, bolt := snapstoneEnter(t, g, me)
	if bolt == nil {
		t.Fatal("no spell was cast by the enters trigger")
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("the random cast asked something: %+v", g.PendingChoices[0])
	}
	card, _ := g.LookupCardForEffect(bolt.SourceCardID)
	if card.Name != "Lightning Bolt" || card.Owner != me.ID {
		t.Fatalf("cast %q owned by %s, want my Lightning Bolt", card.Name, card.Owner)
	}
	if len(bolt.Targets) != 1 {
		t.Fatalf("Lightning Bolt has %d targets, want 1", len(bolt.Targets))
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("mana left after the Wielder: %d", me.ManaPool.Total())
	}
	life := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		life[p.ID] = p.Life
	}
	effectstest.PassPriorityAroundTable(t, g)
	tgt := bolt.Targets[0]
	if tgt.Kind == game.TargetPlayer {
		if p := g.PlayerByIDForEffect(tgt.ID); p == nil || p.Life != life[tgt.ID]-3 {
			t.Errorf("the targeted player did not lose 3 life")
		}
	}
}

// Across many draws every legal target is chosen sometime: the targets are
// random, not the caster's or a fixed one.
func TestTheSnapstoneWielderTargetsVary(t *testing.T) {
	snapstoneWithPool(t, snapstoneBoltRow)
	seats := map[int]bool{}
	for range 40 {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		_, bolt := snapstoneEnter(t, g, me)
		if bolt == nil || len(bolt.Targets) != 1 {
			t.Fatal("no Lightning Bolt with one target")
		}
		for i, p := range g.Seats {
			if p.ID == bolt.Targets[0].ID {
				seats[i] = true
			}
		}
	}
	if len(seats) < 3 {
		t.Errorf("40 random casts aimed at only %d of the four seats", len(seats))
	}
}

// A modal card's modes are drawn too: Kolaghan's Command comes with two
// different modes, each with its targets, and no prompt.
func TestTheSnapstoneWielderDrawsModes(t *testing.T) {
	snapstoneWithPool(t, game.Card{Name: "Kolaghan's Command", TypeLine: "Instant", ManaCost: "{1}{B}{R}", Colors: []string{"B", "R"}, OracleID: snapstoneKCommand})
	for range 10 {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.B12Creature(g, me.ID, "Bystander", "Creature — Bear", 2, 2)
		// Every mode has a legal target, so any two drawn can be cast.
		effectstest.B12Permanent(g, me.ID, "Trinket", "Artifact")
		effectstest.Batch01GraveyardCard(me, "Fallen Bear", "Creature — Bear")
		_, cmd := snapstoneEnter(t, g, me)
		if cmd == nil {
			t.Fatal("Kolaghan's Command was not cast")
		}
		if len(cmd.Modes) != 2 || cmd.Modes[0] == cmd.Modes[1] {
			t.Fatalf("modes %v, want two different modes", cmd.Modes)
		}
		if len(g.PendingChoices) != 0 {
			t.Fatalf("the random cast asked something: %+v", g.PendingChoices[0])
		}
	}
}

// A division is drawn as well (CR 601.2d): Forked Bolt's two damage is all
// assigned, at least one to each target.
func TestTheSnapstoneWielderDividesAtRandom(t *testing.T) {
	snapstoneWithPool(t, game.Card{Name: "Forked Bolt", TypeLine: "Sorcery", ManaCost: "{R}", Colors: []string{"R"}, OracleID: snapstoneForked})
	for range 10 {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		_, fb := snapstoneEnter(t, g, me)
		if fb == nil {
			t.Fatal("Forked Bolt was not cast")
		}
		sum := 0
		for _, tg := range fb.Targets {
			if fb.Distribution[tg.ID] < 1 {
				t.Fatalf("target %s got %d of the division", tg.ID, fb.Distribution[tg.ID])
			}
			sum += fb.Distribution[tg.ID]
		}
		if n := len(fb.Targets); n < 1 || n > 2 || sum != 2 {
			t.Fatalf("%d targets dividing %d, want one or two dividing 2", n, sum)
		}
	}
}

// A card with no legal target can't be cast: it stays outside the game, with
// no permission left to cast it later, and nothing is asked.
func TestTheSnapstoneWielderUncastableCardStaysOutside(t *testing.T) {
	// "Destroy target artifact" with no artifact on the battlefield.
	snapstoneWithPool(t, game.Card{Name: "Shatter", TypeLine: "Instant", ManaCost: "{1}{R}", Colors: []string{"R"}, OracleID: snapstoneShatter})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	_, spell := snapstoneEnter(t, g, me)
	if spell != nil {
		t.Fatalf("a spell was cast with no legal target: %+v", spell)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("a prompt was left: %+v", g.PendingChoices[0])
	}
	var id uuid.UUID
	for _, c := range me.Sideboard.Cards {
		if c.Name == "Shatter" {
			id = c.InstanceID
		}
	}
	if id == uuid.Nil {
		t.Fatal("Shatter is not outside the game")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Error("the uncast card could still be cast later")
	}
}

// Attacking casts one too.
func TestTheSnapstoneWielderAttackCasts(t *testing.T) {
	snapstoneWithPool(t, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, OracleID: snapstoneBears, Power: 2, Toughness: 2})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	wielder := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: snapstoneOracle, Name: "The Snapstone Wielder", TypeLine: "Legendary Creature — Human Gamer",
		Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID,
	})
	effectstest.DeclareAttack(t, g, opp.ID, wielder)
	snapstoneResolveTop(t, g)
	spell := snapstoneSpellOnStack(g, me)
	if spell == nil {
		t.Fatal("attacking cast nothing")
	}
	effectstest.PassPriorityAroundTable(t, g)
	bears := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" && c.Controller == me.ID {
			bears++
		}
	}
	if bears != 1 {
		t.Errorf("%d Grizzly Bears of mine on the battlefield, want 1", bears)
	}
}
