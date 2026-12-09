package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conductive_current_test.go — S82 GAP11 k003 (seam S11-03, #6479).

const (
	k003ConductiveCurrentOracle = "e99b0bf8-054a-4fa6-ad67-58ccb7cba004"
	k003LightningBoltOracle     = "4457ed35-7c10-48c8-9776-456485fdf070"
)

func k003HandCard(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: "{R}", Owner: p.ID, Controller: p.ID})
	return id
}

func k003Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 10 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func TestK003ConductiveCurrentIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(k003ConductiveCurrentOracle)
	if !ok || spec.Name != "Conductive Current" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Conductive Current: %+v, registered %v", spec, ok)
	}
}

// The sweep deals 3 to each creature; the chosen instant then deals 2 more
// whenever it deals noncombat damage, to a player and to a creature, while an
// ungranted copy of the same card in hand still deals its printed 3.
func TestK003ConductiveCurrentSweepsThenTheChosenSpellDealsTwoMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	small := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 3, 3)
	big := effectstest.B12Creature(g, opp.ID, "Their Giant", "Creature — Giant", 5, 5)
	bolt := k003HandCard(me, "Lightning Bolt", "Instant", k003LightningBoltOracle)
	plainBolt := k003HandCard(me, "Lightning Bolt", "Instant", k003LightningBoltOracle)
	bear := k003HandCard(me, "Grizzly Bears", "Creature — Bear", "")
	effectstest.CastCatalogSpell(t, g, "Conductive Current", "Sorcery", k003ConductiveCurrentOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil || slices.Contains(p.ChooseCards, bear) || !slices.Contains(p.ChooseCards, bolt) || !slices.Contains(p.ChooseCards, plainBolt) {
		t.Fatalf("prompt %+v; want the two instants and not the creature card", p)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bolt)
	k003Settle(t, g, me.ID)
	if g.Battlefield.Contains(small) {
		t.Error("the 3/3 survived 3 damage")
	}
	if !g.Battlefield.Contains(big) {
		t.Fatal("the 5/5 died to 3 damage")
	}

	// The granted Bolt at the opponent: 3 plus 2.
	before := opp.Life
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("CastSpell granted Bolt: %v", err)
	}
	k003Settle(t, g, me.ID)
	if got := before - opp.Life; got != 5 {
		t.Errorf("the granted Bolt dealt %d to a player, want 5", got)
	}

	// The plain Bolt still deals 3: the grant is that one card's.
	before = opp.Life
	if err := g.CastSpell(me.ID, plainBolt, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("CastSpell plain Bolt: %v", err)
	}
	k003Settle(t, g, me.ID)
	if got := before - opp.Life; got != 3 {
		t.Errorf("the plain Bolt dealt %d, want 3", got)
	}

	// Back to hand and cast again at the damaged 5/5 (3 damage marked this
	// turn): the grant is perpetual, so it follows the card through the
	// graveyard, and the Bolt now deals 5 to a permanent.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, bolt); err != nil {
		t.Fatalf("return the Bolt: %v", err)
	}
	healthy := effectstest.B12Creature(g, opp.ID, "Their Other Giant", "Creature — Giant", 5, 5)
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: healthy}}}); err != nil {
		t.Fatalf("CastSpell granted Bolt again: %v", err)
	}
	k003Settle(t, g, me.ID)
	if g.Battlefield.Contains(healthy) {
		t.Error("the granted Bolt did not deal 5 to an undamaged 5/5")
	}
}
