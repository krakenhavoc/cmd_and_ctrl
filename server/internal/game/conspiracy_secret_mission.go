package game

import (
	"slices"

	"github.com/google/uuid"
)

// conspiracy_secret_mission.go — the Secret Mission conspiracies of the
// Mystery Booster 2 playtest cards (Marchesa's Surprise Party):
//
//	"(Start the game with this conspiracy face up in the command zone.
//	 Before the game, secretly choose one of the following. During your
//	 end step, if you meet the condition, you may reveal your choice and
//	 turn this card face down. When you do, collect the reward.)"
//
// The choice is a pregame prompt (ConspiracyPregame.SecretMission), asked
// as the conspiracy goes into the command zone; the deal waits for it as
// it waits for a hidden agenda's name. The answer is the conspiracy's
// Card.SecretChoice, which no view projects and no event names
// (secret_choice.go), so the table learns only that a choice was made.
// The reveal is CompleteSecretMissionForEffect: the choice is shown to the
// table and the card turned face down, where it has no characteristics
// (CR 315.5b) and so does nothing more. It is not a hidden agenda, so the
// reveal_agenda special action never turns it back up (RevealAgendaOffer).

// secretMissionChosen stores the owner's answer on the conspiracy (Carry[0])
// and lets the waiting deal go on. Dropped unanswered (its owner left), it
// stores nothing. An on-disk key: never renamed, never reused.
var secretMissionChosen OptionPickThen

func init() {
	secretMissionChosen = RegisterOptionPickThen("conspiracy/pre-deal-secret-mission", secretMissionAnswered)
}

func secretMissionAnswered(g *Game, r OptionPicked) error {
	if r.Option != nil && len(r.Carry) > 0 && r.Index >= 0 && r.Index < len(r.Words) {
		if c := g.conspiracyByIDLocked(r.Carry[0]); c != nil {
			c.SecretChoice = r.Words[r.Index]
			c.SecretChoiceBy = r.Chooser
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// queueSecretMissionLocked asks the owner of the conspiracy c to secretly
// choose one of its conditions before the opening hand is drawn. The
// options are the card's printed text; only the answer is secret.
func (g *Game) queueSecretMissionLocked(c Card, conditions []string) {
	opts := make([]ChoiceOption, len(conditions))
	for i, w := range conditions {
		opts[i] = ChoiceOption{Label: w}
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  c.Owner,
		Source:   c.InstanceID,
		Question: c.Name + ": before the game, secretly choose one of the following",
		Options:  opts,
		ThenKey:  secretMissionChosen,
		Carry:    []uuid.UUID{c.InstanceID},
		Words:    slices.Clone(conditions),
	})
}

// SecretMissionOf is the condition the owner of the face-up Secret Mission
// conspiracy `id` secretly chose, and whether there is one to complete: the
// card is a face-up conspiracy in `owner`'s command zone and its owner
// chose. Caller must hold g.mu.
func (g *Game) SecretMissionOf(owner, id uuid.UUID) (string, bool) {
	c := g.conspiracyByIDLocked(id)
	if c == nil || c.FaceDown || c.Owner != owner || c.SecretChoice == "" || c.SecretChoiceBy != owner {
		return "", false
	}
	return c.SecretChoice, true
}

// CompleteSecretMissionForEffect is "reveal your choice and turn this card
// face down": the chosen condition is shown to every player, and the
// conspiracy turns face down, so its abilities stop (CR 315.5b) and only
// its owner may look at it (CR 315.7). Reports whether it was done: false
// when the card is no longer a face-up Secret Mission of `owner` with a
// choice (it was completed already).
//
// Caller must hold g.mu (write).
func (g *Game) CompleteSecretMissionForEffect(owner, id uuid.UUID) bool {
	word, ok := g.SecretMissionOf(owner, id)
	if !ok {
		return false
	}
	c := g.conspiracyByIDLocked(id)
	g.EmitEvent(Event{
		Kind:    EventRevealCards,
		Actor:   owner,
		CardID:  c.InstanceID,
		Label:   c.Name + " — secret mission revealed: " + word,
		OldZone: ZoneCommand,
	})
	c.SetFaceDown(FaceDownConspiracy)
	c.ClearKnown()
	c.AddKnower(owner)
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return true
}
