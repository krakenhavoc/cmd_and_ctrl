package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_copies_permanent_test.go — the token a copy of a permanent spell
// becomes (CR 608.3f). When the copy was CAST (CR 707.12: Shiko, Reenact the
// Crime) the token came from a spell that was cast, and CR 400.7d lets its
// abilities say so. When it was put onto the stack (CR 707.10: Double Major) it
// did not. Every test here asks both.

// castCopiesPermanentTokens casts a copy of the card from exile, puts a copy of
// that spell onto the stack above it, resolves both and returns the two
// tokens. `cast` and `stack` are the tokens by how their spell came to be.
func castCopiesPermanentTokens(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string, targets ...game.TargetRef) (cast, stack game.Card) {
	t.Helper()
	spell := castCopiesCopyFromExile(t, g, me, name, typeLine, cost, oracle)
	castCopiesCast(t, g, me, spell, targets...)
	castCopiesStackCopy(t, g, me, spell)
	before := castCopiesNamed(g, name)
	seen := map[uuid.UUID]bool{}
	for _, c := range before {
		seen[c.InstanceID] = true
	}
	var order []uuid.UUID
	for i := 0; i < 12 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		for _, c := range castCopiesNamed(g, name) {
			if !seen[c.InstanceID] {
				seen[c.InstanceID] = true
				order = append(order, c.InstanceID)
			}
		}
	}
	if len(order) != 2 {
		t.Fatalf("%d %s tokens, want 2 (stack %d, prompts %d)", len(order), name, len(g.Stack.Cards), len(g.PendingChoices))
	}
	// The stack copy is above the spell it copies, so it resolves first.
	stack, _ = effectstest.BattlefieldCard(g, order[0])
	cast, _ = effectstest.BattlefieldCard(g, order[1])
	if !effects.IsToken(stack) || !effects.IsToken(cast) {
		t.Fatal("a copy of a permanent spell became something other than a token")
	}
	return cast, stack
}

func castCopiesNamed(g *game.Game, name string) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// "has haste as long as it was cast".
func TestTheTarrasqueCastAsACopyWasCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	// Not legendary here, so both tokens stay.
	cast, stack := castCopiesPermanentTokens(t, g, me, "The Tarrasque", "Creature — Dinosaur", "{6}{G}{G}{G}", "bfd66214-e576-4a7e-8559-4e4e51d56b98")
	if !game.HasKeyword(&cast, "haste") {
		t.Error("the token of a copy that was cast has no haste")
	}
	if game.HasKeyword(&stack, "haste") {
		t.Error("the token of a copy put onto the stack has haste: it wasn't cast")
	}
	if cast.Provenance.Caster != me.ID || cast.Provenance.FromZone != game.ZoneExile || !cast.Provenance.CastThisTurn {
		t.Errorf("the cast copy's token remembers %+v", cast.Provenance)
	}
}

// "When Zacama enters, if you cast it, untap all lands you control."
func TestZacamaCastAsACopyUntapsYourLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	tap := func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	}
	tap()
	spell := castCopiesCopyFromExile(t, g, me, "Zacama, Primal Calamity", "Creature — Dinosaur", "{6}{R}{G}{W}", "23270e4a-a222-4ffb-a946-d0e20d665187")
	castCopiesCast(t, g, me, spell)
	stackCopy := castCopiesStackCopy(t, g, me, spell)
	for i := 0; i < 6 && g.Stack.Contains(spell); i++ {
		if !g.Stack.Contains(stackCopy) {
			if c, _ := effectstest.BattlefieldCard(g, land); !c.Tapped {
				t.Fatal("the token of a copy put onto the stack untapped the lands: it wasn't cast")
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	for i := 0; i < 6 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if c, _ := effectstest.BattlefieldCard(g, land); c.Tapped {
		t.Error("the token of a copy you cast did not untap your lands")
	}
}

// "Each creature card you cast from exile enters with an additional +1/+1
// counter on it."
func TestStartingTownNPCCountsACastCopyOfACreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Starting Town NPC", "Creature — Human Peasant", "88309ff4-a49f-4a16-b3ac-4fc1710e5223", false)
	cast, stack := castCopiesPermanentTokens(t, g, me, "Ox", "Creature — Ox", "{3}{W}", "")
	if n := cast.Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("the cast copy's token has %d +1/+1 counters, want 1", n)
	}
	if n := stack.Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("the stack copy's token has %d +1/+1 counters, want 0", n)
	}
}

// "Whenever you cast a creature spell, that creature enters tapped and with a
// stun counter on it": the marks land on a spell that was cast.
func TestEntryMarksReachACastCopyAndNotAStackCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := castCopiesCopyFromExile(t, g, me, "Relic", "Artifact", "{3}{W}", "")
	castCopiesCast(t, g, me, spell)
	stackCopy := castCopiesStackCopy(t, g, me, spell)
	mark := func(id uuid.UUID) (tapped, counters bool) {
		g.WithWriteLock(func() {
			ref := game.ObjectRef{ID: id, Epoch: g.ObjectEpochForEffect(id)}
			tapped = g.MarkSpellEntersTappedForEffect(ref)
			counters = g.MarkSpellEntersWithCountersForEffect(ref, game.PromisedCounter{Kind: game.CounterStun, Count: 1})
		})
		return tapped, counters
	}
	if a, b := mark(stackCopy); a || b {
		t.Error("a copy put onto the stack was marked: it wasn't cast")
	}
	if a, b := mark(spell); !a || !b {
		t.Fatal("a copy that was cast could not be marked")
	}
	for i := 0; i < 4 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	tapped := 0
	for _, c := range castCopiesNamed(g, "Relic") {
		if c.Tapped && c.Counters[game.CounterStun] == 1 {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("%d tokens entered tapped with a stun counter, want 1", tapped)
	}
}

