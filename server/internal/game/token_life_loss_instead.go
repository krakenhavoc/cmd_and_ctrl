package game

import (
	"fmt"

	"github.com/google/uuid"
)

// token_life_loss_instead.go — S11-05 (#6479, ADR 0239): a token-creation
// replacement that asks a question per token it replaces.
//
//	The No Mana Bard  "If a player would create a Treasure token, instead
//	                   an opponent of your choice loses 2 life."
//
// The owner's Q27 reading (docs/rulings/un-readings.md): the replacement is
// per Treasure, so each Treasure the instruction would create is not
// created and an opponent chosen for that Treasure loses 2 life (three
// Treasures at once: three choices, 6 life in all).
//
//	CR 614.1a  "Effects that use the word 'instead' are replacement
//	            effects."
//	CR 616.1   the affected player (the one creating the tokens) orders
//	           this against a doubler; the generic ordering prompt asks it.
//
// # The window that waits
//
// The replacement takes the matching tokens off the creation as it
// applies, then the choices are made one Treasure at a time. With one
// opponent (or a chooser who has left) nothing is asked. Otherwise the
// creation event is frozen (Game.frozenEntries, the slot every "pause, then
// resume the event" frame uses, entry_roll.go and damage_roll.go) and the
// controller is asked "which opponent" as a keyed option pick
// (engine/token-life-loss-opponent). Each answer is a life change whose
// keyed tail (engine/token-life-loss-lost) asks for the next Treasure, so a
// life replacement that itself pauses (a CR 616 ordering prompt) is waited
// on too. When every Treasure has its loss, the frozen creation thaws and
// the rest of its window runs: the other tokens are created and the
// caller's continuation is told what was made. Nothing is a func on the
// Game; the frame, the prompt and the tails are data, so a table waiting
// on any of them is a restore point.
//
// A chain that asks nothing settles inside the offer: its last tail finds
// the creation frozen but not yet waiting, marks it settled, and the offer
// goes on with the live event.
//
// A window that cannot pause (mustSettleNow) takes the first opponent in
// turn order for each Treasure: the replacement is not a "may", and
// skipping it would create Treasures the card replaces.

// TokenLifeLossInstead is "if a player would create a <Subtype> token,
// instead an opponent of your choice loses <Life> life", per token. Data
// on a ReplacementEffect (ReplacementEffect.TokenLifeLossInstead), whose
// AppliesTo names the creations it replaces; the choice is the effect's
// controller's.
type TokenLifeLossInstead struct {
	// Subtype is the token subtype replaced ("Treasure").
	Subtype string
	// Life is what the chosen opponent loses for each token.
	Life int
}

// The chain's keys. On-disk identities: never renamed, never reused.
const (
	tokenLifeLossOpponentKey = "engine/token-life-loss-opponent"
)

var (
	tokenLifeLossOpponentThen OptionPickThen
	tokenLifeLossLostTail     TailRef
	// tokenLifeLossStepDoor and tokenLifeLossSettleDoor are the chain's
	// first step and a life change, reached through variables set in
	// init: the apply-loop calling them directly would close a package
	// initialization cycle through every tail registered at package level
	// (entry_roll.go's entryRollDoor is the precedent).
	tokenLifeLossStepDoor   func(g *Game, evID ReplacementEventID, chooser, source uuid.UUID, remaining, life int) error
	tokenLifeLossSettleDoor func(g *Game, source, player uuid.UUID, delta int) error
)

func init() {
	tokenLifeLossStepDoor = (*Game).tokenLifeLossStepLocked
	tokenLifeLossSettleDoor = (*Game).ChangePlayerLifeForEffect
	tokenLifeLossOpponentThen = RegisterOptionPickThen(tokenLifeLossOpponentKey, tokenLifeLossOpponentAnswered)
	tokenLifeLossLostTail = RegisterTail("engine/token-life-loss-lost", tokenLifeLossLost)
}

// takeReplacedTokens removes every token of the spec's subtype from
// the creation and reports how many there were.
func takeReplacedTokens(ev *ReplacementEvent, spec *TokenLifeLossInstead) int {
	n := 0
	for i := range ev.TokenGroups {
		grp := &ev.TokenGroups[i]
		if grp.Count > 0 && grp.Template.HasSubtype(spec.Subtype) {
			n += grp.Count
			grp.Count = 0
		}
	}
	return n
}

// offerTokenLifeLossLocked applies the replacement. Returns true when a
// question is now open and the caller must bail with
// errReplacementPending.
//
// Caller must hold g.mu (write).
func (g *Game) offerTokenLifeLossLocked(ev *ReplacementEvent, chosen activeReplacement) bool {
	g.markReplacementAppliedLocked(ev, chosen.id)
	return g.tokenLifeLossLocked(ev, chosen, ev.mustSettleNow)
}

