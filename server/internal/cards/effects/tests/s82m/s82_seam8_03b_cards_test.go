package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_03b_cards_test.go — S82 GAP8 batches g011 and g012 (#6479) on
// seam S8-03: copies of catalog cards chosen by a quality. Each test plays
// the real catalog entry with a small pool installed (s803Install).

const (
	s803bBarge = "e110cb22-e984-4975-bba0-3882f7e32850"
	s803bQueen = "690ea8d5-679e-4367-92ed-2a331cf1ce02"
)

func s803bRegistered() map[string]string {
	return map[string]string{
		s803bBarge: "The Wizardly Barge",
		s803bQueen: "The Queen of Wolves",
	}
}

func TestS803bCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range s803bRegistered() {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// s803bLegal is a pool card legal in the named formats.
type s803bFactsPool struct {
	s803Pool
	legal map[string][]string
}

func (p s803bFactsPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := p.s803Pool.CatalogCardFacts()
	for i := range out {
		out[i].Legal = p.legal[out[i].OracleID]
	}
	return out
}

// s803bInstallLegal installs a pool whose cards carry legalities.
func s803bInstallLegal(t *testing.T, legal map[string][]string, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s803bFactsPool{s803Pool: s803Pool{cards: cards}, legal: legal}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

// --- The Wizardly Barge -----------------------------------------------------

func TestS803bWizardlyBargeCopiesATournamentLegalWizardAsItAttacks(t *testing.T) {
	s803bInstallLegal(t, map[string][]string{
		"pool-wizard": {"vintage", "commander"},
		"pool-banned": {"commander"},
	},
		s803Card("pool-wizard", "Pool Wizard", "Creature — Human Wizard", "{1}{U}", 1, 3),
		s803Card("pool-banned", "Banned Wizard", "Creature — Human Wizard", "{1}{U}", 5, 5),
		s803Card("pool-rogue", "Pool Rogue", "Creature — Human Rogue", "{1}{U}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	barge := effectstest.B12Push(g, me.ID, "The Wizardly Barge", "Legendary Kindred Artifact — Wizard Vehicle", s803bBarge, 3, 5)
	crew := effectstest.B12Creature(g, me.ID, "Crewer", "Creature — Human", 1, 1)
	wiz := effectstest.B12Creature(g, me.ID, "Some Wizard", "Creature — Human Wizard", 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, wiz); p != 2 {
		t.Errorf("another Wizard has power %d, want 2", p)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.CrewBy(t, g, me.ID, barge, crew)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, barge)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Wizard" {
		t.Fatalf("tokens %v; want one Pool Wizard (the only tournament-legal Wizard creature)", toks)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 2 {
		t.Errorf("the Wizard token has power %d, want 2 (1 and the Barge's +1)", p)
	}
}

// --- The Queen of Wolves ----------------------------------------------------

func TestS803bQueenOfWolvesMakesATappedAttackingWolfCopy(t *testing.T) {
	s803Install(t,
		s803Card("pool-wolf", "Pool Wolf", "Creature — Wolf", "{1}{G}", 2, 2),
		s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	queen := effectstest.B12Push(g, me.ID, "The Queen of Wolves", "Legendary Creature — Wolf Noble", s803bQueen, 5, 5)
	were := effectstest.B12Creature(g, me.ID, "A Werewolf", "Creature — Human Werewolf", 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, were); p != 2 {
		t.Errorf("a Werewolf has power %d, want 2", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, queen); p != 5 {
		t.Errorf("the Queen pumps herself: power %d", p)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, queen)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	s803bAnswerAttackPick(t, g, me.ID, opp.Name)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Wolf" {
		t.Fatalf("tokens %v; want one Pool Wolf", toks)
	}
	if !toks[0].Tapped {
		t.Error("the Wolf token is not tapped")
	}
	if d := toks[0].AttackingTarget; d != opp.ID {
		t.Errorf("the Wolf token attacks %v, want %v", d, opp.ID)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 3 {
		t.Errorf("the Wolf token has power %d, want 3", p)
	}
}

// s803bAnswerAttackPick answers an open "choose what it is attacking" pick
// with the defender labelled `label`, when one is open (a single choice is
// not asked).
func s803bAnswerAttackPick(t *testing.T, g *game.Game, who uuid.UUID, label string) {
	t.Helper()
	open := false
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == who {
				open = true
			}
		}
	})
	if open {
		s803PickOptionLabelled(t, g, who, label)
		effectstest.FrSettle(t, g)
	}
}
