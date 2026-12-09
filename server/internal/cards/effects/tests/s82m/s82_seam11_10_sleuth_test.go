package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_10_sleuth_test.go — The Good Time Sleuth (S82 GAP11 seam S11-10,
// #6479): a shuffled face-down pile manifested, a granted turn-face-up cost
// and a secret choice applied as the chosen creature is turned face up.

const s1110SleuthOracle = "3ee92331-5c48-4941-997b-11229298fca7"

func TestS1110SleuthIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, s1110SleuthOracle, "The Good Time Sleuth")
}

type s1110SleuthTable struct {
	g                 *game.Game
	me, opp           *game.Player
	sleuth, bear, top uuid.UUID
	token             uuid.UUID
	faceDown, blood   []uuid.UUID
	prompt            *game.PendingChoice
}

func s1110SleuthEnters(t *testing.T) *s1110SleuthTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	s := &s1110SleuthTable{g: g, me: me, opp: opp}
	bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	g.Battlefield.PushTop(bear)
	s.bear = bear.InstanceID
	s.token = effectstest.PushToken(g, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	s.top = effectstest.SeedLibraryTop(me, "Top Spell", "Sorcery", "{1}")
	sl := game.Card{InstanceID: uuid.New(), Name: "The Good Time Sleuth", TypeLine: "Legendary Creature — Human?", ManaCost: "{3}{W}{B}",
		OracleID: s1110SleuthOracle, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(sl)
	s.sleuth = sl.InstanceID
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, s.sleuth); err != nil {
		t.Fatalf("enter the Sleuth: %v", err)
	}
	for i := 0; i < 8 && s.prompt == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == me.ID {
				s.prompt = c
			}
		}
		if s.prompt == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller != me.ID {
			continue
		}
		if c.FaceDown {
			s.faceDown = append(s.faceDown, c.InstanceID)
		}
		if c.IsToken() && c.Name == "Blood" {
			s.blood = append(s.blood, c.InstanceID)
		}
	}
	return s
}

func TestS1110SleuthManifestsThePileAndMakesBlood(t *testing.T) {
	s := s1110SleuthEnters(t)
	if len(s.faceDown) != 3 {
		t.Fatalf("%d face-down creatures, want the top card, the Bear and the Sleuth", len(s.faceDown))
	}
	if len(s.blood) != 3 {
		t.Errorf("%d Blood tokens, want 3", len(s.blood))
	}
	if !effectstest.OnBattlefieldByID(s.g, s.token) {
		t.Error("the token creature was exiled")
	}
	for _, id := range []uuid.UUID{s.bear, s.sleuth, s.top} {
		if effectstest.OnBattlefieldByID(s.g, id) && !slices.Contains(s.faceDown, id) {
			t.Errorf("card %v is still face up on the battlefield", id)
		}
	}
	for _, id := range s.faceDown {
		c, _ := s.g.LookupCardForEffect(id)
		eff := c.Effective()
		if eff.Power != 2 || eff.Toughness != 2 || c.FaceDownKind != game.FaceDownManifested {
			t.Errorf("a pile card is %d/%d %q, want a manifested 2/2", eff.Power, eff.Toughness, c.FaceDownKind)
		}
		if c.KnownBy[s.opp.ID] {
			t.Error("an opponent knows a manifested card")
		}
	}
	if s.prompt == nil || len(s.prompt.ChooseCards) != 3 {
		t.Fatalf("no secret choice over the three: %+v", s.prompt)
	}
}

// s1110TurnUp activates the granted ability of `id`, paying with a Blood.
func s1110TurnUp(t *testing.T, s *s1110SleuthTable, id uuid.UUID, blood uuid.UUID) {
	t.Helper()
	if err := s.g.ActivateCatalogAbility(s.me.ID, id, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{blood}}); err != nil {
		t.Fatalf("Sacrifice a Blood: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, s.g)
}

// s1110CreatureCardAmong is the face-down creature whose card is a creature
// card other than `not` (so it can be turned face up, CR 701.40g).
func s1110CreatureCardAmong(s *s1110SleuthTable, not uuid.UUID) uuid.UUID {
	for _, id := range s.faceDown {
		c, _ := s.g.LookupCardForEffect(id)
		if id != not && (c.Name == "Bear" || c.Name == "The Good Time Sleuth") {
			return id
		}
	}
	return uuid.Nil
}

func TestS1110SleuthTheSecretChoiceBecomesA5x5BlackDemon(t *testing.T) {
	s := s1110SleuthEnters(t)
	if s.prompt == nil {
		t.Fatal("no secret choice")
	}
	chosen := s1110CreatureCardAmong(s, uuid.Nil)
	other := s1110CreatureCardAmong(s, chosen)
	if err := s.g.ResolveChooseCards(s.prompt.ID, s.me.ID, []uuid.UUID{chosen}); err != nil {
		t.Fatalf("secretly choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, s.g)
	c, _ := s.g.LookupCardForEffect(chosen)
	if eff := c.Effective(); eff.Power != 2 || len(eff.Colors) != 0 {
		t.Fatalf("the secret showed while face down: %d/%d %v", eff.Power, eff.Toughness, eff.Colors)
	}

	s1110TurnUp(t, s, other, s.blood[0])
	c, _ = s.g.LookupCardForEffect(other)
	if c.FaceDown {
		t.Fatal("the other creature was not turned face up")
	}
	if eff := c.Effective(); eff.Power == 5 || slices.Contains(eff.Subtypes, "Demon") {
		t.Errorf("an unchosen creature became a Demon: %d/%d %v", eff.Power, eff.Toughness, eff.Subtypes)
	}
	if effectstest.OnBattlefieldByID(s.g, s.blood[0]) {
		t.Error("the Blood was not sacrificed")
	}

	s1110TurnUp(t, s, chosen, s.blood[1])
	c, _ = s.g.LookupCardForEffect(chosen)
	eff := c.Effective()
	if c.FaceDown || eff.Power != 5 || eff.Toughness != 5 || !slices.Equal(eff.Colors, []string{"B"}) || !slices.Equal(eff.Subtypes, []string{"Demon"}) {
		t.Errorf("the chosen creature is %d/%d %v %v (face down %v), want a 5/5 black Demon", eff.Power, eff.Toughness, eff.Colors, eff.Subtypes, c.FaceDown)
	}
}

// The ability costs a Blood: with none, it can't be activated.
func TestS1110SleuthsGrantedAbilityNeedsABlood(t *testing.T) {
	s := s1110SleuthEnters(t)
	if err := s.g.ResolveChooseCards(s.prompt.ID, s.me.ID, []uuid.UUID{s.faceDown[0]}); err != nil {
		t.Fatalf("secretly choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, s.g)
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.faceDown[0], 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{s.token}}); err == nil {
		t.Error("the ability was paid with a creature that is not a Blood")
	}
}
