package testsav

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// blank_test.go — _____ (S82 GAP12, #6479): "{1}: This card's name becomes
// the card name of your choice. Activate anywhere, anytime."

const blankOracle = "4e536142-4ebe-4062-887b-5dd123c41d39"

func blankCard(owner uuid.UUID) game.Card {
	c := game.NewCard("_____", owner)
	c.OracleID = blankOracle
	c.TypeLine = "Creature — Shapeshifter"
	c.ManaCost = "{1}{U}"
	c.Power, c.Toughness = 1, 1
	c.Colors = []string{"U"}
	return c
}

// blankActivate sends activate_ability for _____'s row as `p` would, through
// the dispatcher, so the priority gate is the real one.
func blankActivate(g *game.Game, p *game.Player, card uuid.UUID) error {
	idx := 0
	params, _ := json.Marshal(map[string]any{"source_card_id": card.String(), "ability_index": idx, "strict": true})
	return actions.Dispatch(g, actions.Action{Type: actions.TypeActivateAbility, Player: p.ID, Caller: p.ID, Params: params})
}

func blankCardNow(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c
}

func blankRequireNamed(t *testing.T, g *game.Game, id uuid.UUID, want string) {
	t.Helper()
	c := blankCardNow(t, g, id)
	if !game.CardNameMatches(c, want) {
		t.Errorf("CardNameMatches(%q) = false; names %v", want, game.NamesOf(c))
	}
	if game.CardNameMatches(c, "_____") {
		t.Errorf("the card still has its printed name; names %v", game.NamesOf(c))
	}
	if names := game.NamesOf(c); len(names) != 1 || names[0] != want {
		t.Errorf("NamesOf = %v, want [%s]", names, want)
	}
	if got := game.EffectiveNameOf(c); got != want {
		t.Errorf("effective name %q, want %q", got, want)
	}
}

func TestBlankIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(blankOracle)
	if !ok {
		t.Fatal("_____ is not registered")
	}
	if spec.Name != "_____" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// From deep in its owner's library, by a player who does not hold priority:
// the ability goes on the stack, its activator receives priority (CR
// 117.3c), the card is revealed (CR 602.2a), and the name it is given holds
// in the library and in every zone it goes to afterwards.
func TestBlankActivatesFromLibraryWithoutPriority(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	holder := g.Seats[g.Turn.PriorityHolder]
	me := g.Seats[(g.Turn.PriorityHolder+1)%len(g.Seats)]
	card := blankCard(me.ID)
	me.Library.PushBottom(card)
	effectstest.B06AddMana(me, "C")

	stack := len(g.StackMeta)
	if err := blankActivate(g, me, card.InstanceID); err != nil {
		t.Fatalf("activate from the library without priority: %v", err)
	}
	if len(g.StackMeta) != stack+1 {
		t.Fatalf("stack items %d -> %d, want one more", stack, len(g.StackMeta))
	}
	if g.Seats[g.Turn.PriorityHolder].ID != me.ID {
		t.Errorf("priority is with %s, want the activator (CR 117.3c)", g.Seats[g.Turn.PriorityHolder].Name)
	}
	if c := blankCardNow(t, g, card.InstanceID); !c.IsKnownTo(holder.ID) {
		t.Errorf("the card activated from a library was not revealed (CR 602.2a)")
	}
	if effectstest.PoolSize(g, me.ID) != 0 {
		t.Errorf("the {1} was not paid")
	}

	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Lightning Bolt")
	if !me.Library.Contains(card.InstanceID) {
		t.Fatalf("the card left the library")
	}
	blankRequireNamed(t, g, card.InstanceID, "Lightning Bolt")

	// A zone change keeps it: the card is the same card (not a CR 400.7
	// reset; the name is the card's own).
	for _, hop := range []struct{ from, to game.ZoneRef }{
		{game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}},
		{game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}},
		{game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}},
		{game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneBattlefield}},
	} {
		if err := g.MoveCardByID(hop.from, hop.to, card.InstanceID); err != nil {
			t.Fatalf("move %s -> %s: %v", hop.from.Kind, hop.to.Kind, err)
		}
		g.RunStateChecksForTest()
		blankRequireNamed(t, g, card.InstanceID, "Lightning Bolt")
	}
}

// A later activation replaces the earlier name (CR 613.7), here from the
// battlefield on the owner's own priority.
func TestBlankRenamesAgainOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.PriorityHolder]
	id := effectstest.PushCatalogPermanent(g, me.ID, "_____", "Creature — Shapeshifter", blankOracle, true)
	for _, name := range []string{"Grizzly Bears", "Shivan Dragon"} {
		effectstest.B06AddMana(me, "U")
		if err := blankActivate(g, me, id); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.ActNameFor(t, g, me.ID, name)
		g.RunStateChecksForTest()
		blankRequireNamed(t, g, id, name)
	}
	if c := blankCardNow(t, g, id); game.CardNameMatches(c, "Grizzly Bears") {
		t.Errorf("the earlier name is still one of its names")
	}
}

