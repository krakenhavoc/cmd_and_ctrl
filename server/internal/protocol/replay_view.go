package protocol

import (
	"slices"
	"strings"
)

// replay_view.go is what a player or a spectator may read of a stored replay
// line (#7948). The file holds the unfiltered view as JSON, and JSON drops
// the unexported fields FilterViewFor redacts by: who knows a card, which
// name a log line used, which prompt row is about a hidden card. For a card
// that is safe, because a card nobody is said to know is hidden. For the two
// things below it is not: with nothing to say they are secret, they would be
// sent as they were written.
//
// So what the frame itself does not prove to be public is taken as hidden. A
// replay line may say less than the viewer's live line did, never more, and a
// file written by an older server reads by the same rule. Nothing more is
// stored to do better.

// FilterReplayViewFor is FilterViewFor for a view decoded from a stored
// replay. It is never the admin's unfiltered view, which is the file as it
// is: an empty viewerID gets what a spectator gets.
func FilterReplayViewFor(v GameView, viewerID string) GameView {
	if viewerID == "" {
		viewerID = SpectatorViewerID
	}
	v.Log = replayLogOf(&v)
	v.PendingChoices = replayChoicesOf(v.PendingChoices)
	return FilterViewFor(v, viewerID)
}

// replayChoicesOf marks every replacement-order row as one about a hidden
// card (#7555): the mark is not in the file, so any of them may be.
// filterPendingChoices then leaves the words to the chooser alone.
func replayChoicesOf(src []PendingChoiceView) []PendingChoiceView {
	out := slices.Clone(src)
	for i := range out {
		if len(out[i].ReplacementOptions) == 0 {
			continue
		}
		opts := slices.Clone(out[i].ReplacementOptions)
		for j := range opts {
			opts[j].hidden = true
		}
		out[i].ReplacementOptions = opts
	}
	return out
}

// replayLogOf gives the entries of a decoded log the render inputs
// redactLogForViewer works from. A card the frame shows in public is known
// to every seat. Any other card is known to none, so its name goes, and with
// it everything the live log drops with a name.
//
// An entry that names no card keeps its text: the live log sends that same
// text to everybody. A kind not in replayLogKinds keeps none of its words.
func replayLogOf(v *GameView) []LogEvent {
	if len(v.Log) == 0 {
		return nil
	}
	seats := newLogNameResolver(v, nil)
	public := replayPublicNames(v)
	everySeat := allSeatKnowers(v)
	out := make([]LogEvent, len(v.Log))
	for i, e := range v.Log {
		seats.resolve(&e)
		words := replayLogKinds[e.Kind]
		if words == replayWordsUnknown {
			out[i] = replayWithheldEntry(e)
			continue
		}
		if words == replayWordsTold && e.Target == "" {
			out[i] = e
			continue
		}
		// Set for every entry, as if the card had been found, so that an
		// ability's or a counter's card_id goes with the name.
		e.cardFound = true
		switch e.Kind {
		case LogTrigger, LogActivate:
			e.ability = true
		case LogResolve, LogFizzle:
			// projectAbilityItem: a spell's line has no label.
			e.ability = e.Label != ""
		}
		cardName, cardPublic := public[e.CardID]
		targetName, targetPublic := public[e.Target]
		if e.CardID != "" && e.Target != "" && cardPublic != targetPublic {
			// The line is written again with one of its two names. The
			// frame has the card's name now, so it is used only where the
			// line already said it.
			cardPublic = cardPublic && strings.Contains(e.Text, cardName)
			targetPublic = targetPublic && strings.Contains(e.Text, targetName)
		}
		if e.CardID != "" {
			e.cardName = replayHiddenName
			if cardPublic {
				e.cardName, e.cardKnowers = cardName, everySeat
			}
		}
		if e.Target != "" {
			e.targetName = replayHiddenName
			if targetPublic {
				e.targetName, e.targetKnowers = targetName, everySeat
			}
		}
		out[i] = e
	}
	return out
}

