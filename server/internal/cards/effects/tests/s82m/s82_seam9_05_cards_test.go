package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_05_cards_test.go — S82 GAP9 seam S9-05 (#6479), batch h012:
// commanders and companions II.

const s905Keeper = "f337f906-50d8-4367-a761-df6282045722"

func TestS905CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s905Keeper: "The Keeper of Kaldra",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- The Keeper of Kaldra -----------------------------------------------------

func s905KaldraCollection(t *testing.T) {
	t.Helper()
	prev := game.OutsideCollection
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{
		effectstest.DbCard("Helm of Kaldra", "Legendary Artifact — Equipment", "38a3c87f-006e-4fc2-8c67-77b5bbb0471f"),
		effectstest.DbCard("Shield of Kaldra", "Legendary Artifact — Equipment", "4fdd570f-dbe0-486f-9843-f77f80956307"),
		effectstest.DbCard("Sword of Kaldra", "Legendary Artifact — Equipment", "35f63c60-b0a1-459d-bf51-a8549fb06930"),
	}}
	t.Cleanup(func() { game.OutsideCollection = prev })
}

func s905CompanionNames(p *game.Player) []string {
	var out []string
	for _, c := range p.CompanionCards() {
		out = append(out, c.Name)
	}
	return out
}

func TestS905TheKeeperOfKaldraAddsTheThreeCompanionsOnlyTheFirstTime(t *testing.T) {
	s905KaldraCollection(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	keeper := effectstest.EnterFromHand(t, g, me.ID, "The Keeper of Kaldra", "Legendary Creature — Human Warrior", s905Keeper)
	effectstest.PassPriorityAroundTable(t, g)
	if names := s905CompanionNames(me); len(names) != 3 {
		t.Fatalf("companions %v, want Helm, Shield and Sword of Kaldra", names)
	}
	// Each is taken on its own for {3}, in the main phase with an empty
	// stack (CR 116.2g).
	helm := me.CompanionCards()[0].InstanceID
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.PerformSpecialAction(me.ID, helm, game.SpecialActionCompanion, game.SpecialActionParams{}); err != nil {
		t.Fatalf("take a Kaldra companion: %v", err)
	}
	if !me.Hand.Contains(helm) || len(me.CompanionCards()) != 2 {
		t.Fatalf("after taking one: in hand %v, %d still waiting", me.Hand.Contains(helm), len(me.CompanionCards()))
	}
	// The ability has resolved this game: the same card entering again
	// (a new object, CR 400.7) adds nothing.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, keeper); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, keeper); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if names := s905CompanionNames(me); len(names) != 2 {
		t.Errorf("companions %v after it entered again, want the two left and no more", names)
	}
}

func TestS905TheKeeperOfKaldraGivesYourCreaturesNamedKaldraHexproof(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Keeper of Kaldra", "Legendary Creature — Human Warrior", s905Keeper, 3, 3)
	mine := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Kaldra", TypeLine: "Legendary Token Creature — Avatar", Power: 4, Toughness: 4})
	other := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Kaldra", TypeLine: "Legendary Token Creature — Avatar", Power: 4, Toughness: 4})
	g.BumpLayerVersionForTest()
	for id, want := range map[uuid.UUID]bool{mine: true, other: false, theirs: false} {
		if got := effectstest.HasEffectiveKeyword(t, g, id, "hexproof"); got != want {
			t.Errorf("hexproof on %v = %v, want %v", id, got, want)
		}
	}
}