// tokenLifeLossLocked is the offer's body; `settle` is a window that
// cannot pause. The effect is already marked applied.
//
// Caller must hold g.mu (write).
func (g *Game) tokenLifeLossLocked(ev *ReplacementEvent, chosen activeReplacement, settle bool) bool {
	spec := chosen.effect.TokenLifeLossInstead
	if spec == nil || ev.Canceled || ev.Kind != RepEventCreateTokens {
		return false
	}
	n := takeReplacedTokens(ev, spec)
	if n <= 0 || spec.Life <= 0 {
		return false
	}
	chooser := g.entryChoicePlayerLocked(ev, chosen)
	var source uuid.UUID
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	if settle {
		for range n {
			if opps := g.entryControllerCandidatesLocked(chooser); len(opps) > 0 {
				if err := tokenLifeLossSettleDoor(g, source, opps[0], -spec.Life); err != nil {
					g.EmitEvent(Event{Kind: EventEffectError, Source: source, ErrorMsg: err.Error()})
				}
			}
		}
		return false
	}
	g.freezeEntryChoiceLocked(ev, chosen)
	if err := tokenLifeLossStepDoor(g, ev.ID, chooser, source, n, spec.Life); err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, Source: source, ErrorMsg: err.Error()})
	}
	f := g.takeFrozenEntryLocked(ev.ID)
	if f == nil || f.ev.entryRolls != nil {
		// Settled inside the offer: the live event goes on.
		return false
	}
	f.ev.entryRollWaits = true
	g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), f)
	return true
}

// tokenLifeLossStepLocked handles the next of `remaining` tokens: one
// opponent loses `life`, chosen by `chooser` when there is a choice. With
// none left, the creation resumes.
//
// Caller must hold g.mu (write).
func (g *Game) tokenLifeLossStepLocked(evID ReplacementEventID, chooser, source uuid.UUID, remaining, life int) error {
	opps := g.entryControllerCandidatesLocked(chooser)
	if remaining <= 0 || len(opps) == 0 {
		return g.tokenLifeLossDoneLocked(evID)
	}
	if len(opps) == 1 || g.chooserGoneLocked(chooser) {
		return g.tokenLifeLossLoseLocked(evID, chooser, source, opps[0], remaining, life)
	}
	options := make([]ChoiceOption, 0, len(opps))
	for _, id := range opps {
		options = append(options, ChoiceOption{Label: g.playerNameLocked(id)})
	}
	label := "A token would be created"
	if c, ok := g.LookupCardForEffect(source); ok {
		label = c.Name
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:    chooser,
		FromPlayer: chooser,
		Source:     source,
		Question:   fmt.Sprintf("%s — instead of a token, choose an opponent to lose %d life (%d left).", label, life, remaining),
		Options:    options,
		ThenKey:    tokenLifeLossOpponentThen,
		Carry:      opps,
		Nums:       []int{int(evID), remaining, life},
	})
	return nil
}

// tokenLifeLossLoseLocked makes `opp` lose the life for one token; its
// tail goes on to the next.
//
// Caller must hold g.mu (write).
func (g *Game) tokenLifeLossLoseLocked(evID ReplacementEventID, chooser, source, opp uuid.UUID, remaining, life int) error {
	return g.ChangePlayerLifeKeyedForEffect(source, opp, -life, KeyedTail{
		Ref: tokenLifeLossLostTail, Player: chooser, Source: source,
		N: int(evID), Nums: []int{remaining - 1, life},
	})
}

// tokenLifeLossOpponentAnswered is the "which opponent" answer.
// Unanswered (the chooser has left), the first opponent in turn order.
func tokenLifeLossOpponentAnswered(g *Game, r OptionPicked) error {
	if len(r.Nums) < 3 || len(r.Carry) == 0 {
		return nil
	}
	evID, remaining, life := ReplacementEventID(r.Nums[0]), r.Nums[1], r.Nums[2]
	opp := r.Carry[0]
	if r.Index >= 0 && r.Index < len(r.Carry) {
		opp = r.Carry[r.Index]
	}
	return g.tokenLifeLossLoseLocked(evID, r.Chooser, r.Source, opp, remaining, life)
}

// tokenLifeLossLost is the life change's tail: the next token.
func tokenLifeLossLost(g *Game, o TailOutcome) error {
	t := o.Tail
	if len(t.Nums) < 2 {
		return g.tokenLifeLossDoneLocked(ReplacementEventID(t.N))
	}
	return g.tokenLifeLossStepLocked(ReplacementEventID(t.N), t.Player, t.Source, t.Nums[0], t.Nums[1])
}

// tokenLifeLossDoneLocked ends the chain: a creation still inside its
// offer is marked settled; one that waited is thawed and resumed.
//
// Caller must hold g.mu (write).
func (g *Game) tokenLifeLossDoneLocked(evID ReplacementEventID) error {
	frozen := g.takeFrozenEntryLocked(evID)
	if frozen == nil {
		return nil
	}
	if !frozen.ev.entryRollWaits {
		frozen.ev.entryRolls = []int{}
		g.frozenEntries = append(append([]*replacementResumeFrame(nil), g.frozenEntries...), frozen)
		return nil
	}
	ev, _ := g.thawEntryChoiceLocked(frozen)
	ev.entryRollWaits = false
	return g.continueEntryAfterChoiceLocked(ev)
}