// replayHiddenName stands for a name the reader may not have. It has no
// knowers, so redactLogForViewer drops it and writes the line again without
// it: it is never sent.
const replayHiddenName = "a card this replay does not name"

// replayWithheldEntry is an entry with nothing left but when it happened and
// who did it.
func replayWithheldEntry(e LogEvent) LogEvent {
	return LogEvent{
		Seq: e.Seq, Kind: e.Kind, Turn: e.Turn, Round: e.Round, Batch: e.Batch, Seat: e.Seat,
		Text: nameOr(e.actorName, "The game") + ": not shown in this replay",
	}
}

// replayPublicNames is the name of every card the frame shows face up in a
// public zone, by instance ID. Every seat knows such a card, with one
// exception: a commander in the command zone can be secret until it is first
// cast (game/secret_commanders.go), and the file does not say whether it is.
func replayPublicNames(v *GameView) map[string]string {
	out := map[string]string{}
	add := func(c *CardView) {
		if c.InstanceID != "" && c.Name != "" && !c.FaceDown && c.FaceDownKind == "" {
			out[c.InstanceID] = c.Name
		}
	}
	addZone := func(z ZoneView) {
		for i := range z.Cards {
			add(&z.Cards[i])
		}
	}
	addZone(v.Battlefield)
	addZone(v.Stack)
	addZone(v.Exile)
	addZone(v.PhasedOut)
	for _, p := range v.Seats {
		addZone(p.Graveyard)
		for i := range p.Command.Cards {
			if c := &p.Command.Cards[i]; !c.IsCommander {
				add(c)
			}
		}
		if p.Companion != nil {
			add(p.Companion)
		}
	}
	return out
}

// replayWords is what an entry's words are made of, for a replay.
type replayWords int

const (
	// replayWordsUnknown (the zero value) withholds the line.
	replayWordsUnknown replayWords = iota
	// replayWordsByCard: the entry's own card, its target and facts the
	// whole table was told. The words about the two cards go with them.
	replayWordsByCard
	// replayWordsTold: a plane, a phenomenon or a scheme, named to the
	// whole table as it was turned up. Its card is in no zone the log's
	// names are read from, so the live line is the same for everybody.
	replayWordsTold
)

