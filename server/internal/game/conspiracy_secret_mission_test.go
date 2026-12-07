package game

import (
	"testing"
)

// conspiracy_secret_mission_test.go — the Secret Mission seam
// (conspiracy_secret_mission.go): the secret pregame choice, and the reveal
// that turns the conspiracy face down for good.

const pregameMission = "test-pregame-secret-mission"

func TestSecretMissionIsChosenBeforeTheDealAndKeptSecret(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{
		pregameMission: {Pregame: &ConspiracyPregame{SecretMission: []string{"A.", "B.", "C."}}},
	})
	g := pregameGame(t, pregameConspiracy("Mission", pregameMission))
	me, opp := g.Seats[0], g.Seats[1]
	if me.Hand.Size() != 0 || opp.Hand.Size() != 0 {
		t.Fatal("a hand was dealt before the secret choice")
	}
	pick := openPick(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 3 || pick.PickThen != secretMissionChosen.key {
		t.Fatalf("the secret mission pick: %+v", pick)
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatalf("choose: %v", err)
	}
	if me.Hand.Size() == 0 {
		t.Fatal("the deal did not go on after the choice")
	}
	c := g.ConspiraciesOf(me.ID)[0]
	if c.FaceDown || c.SecretChoice != "B." || c.SecretChoiceBy != me.ID {
		t.Fatalf("face down %v, choice %q by %v", c.FaceDown, c.SecretChoice, c.SecretChoiceBy)
	}
	g.mu.Lock()
	word, ok := g.SecretMissionOf(me.ID, c.InstanceID)
	_, oppOK := g.SecretMissionOf(opp.ID, c.InstanceID)
	g.mu.Unlock()
	if !ok || word != "B." || oppOK {
		t.Fatalf("SecretMissionOf: %q %v, the opponent's %v", word, ok, oppOK)
	}
	// A face-up conspiracy offers no hidden agenda reveal.
	if RevealAgendaOffer(c) != nil {
		t.Fatal("a face-up mission offers reveal_agenda")
	}

	// The reveal: shown to the table, then face down, known to its owner
	// alone, and done for good.
	g.mu.Lock()
	done := g.CompleteSecretMissionForEffect(me.ID, c.InstanceID)
	again := g.CompleteSecretMissionForEffect(me.ID, c.InstanceID)
	g.mu.Unlock()
	if !done || again {
		t.Fatalf("complete: %v, again: %v", done, again)
	}
	c = g.ConspiraciesOf(me.ID)[0]
	if !c.FaceDown || c.FaceDownKind != FaceDownConspiracy || c.IsKnownTo(opp.ID) || !c.IsKnownTo(me.ID) {
		t.Fatalf("after the reveal: face down %v (%s)", c.FaceDown, c.FaceDownKind)
	}
	revealed := false
	for _, ev := range g.Events {
		if ev.Kind == EventRevealCards && ev.CardID == c.InstanceID && ev.Label == "Mission — secret mission revealed: B." {
			revealed = true
		}
	}
	if !revealed {
		t.Fatal("the choice was not revealed to the table")
	}
	// CR 702.106c is hidden agenda's: a completed mission is not turned
	// back up.
	if RevealAgendaOffer(c) != nil {
		t.Fatal("a completed mission offers reveal_agenda")
	}
}

// Dropped unanswered, the mission stores nothing and the deal goes on.
func TestSecretMissionUnansweredStoresNothing(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{
		pregameMission: {Pregame: &ConspiracyPregame{SecretMission: []string{"A.", "B.", "C."}}},
	})
	g := pregameGame(t, pregameConspiracy("Mission", pregameMission))
	me := g.Seats[0]
	g.mu.Lock()
	if err := secretMissionAnswered(g, OptionPicked{Chooser: me.ID, Carry: nil, Index: -1}); err != nil {
		t.Fatalf("answer: %v", err)
	}
	g.mu.Unlock()
	if c := g.ConspiraciesOf(me.ID)[0]; c.SecretChoice != "" {
		t.Fatalf("an unanswered mission stored %q", c.SecretChoice)
	}
}
