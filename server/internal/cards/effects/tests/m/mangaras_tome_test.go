package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const mangarasTomeOracle = "f515c691-07be-47ea-8bc0-46221eab8b46"

func TestMangarasTomeIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(mangarasTomeOracle)
	if !ok || spec.Name != "Mangara's Tome" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// tomeTable casts the Tome, picks five library cards for its pile and
// returns the game, the player, the Tome and the five picked.
func tomeTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var picks []uuid.UUID
	for _, name := range []string{"Pile A", "Pile B", "Pile C", "Pile D", "Pile E"} {
		picks = append(picks, effectstest.TopOfLibrary(me, name, "Sorcery", "{1}"))
	}
	for _, name := range []string{"Stay 1", "Stay 2", "Stay 3"} {
		effectstest.TopOfLibrary(me, name, "Instant", "{1}")
	}
	tome := effectstest.RfdHandCard(me, "Mangara's Tome", "Artifact — Book", "{5}", mangarasTomeOracle, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	if err := g.CastSpell(me.ID, tome, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Tome: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, picks...)
	return g, me, tome, picks
}

// The five cards are exiled face down, linked to the Tome; the library
// keeps the rest.
func TestMangarasTomeExilesAFaceDownPile(t *testing.T) {
	g, me, tome, picks := tomeTable(t)
	for _, id := range picks {
		c := effectstest.CardInExile(t, g, id)
		if !c.FaceDown || c.ExiledWith.ID != tome {
			t.Fatalf("%s: face down %v, linked to %s", c.Name, c.FaceDown, c.ExiledWith.ID)
		}
	}
	for _, id := range picks {
		if me.Library.Contains(id) {
			t.Fatalf("a picked card is still in the library")
		}
	}
}

// {2}: the next draw this turn is replaced by the pile's top card going to
// hand (not a draw); the draw after it is an ordinary draw.
func TestMangarasTomeReplacesTheNextDrawFromThePile(t *testing.T) {
	g, me, tome, picks := tomeTable(t)
	var pile []uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.ExiledWith.ID == tome {
			pile = append(pile, c.InstanceID)
		}
	}
	if len(pile) != len(picks) {
		t.Fatalf("pile holds %d, want %d", len(pile), len(picks))
	}
	top := pile[len(pile)-1]
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.P7Activate(t, g, me, tome, 0, game.ActivateAbilityParams{})
	libTop := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	draws := len(g.DrawnThisTurn[me.ID])
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(top) {
		t.Fatal("the top card of the pile is not in hand")
	}
	if me.Hand.Contains(libTop) || len(g.DrawnThisTurn[me.ID]) != draws {
		t.Fatal("a card was drawn")
	}
	for _, c := range me.Hand.Cards {
		if c.InstanceID == top && c.FaceDown {
			t.Error("the card is still face down in hand")
		}
	}
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("second draw: %v", err)
	}
	if !me.Hand.Contains(libTop) {
		t.Fatal("the second draw was replaced too")
	}
}

// The replacement lasts this turn only.
func TestMangarasTomeReplacementEndsThisTurn(t *testing.T) {
	g, me, tome, _ := tomeTable(t)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.P7Activate(t, g, me, tome, 0, game.ActivateAbilityParams{})
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("advance into the next turn: %v", err)
	}
	hand := me.Hand.Size()
	libTop := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(libTop) || me.Hand.Size() != hand+1 {
		t.Fatal("the replacement outlived its turn")
	}
}