// "Anywhere" is every zone of the game a card can be in.
func TestBlankFunctionsFromEveryZone(t *testing.T) {
	spec, _ := effects.Lookup(blankOracle)
	want := []game.ZoneKind{game.ZoneBattlefield, game.ZoneHand, game.ZoneLibrary, game.ZoneGraveyard, game.ZoneExile, game.ZoneCommand, game.ZoneStack}
	if len(spec.Activated) != 1 || !spec.Activated[0].AnyTime {
		t.Fatalf("want one AnyTime row, got %+v", spec.Activated)
	}
	ab := game.ActivatedAbilityShape{Zones: spec.Activated[0].Zones}
	for _, z := range want {
		if !game.AbilityFunctionsFromZone(ab, z) {
			t.Errorf("does not function from the %s", z)
		}
	}
}

// From the hand, without priority, while another player's spell waits: the
// ability is the activator's to put on the stack, and the opponent may not
// activate the owner's card (CR 108.4).
func TestBlankFromHandOnlyByItsOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	holder := g.Seats[g.Turn.PriorityHolder]
	me := g.Seats[(g.Turn.PriorityHolder+2)%len(g.Seats)]
	card := blankCard(me.ID)
	me.Hand.PushTop(card)
	effectstest.B06AddMana(holder, "C")
	if err := blankActivate(g, holder, card.InstanceID); err == nil {
		t.Fatalf("another player activated the owner's _____ in hand")
	}
	effectstest.B06AddMana(me, "C")
	if err := blankActivate(g, me, card.InstanceID); err != nil {
		t.Fatalf("activate from hand without priority: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Island")
	blankRequireNamed(t, g, card.InstanceID, "Island")
}

// The ability is an ordinary one past the priority gate: no mana, no
// activation; and an ordinary activated ability still needs priority.
func TestBlankStillPaysAndOtherRowsStillNeedPriority(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[(g.Turn.PriorityHolder+1)%len(g.Seats)]
	card := blankCard(me.ID)
	me.Graveyard.PushTop(card)
	stack := len(g.StackMeta)
	if err := blankActivate(g, me, card.InstanceID); err == nil {
		t.Fatalf("activated with an empty pool")
	}
	if len(g.StackMeta) != stack {
		t.Fatalf("a refused activation left a stack item")
	}

	sorcerer := effectstest.PushCatalogPermanent(g, me.ID, "Prodigal Sorcerer", "Creature — Human Wizard", "5e961d15-5972-4e4b-9385-1cd7cd7c6bbe", false)
	params, _ := json.Marshal(map[string]any{"source_card_id": sorcerer.String(), "ability_index": 0,
		"targets": []map[string]any{{"kind": "player", "id": g.Seats[0].ID.String()}}})
	err := actions.Dispatch(g, actions.Action{Type: actions.TypeActivateAbility, Player: me.ID, Caller: me.ID, Params: params})
	if !errors.Is(err, actions.ErrNotPriorityHolder) {
		t.Errorf("an ordinary ability without priority: err %v, want ErrNotPriorityHolder", err)
	}
	if err := g.ActivateAnyTime(me.ID, sorcerer, 0, game.ActivateAbilityParams{}); !errors.Is(err, game.ErrNotAnyTime) {
		t.Errorf("ActivateAnyTime on an ordinary row: %v, want ErrNotAnyTime", err)
	}
}

// CR 201.4: the chosen name must be a card's in the Oracle card reference;
// anything else is refused and the prompt stays open.
func TestBlankNameMustBeACardName(t *testing.T) {
	prev := game.CardNameInReference
	game.CardNameInReference = func(name string) bool { return strings.EqualFold(name, "Lightning Bolt") }
	t.Cleanup(func() { game.CardNameInReference = prev })

	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.PriorityHolder]
	id := effectstest.PushCatalogPermanent(g, me.ID, "_____", "Creature — Shapeshifter", blankOracle, true)
	effectstest.B06AddMana(me, "U")
	if err := blankActivate(g, me, id); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
			prompt = c
		}
	}
	if prompt == nil || !prompt.OracleCardName {
		t.Fatalf("no Oracle card-name prompt: %+v", prompt)
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Bob the Card"); !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("a name no card has: err %v, want a refusal", err)
	}
	effectstest.ActNameFor(t, g, me.ID, "lightning bolt")
	g.RunStateChecksForTest()
	if c := blankCardNow(t, g, id); !game.CardNameMatches(c, "Lightning Bolt") {
		t.Errorf("names %v, want Lightning Bolt", game.NamesOf(c))
	}
}