// "Whenever another creature you control enters, if it wasn't cast".
func TestRapidAugmenterIgnoresACastCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	aug := effectstest.PushCatalogPermanent(g, me.ID, "Rapid Augmenter", "Creature — Otter Artificer", "098a43e3-341d-4b27-8c17-ef5990e21b0a", false)
	castCopiesPermanentTokens(t, g, me, "Ox", "Creature — Ox", "{3}{W}", "")
	if c, _ := effectstest.BattlefieldCard(g, aug); c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("Rapid Augmenter has %d counters, want 1: only the stack copy wasn't cast", c.Counters[game.CounterPlusOne])
	}
}

// "Creatures played by your opponents enter tapped."
func TestUphillBattleTapsACastCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, opp.ID, "Uphill Battle", "Enchantment", "349a18bf-5c61-4fe6-a5e5-5e7cad6b4ba6", false)
	cast, stack := castCopiesPermanentTokens(t, g, me, "Ox", "Creature — Ox", "{3}{W}", "")
	if !cast.Tapped || stack.Tapped {
		t.Errorf("tapped: cast copy %v, stack copy %v; want only the cast copy", cast.Tapped, stack.Tapped)
	}
}

// "if a creature would enter and it wasn't cast, exile it instead".
func TestHallowedMoonlightLetsACastCopyEnter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		g.ExileUncastCreaturesAndTokensForEffect(uuid.New(), me.ID, g.UntilEndOfTurnDuration(), "Hallowed Moonlight")
	})
	spell := castCopiesCopyFromExile(t, g, me, "Ox", "Creature — Ox", "{3}{W}", "")
	castCopiesCast(t, g, me, spell)
	castCopiesStackCopy(t, g, me, spell)
	for i := 0; i < 4 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := len(castCopiesNamed(g, "Ox")); n != 1 {
		t.Errorf("%d tokens entered, want 1: only the copy that was cast", n)
	}
}

// "for each other spell cast this turn": the copy itself was the only one.
func TestStormEntityCastAsACopyIsNotAnotherSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cast, stack := castCopiesPermanentTokens(t, g, me, "Storm Entity", "Creature — Elemental", "{1}{R}", "6c3b9136-5e4b-4bb5-bef5-17887d7211dd")
	if cast.Counters[game.CounterPlusOne] != 0 || stack.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("counters: cast copy %d, stack copy %d; want 0 and 1",
			cast.Counters[game.CounterPlusOne], stack.Counters[game.CounterPlusOne])
	}
}

// CR 709.5d: the half that was cast is unlocked as the Room enters.
func TestARoomCastAsACopyEntersWithItsCastDoorUnlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	source := effectstest.B12Creature(g, me.ID, "Source", "Creature — Bear", 2, 2)
	card := effectstest.RoomsDCard(me.ID, "4f70b0ee-c24c-45fa-b878-9ba69266344f", "Smoky Lounge", "{2}{R}", "Misty Salon", "{3}{U}", "R")
	g.Exile.PushTop(card)
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: source})
		if err := (effects.CopyAndCast{Cards: []uuid.UUID{card.InstanceID}, Free: true}).Apply(ctx); err != nil {
			t.Fatal(err)
		}
	})
	copies := effectstest.CardCopies(g)
	if len(copies) != 1 {
		t.Fatalf("%d copies, want 1", len(copies))
	}
	if err := g.CastSpell(me.ID, copies[0].InstanceID, game.CastSpellParams{FromZone: "exile", Face: 1}); err != nil {
		t.Fatal(err)
	}
	effectstest.RoomsDSettle(t, g, me.ID)
	rooms := castCopiesNamed(g, "Misty Salon")
	if len(rooms) != 1 || !effects.IsToken(rooms[0]) || rooms[0].Unlocked != game.DoorRightUnlocked {
		t.Fatalf("the Room token is %+v, want Misty Salon's door unlocked", rooms)
	}
	if n := effectstest.RoomsDCountNamed(g, "Spirit"); n != 1 {
		t.Errorf("%d Spirits, want 1: unlocking the door as it enters triggers it", n)
	}
}

// A copy of an Aura that was cast is attached to its target once.
func TestAnAuraCastAsACopyIsAttachedToItsTargetOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	spell := castCopiesCopyFromExile(t, g, me, "Pacifism", "Enchantment — Aura", "{1}{W}", "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330")
	castCopiesCast(t, g, me, spell, game.TargetRef{Kind: game.TargetCard, ID: bear})
	effectstest.PassPriorityAroundTable(t, g)
	auras := castCopiesNamed(g, "Pacifism")
	if len(auras) != 1 || !auras[0].IsAttachedTo(bear) {
		t.Fatalf("Pacifism's token: %+v, want it attached to the Bear", auras)
	}
	attached := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventAttach && ev.CardID == auras[0].InstanceID {
			attached++
		}
	}
	if attached > 1 {
		t.Errorf("attached %d times", attached)
	}
}