// replayLogKinds is what replayLogOf can account for. A new kind is added
// here once that has been checked (TestEveryLogKindSaysNoMoreInAReplay asks
// for it); until then, and for a kind this server does not know, a replay
// withholds the line.
var replayLogKinds = map[LogKind]replayWords{
	LogStep:                   replayWordsByCard,
	LogCast:                   replayWordsByCard,
	LogResolve:                replayWordsByCard,
	LogFizzle:                 replayWordsByCard,
	LogCounter:                replayWordsByCard,
	LogZone:                   replayWordsByCard,
	LogDraw:                   replayWordsByCard,
	LogMill:                   replayWordsByCard,
	LogDiscard:                replayWordsByCard,
	LogSearch:                 replayWordsByCard,
	LogLife:                   replayWordsByCard,
	LogDamage:                 replayWordsByCard,
	LogAttack:                 replayWordsByCard,
	LogBlock:                  replayWordsByCard,
	LogNoBlocks:               replayWordsByCard,
	LogToken:                  replayWordsByCard,
	LogAttach:                 replayWordsByCard,
	LogSacrifice:              replayWordsByCard,
	LogExert:                  replayWordsByCard,
	LogEnlist:                 replayWordsByCard,
	LogAttackTax:              replayWordsByCard,
	LogEliminated:             replayWordsByCard,
	LogGameOver:               replayWordsByCard,
	LogWinPrevented:           replayWordsByCard,
	LogReveal:                 replayWordsByCard,
	LogRoll:                   replayWordsByCard,
	LogFlip:                   replayWordsByCard,
	LogOpeningRoll:            replayWordsByCard,
	LogStartingPlayer:         replayWordsByCard,
	LogTableRoll:              replayWordsByCard,
	LogChooseColor:            replayWordsByCard,
	LogChooseType:             replayWordsByCard,
	LogChooseName:             replayWordsByCard,
	LogChooseOption:           replayWordsByCard,
	LogChoosePlayer:           replayWordsByCard,
	LogChooseController:       replayWordsByCard,
	LogChooseCards:            replayWordsByCard,
	LogRingTempted:            replayWordsByCard,
	LogVote:                   replayWordsByCard,
	LogVoteSecret:             replayWordsByCard,
	LogVotesRevealed:          replayWordsByCard,
	LogClash:                  replayWordsByCard,
	LogClashWon:               replayWordsByCard,
	LogAnyPlayerPaid:          replayWordsByCard,
	LogAnyPlayerDeclined:      replayWordsByCard,
	LogControl:                replayWordsByCard,
	LogSpecialAction:          replayWordsByCard,
	LogPlaneswalk:             replayWordsTold,
	LogChaosEnsues:            replayWordsByCard,
	LogEncounter:              replayWordsTold,
	LogSetInMotion:            replayWordsTold,
	LogAbandonScheme:          replayWordsTold,
	LogSpecialize:             replayWordsByCard,
	LogUnspecialize:           replayWordsByCard,
	LogPlanarReveal:           replayWordsTold,
	LogCompanionRevealed:      replayWordsByCard,
	LogActivateAcross:         replayWordsByCard,
	LogTrigger:                replayWordsByCard,
	LogActivate:               replayWordsByCard,
	LogCycle:                  replayWordsByCard,
	LogLoop:                   replayWordsByCard,
	LogAutoAnswer:             replayWordsByCard,
	LogTriggersOrdered:        replayWordsByCard,
	LogCounters:               replayWordsByCard,
	LogCountCapped:            replayWordsByCard,
	LogScry:                   replayWordsByCard,
	LogSurveil:                replayWordsByCard,
	LogDiscover:               replayWordsByCard,
	LogManifestDread:          replayWordsByCard,
	LogSagaChapter:            replayWordsByCard,
	LogClassLevel:             replayWordsByCard,
	LogDoorUnlocked:           replayWordsByCard,
	LogDoorLocked:             replayWordsByCard,
	LogRoomFullyUnlocked:      replayWordsByCard,
	LogSettings:               replayWordsByCard,
	LogAwaySeat:               replayWordsByCard,
	LogTableVote:              replayWordsByCard,
	LogIdleClose:              replayWordsByCard,
	LogSpawn:                  replayWordsByCard,
	LogConjure:                replayWordsByCard,
	LogTokenCard:              replayWordsByCard,
	LogTransform:              replayWordsByCard,
	LogFlipPermanent:          replayWordsByCard,
	LogMeld:                   replayWordsByCard,
	LogMutate:                 replayWordsByCard,
	LogDayNight:               replayWordsByCard,
	LogCitysBlessing:          replayWordsByCard,
	LogEnduringStory:          replayWordsByCard,
	LogVenture:                replayWordsByCard,
	LogDungeonCompleted:       replayWordsByCard,
	LogMonarch:                replayWordsByCard,
	LogHeadChef:               replayWordsByCard,
	LogInitiative:             replayWordsByCard,
	LogSpeed:                  replayWordsByCard,
	LogPhaseOut:               replayWordsByCard,
	LogPhaseIn:                replayWordsByCard,
	LogStorm:                  replayWordsByCard,
	LogTurnFaceDown:           replayWordsByCard,
	LogTurnFaceUp:             replayWordsByCard,
	LogExtraTurn:              replayWordsByCard,
	LogExtraTurnSkipped:       replayWordsByCard,
	LogTurnSkip:               replayWordsByCard,
	LogTurnSkipped:            replayWordsByCard,
	LogExtraPhase:             replayWordsByCard,
	LogTurnEnded:              replayWordsByCard,
	LogGameRestarted:          replayWordsByCard,
	LogMatchGame:              replayWordsByCard,
	LogPlayerControlScheduled: replayWordsByCard,
	LogPlayerControlBegan:     replayWordsByCard,
	LogPlayerControlEnded:     replayWordsByCard,
	LogStickerPlaced:          replayWordsByCard,
}
