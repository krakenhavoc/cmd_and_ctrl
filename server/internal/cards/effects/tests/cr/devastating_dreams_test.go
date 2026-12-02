package testscr

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const devastatingDreamsOracle = "18994c4c-9b5d-4b58-a5c3-646fbc92f9c7"

// devastatingDreamsHand empties the active seat's hand and fills it with
// n known cards, then puts Devastating Dreams in it, at the main phase.
func devastatingDreamsHand(t *testing.T, g *game.Game, n int) (*game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	var cards []uuid.UUID
	for i := 0; i < n; i++ {
		cards = append(cards, effectstest.HandCardOf(g, me, "Filler", "Sorcery", "{5}", ""))
	}
	spell := effectstest.HandCardOf(g, me, "Devastating Dreams", "Sorcery", "{R}{R}", devastatingDreamsOracle)
	effectstest.AdvanceToMain(t, g)
	return me, spell, cards
}

func devastatingDreamsLands(g *game.Game, id uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == id && c.IsLand() {
			n++
		}
	}
	return n
}

// X = 2: two of the three other cards in hand are discarded at random as
// the cost is paid, then each player sacrifices two lands of their choice
// and every creature takes 2 damage.
func TestDevastatingDreamsDiscardsXAtRandomThenSweeps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell, cards := devastatingDreamsHand(t, g, 3)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var mine []uuid.UUID
	for i := 0; i < 3; i++ {
		mine = append(mine, effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"}))
	}
	effectstest.PushLands(g, opp.ID, 1)
	big := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 3, 3)
	small := effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	graveyard := me.Graveyard.Size()
	effectstest.ApaMana(me, "R", "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 2, Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if got := me.Hand.Size(); got != 1 {
		t.Fatalf("hand holds %d cards after paying, want 1: two of three discarded", got)
	}
	discarded := 0
	for _, id := range cards {
		if me.Graveyard.Contains(id) {
			discarded++
		}
	}
	if discarded != 2 || me.Graveyard.Size() != graveyard+2 {
		t.Errorf("%d of the hand cards are in the graveyard (size %d → %d), want 2", discarded, graveyard, me.Graveyard.Size())
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, mine[:2]...)
	effectstest.PassPriorityAroundTable(t, g)
	if devastatingDreamsLands(g, me.ID) != 1 || devastatingDreamsLands(g, opp.ID) != 0 {
		t.Errorf("lands left: me %d (want 1), opponent %d (want 0)", devastatingDreamsLands(g, me.ID), devastatingDreamsLands(g, opp.ID))
	}
	if _, ok := effectstest.BattlefieldCard(g, small); ok {
		t.Error("the 2/2 survived 2 damage")
	}
	if got := effectstest.DamageMarkedOn(g, big); got != 2 {
		t.Errorf("the 3/3 has %d damage, want 2", got)
	}
}

// An X larger than the rest of the hand can't be paid (CR 118.3): the
// cast is refused and nothing is discarded.
func TestDevastatingDreamsRefusesAnXTheHandCannotPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell, _ := devastatingDreamsHand(t, g, 2)
	effectstest.ApaMana(me, "R", "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 3, Strict: true}); err == nil {
		t.Fatal("cast at X=3 with two other cards in hand was accepted")
	}
	if !me.Hand.Contains(spell) || me.Hand.Size() != 3 {
		t.Errorf("hand size %d after the refusal, want 3 with the spell still in it", me.Hand.Size())
	}
	// Named discards are not a way to pay it: the engine picks.
	other := me.Hand.Cards[0].InstanceID
	if other == spell {
		other = me.Hand.Cards[1].InstanceID
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 1, DiscardIDs: []uuid.UUID{other}, Strict: true}); err == nil {
		t.Error("a cast naming its own discard was accepted")
	}
}

// X = 0 discards nothing and does nothing.
func TestDevastatingDreamsAtZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell, _ := devastatingDreamsHand(t, g, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "R", "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast at X=0: %v", err)
	}
	if me.Hand.Size() != 2 {
		t.Errorf("hand size %d, want 2: X=0 discards nothing", me.Hand.Size())
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bear); got != 0 {
		t.Errorf("the Bear has %d damage at X=0", got)
	}
}

// The client asks for X and picks nothing: the cost view demands X
// without discard_x, and the card's x_max is the rest of the hand.
func TestDevastatingDreamsViewAsksForXOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell, _ := devastatingDreamsHand(t, g, 3)
	v := protocol.ViewOfGameFor(g, me.ID.String())
	var card *protocol.CardView
	for _, s := range v.Seats {
		for i := range s.Hand.Cards {
			if s.Hand.Cards[i].InstanceID == spell.String() {
				card = &s.Hand.Cards[i]
			}
		}
	}
	if card == nil || card.AdditionalCost == nil {
		t.Fatalf("view = %+v, want an additional cost", card)
	}
	ac := card.AdditionalCost
	if !ac.DemandsX || ac.DiscardX || ac.DiscardCards != 0 || ac.DiscardOptions != nil {
		t.Errorf("cost view %+v: want demands_x and nothing to pick", ac)
	}
	if card.XMax == nil || *card.XMax != 3 {
		t.Errorf("x_max = %v, want 3", card.XMax)
	}
}

// The bot's move list offers a cast the engine accepts.
func TestDevastatingDreamsIsOfferedToTheBotLegally(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell, _ := devastatingDreamsHand(t, g, 3)
	effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "R", "R")
	var move *legal.Move
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeCastSpell && m.Source == spell {
			m := m
			move = &m
		}
	}
	if move == nil {
		t.Fatal("the enumerator offers no Devastating Dreams cast")
	}
	var p struct {
		XValue     int      `json:"x_value"`
		DiscardIDs []string `json:"discard_ids"`
	}
	if err := json.Unmarshal(move.Params, &p); err != nil {
		t.Fatalf("move params: %v", err)
	}
	if p.XValue < 1 || p.XValue > 3 || len(p.DiscardIDs) != 0 {
		t.Fatalf("move announces X=%d with discards %v", p.XValue, p.DiscardIDs)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: p.XValue, Strict: true}); err != nil {
		t.Fatalf("the enumerated move is refused: %v", err)
	}
	if me.Hand.Size() != 3-p.XValue {
		t.Errorf("hand %d after X=%d", me.Hand.Size(), p.XValue)
	}
}
