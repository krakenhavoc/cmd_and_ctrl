package protocol

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// log_event_kind_gate_test.go — #984. The public log's coverage of the
// engine's event kinds is one `switch ev.Kind` in projectEvent, and
// nothing makes a new kind pass through it.
//
// The bug that produced this file: `EventColorChosen` (#742),
// `EventCreatureTypeChosen` (S26) and `EventPlayerChosen` (#1007) each
// record a CR 105.4 / CR 614.12 answer that is made OUT LOUD at the
// table, each landed with a card, a view field and a test — and none
// of the three reached the log, so "Ian chose green for Coldsteel
// Heart" was a fact the table never saw written down. Two of them sat
// unlogged for two sprints. Nothing failed: the default arm of a
// switch is a silence, and a silence that should be a line looks
// exactly like a silence that should be a silence.
//
// So this test reads the kinds and the switch straight out of the
// source — the mechanism `TestEveryReplacementEventKindIsSwitchedOn`
// (internal/game/replacement_kind_gate_test.go) and
// `TestEveryChoiceKindIsClassifiedAndEnumerated`
// (internal/legal/choice_gate_test.go) already use — and fails the
// moment an EventKind is declared that projectEvent neither narrates
// nor is listed below as a deliberate silence.
//
// The silence list is the point as much as the arms are. The log is
// the table's memory and a policy's history (ADR 0033 §4); "the log
// says nothing about this" is a decision, and a decision belongs in
// writing next to the reason for it.

// Shared reasons. A kind whose silence is its own argument gets its
// own string below instead.
const (
	silentAlreadyToldAsAZoneMove = "the LogZone entry for the same motion already says it — one fact, one line"
	silentStepSpine              = "the step is one LogStep line; these are the harvester's per-step hooks and would say it a second time"
	silentManaBookkeeping        = "mana is pool bookkeeping, read off the mana display and not the history; one turn emits dozens"
	silentServerDiagnostic       = "a server diagnostic, not something a player at the table observed"
	silentBoardStateIsVisible    = "the resulting board state is on the wire and the table reads it there; a line per change would bury the ones that matter"
	silentImpliedByAnotherLine   = "implied by a line the log already emits for the same action"
)

// silentEventKinds is every game.EventKind projectEvent deliberately
// drops, and why. Adding a kind here is a decision to keep the table
// uninformed about it; make it on purpose.
//
// Six of the entries this table shipped with were gaps rather than
// decisions — a control change and a counter landing are both things a
// player announces out loud — and #1021 turned those eight kinds into
// eight arms, which is what the list is FOR: they were visible in one
// place instead of being invisible in the default arm of a switch. The
// rows that remain are the ones whose silence survived being read.
var silentEventKinds = map[string]string{
	"EventBeginGame": "the game begins as the mulligan window closes (S82 GAP7 f228, ADR 0232); the table is told by the start and the opening-hand lines, and the event exists for \"at the beginning of the game\" (a vanguard's), whose own LogTrigger line follows",
	"EventFight":     "fight participation is consumed by triggers; the resolving ability and resulting damage already have log entries",
	// --- already told, by another line -------------------------------
	"EventForage":          "the payment itself is the line: the three cards' exile or the Food's sacrifice (#5184, CR 701.61a); the event exists for \"whenever you forage\" (Corpseberry Cultivator), whose own LogTrigger line follows",
	"EventWaterbend":       "the payment itself is the line: the mana and the taps (#5276, CR 701.67c); the event exists for \"whenever you waterbend\" (Avatar Aang), whose own LogTrigger line follows",
	"EventEarthbend":       "the animation and the counters are the lines (#5276, CR 701.66b); the event exists for \"whenever you earthbend\" (Avatar Aang), whose own LogTrigger line follows",
	"EventFirebend":        "the firebending trigger's resolution and its mana are the lines (#5276, CR 702.189b); the event exists for \"whenever you firebend\" (Avatar Aang), whose own LogTrigger line follows",
	"EventAirbend":         "the exiles themselves are the lines (#5276, CR 701.65b); the event exists for \"whenever you airbend\" (Avatar Aang), whose own LogTrigger line follows",
	"EventWallTimerEnded":  "the timer's marker on PlayerView.timers shows it has run out (S8-20, #6479); the event exists for \"when it runs out\" (Noyd, Keeper of the Void), whose own LogTrigger line follows",
	"EventAugment":         "the augment ability's own activation and resolution are the lines, and the combined creature's new name shows what it became (S7-09, #6479); the event exists for \"whenever you augment\" (Surgeon General Commander), whose own LogTrigger line follows",
	"EventProliferate":     "the counters themselves are the lines (#5653, CR 701.34a); the event exists for \"whenever you proliferate\" (Ezuri, Stalker of Spheres; Scheming Aspirant), whose own LogTrigger line follows",
	"EventCollectEvidence": "the exiles themselves are the lines (#5223, CR 701.59a); the event exists for \"whenever you collect evidence\" (Evidence Examiner, Surveillance Monitor), whose own LogTrigger line follows",
	"EventWarpExiled":      "the warp exile itself is the line: the card's move to exile (CR 702.185a); the event exists for \"whenever a card is exiled because it was warped\" (Frie, Displaced in Time, S82 gap7 f058, #6479), whose own LogTrigger line follows",
	"EventEchoPaid":        "the payment itself is the line: the mana spent, the discard or the sacrifice (ADR 0108 §5); the event exists for Shah of Naar Isle's trigger, whose own line follows",
	// #6188: the same reading as echo's, on both sides. Paying is the
	// mana, the discard or the sacrifice the payment itself logs;
	// declining is the sacrifice that follows (CR 702.24a). The events
	// exist for the triggers that watch them (Balduvian Fallen,
	// Hibernation's End, Heart of Bogardan, Thought Lash), whose own
	// LogTrigger lines follow.
	"EventCumulativeUpkeepPaid":    "the payment itself is the line (the mana spent, or the non-mana payment); the event exists for \"whenever this permanent's cumulative upkeep is paid\", whose own LogTrigger line follows",
	"EventCumulativeUpkeepNotPaid": "the sacrifice that follows is the line (CR 702.24a); the event exists for \"when a player doesn't pay this permanent's cumulative upkeep\", whose own LogTrigger line follows",
	"EventDamagePrevented":         "prevented damage is the damage line that is not written; the event is the context a prevention follow-up body is handed (ADR 0107 §6) and what a CR 615.13 \"whenever damage is prevented\" trigger watches (#2047), whose LogTrigger line is what the table sees",
	"EventLibraryShuffled":         "the search line (\"searched … and shuffled\") or the plain shuffle's line is what the table sees (#6215); the event exists for \"whenever a player shuffles\" (Psychogenic Probe, Psychic Surgery, Cosi's Trickster), whose own LogTrigger line follows",
	"EventConcede":                 "the EventPlayerEliminated that follows it (Label \"concede\") is the one line a concession writes (ADR 0057 Decision 1)",
	"EventETB":                     silentAlreadyToldAsAZoneMove,
	// ADR 0207: opening an Attraction is the LogZone line of the card
	// entering from the command zone; rolling to visit is the die-roll
	// line just before it; a visit is the LogTrigger line of the visit
	// ability it triggers.
	"EventAttractionOpened": silentAlreadyToldAsAZoneMove,
	"EventRollToVisit":      "the LogRoll line of the d6 it rolled is the same fact, written one event earlier",
	// S8-04 (#6479): a reroll or an increase in a dice roll's modify window.
	"EventDieModified":     "the LogRoll line written once the window closes shows the die's final result; the event is what \"once each turn\" reads",
	"EventClaimPrize":      "the visit ability's own LogTrigger line names the Attraction and its prize's actions are the lines; the event is what \"whenever you claim the prize\" watches",
	"EventVisitAttraction": "the visit ability's own LogTrigger line names the Attraction; the event is what that trigger watches",
	// Contraptions (#6479 S7-08): assembling is the LogZone line of the
	// card entering from the command zone; a crank is the LogTrigger line
	// of the crank ability it triggers.
	"EventContraptionAssembled": silentAlreadyToldAsAZoneMove,
	"EventCrankContraption":     "the crank ability's own LogTrigger line names the Contraption; the event is what that trigger watches",
	"EventLTB":                  silentAlreadyToldAsAZoneMove,
	// EventDiscardCard left this list with #4445: since #650 a discard
	// emits it INSTEAD of a zone move, so the zone line this row said
	// told it was never written, and a discard had no line. It is a
	// LogDiscard line now, which the client's discard cue reads.
	"EventBecomesTarget":    "the cast or activation line already named the spell; targeting is announce-time bookkeeping the stack view carries",
	"EventTriggerPlaced":    "the trigger was already a LogTrigger line when it was queued, and the stack view shows it placed; the kind exists for abilities that trigger on a triggered ability going on the stack (Aboleth Spawn, #4092)",
	"EventAbilityCopied":    "a copy of an ability is a stack item the table is looking at, and whatever made it (a Strionic Resonator, a Rings of Brighthearth) is a log line of its own; the kind exists for abilities that trigger on one going on the stack (Grip of Chaos, #4050)",
	"EventTargetsChosen":    "the cast, activation, trigger or change of targets it accompanies is already a log line naming the targets; the kind exists for abilities that trigger on a player choosing targets (Psychic Battle, #6228)",
	"EventSpellCopied":      "the copy is a spell on the stack the table is looking at, and whatever made it (a storm trigger, a Twincast) is a log line of its own; the kind exists for magecraft (CR 207.2c)",
	"EventBecomesBlocked":   "the LogBlock entry for the blocker is the same fact from the other side",
	"EventAttacksUnblocked": "the declaration's LogBlock lines (or its LogNoBlocks line) already say which attackers nothing blocked; the kind exists for abilities that trigger on another creature attacking and not being blocked (Stinkdrinker Bandit)",
	"EventVotesFinished":    "every ballot is already a LogVote line as it is cast (ADR 0146), or a secret vote's LogVotesRevealed line just before it (ADR 0180), and a \"whenever players finish voting\" ability is a LogTrigger line when it is queued; the event exists for those triggers' ballots",
	// EventTrigger left this list with ADR 0119 §5: a trigger is a
	// LogTrigger line when it is queued, and EventActivateAbility (#1184)
	// a LogActivate line, or LogActivateAcross when a player reaches
	// across to another player's permanent (ADR 0106 §1).
	"EventKeywordAction": silentImpliedByAnotherLine,
	"EventExplored":      "every step of an explore is already a line: the reveal, the land's move to hand, the +1/+1 counter and the card's move to the graveyard (CR 701.44a); the event exists for \"whenever a creature you control explores\" triggers (#2720)",
	"EventInvestigate":   "the Clue token's creation is already a line (CR 701.16a); the event exists for \"whenever you investigate\" triggers (Erdwal Illuminator, #5425), whose own LogTrigger line follows",
	"EventSeek":          "the sought cards' moves out of the library are already lines, and the cards stay hidden as a draw's do; the event exists for \"whenever you seek one or more cards\" triggers (Vexyr, Ich-Tekik's Heir, S8-30), whose own LogTrigger line follows",
	"EventDevoured":      "the devour's sacrifice is already a line (CR 702.82a); the event exists for \"whenever a creature you control is devoured\" triggers (Kresh the Bloodbraided Avatar, S8-30), whose own LogTrigger line follows",
	"EventGiftGiven":     "the gift's own effect (the card drawn, the token created) is already a line; the event exists for \"whenever you give a gift\" triggers (Jolly Gerbils, #4467)",
	"EventExploited":     "the sacrifice is already a line (CR 702.110b); the event exists for \"whenever a creature you control exploits\" triggers (Skull Skaab, #5676), whose own LogTrigger line follows",
	"EventMentored":      "the +1/+1 counter is already a line (CR 702.134a); the event exists for \"whenever equipped creature mentors a creature\" triggers (Aegis of the Legion, #5932), whose own LogTrigger line follows",
	"EventConnived":      "every step of a connive is already a line: the draw, the discard and the +1/+1 counter (CR 701.50a); the event exists for \"whenever a creature you control connives\" triggers (#4641)",

	// --- the step spine ----------------------------------------------
	"EventTurnBegan":           "the first EventStepBegan announces the same boundary to the table; this kind exists for engine consumers after per-turn resets",
	"EventStepTransition":      silentStepSpine,
	"EventExtraTurnBegin":      "a replacement-watch sentinel that nothing emits (#2529): a skipped turn is a LogExtraTurnSkipped line and a turn that began is the step spine",
	"EventBeginUpkeep":         silentStepSpine,
	"EventBeginDrawStep":       silentStepSpine,
	"EventBeginPrecombatMain":  silentStepSpine,
	"EventTeammateBeginCombat": silentStepSpine,
	"EventBeginEndStep":        silentStepSpine,

	// --- mana --------------------------------------------------------
	"EventManaAdded":           silentManaBookkeeping,
	"EventManaSpent":           silentManaBookkeeping,
	"EventManaPoolEmptied":     silentManaBookkeeping,
	"EventManaAbilityResolved": "a mana ability resolving is the mana it added, read off the mana display (CR 605.3b); the event exists for \"whenever a mana ability of this creature resolves\" (Tyvar the Bellicose, #5644), whose own LogTrigger line follows",
	// EventManaAbilityActivated left this list with #1864: it is silent
	// bookkeeping (CR 605.3b) except when a player activates the "Any
	// player may activate this ability" mana row of a permanent another
	// player controls (Mana Cache), which is a LogActivateAcross line.

	// --- diagnostics --------------------------------------------------
	"EventEffectError":             silentServerDiagnostic,
	"EventCostWarning":             silentServerDiagnostic,
	"EventLoopSuspected":           "GameView.loop_notice is the table's copy of this one, and it is a live control rather than history (#628)",
	"EventLoopReplayBegin":         "a fold marker, not a fact: the replay it opens is the one line EventLoopReplayed writes (ADR 0193 §7)",
	"EventPendingChoiceDropped":    silentServerDiagnostic,
	"EventPendingChoiceReassigned": silentServerDiagnostic,
	// #1017 / #812 declared this silence when it added the kind, and
	// this row is that decision moved to where the test can hold it.
	// CR 701.3b: an attach that cannot happen simply doesn't happen,
	// and CR 608.2 / CR 702.6a keep the ability resolving — so NOTHING
	// changed, and a line saying so would be a line about a
	// non-event. The breadcrumb exists for a stall dump and the
	// catalog soak, which is exactly the posture the two rows above
	// take.
	"EventAttachSkipped": "CR 701.3b's attach that doesn't happen changes nothing a player could observe; the event is a breadcrumb for a stall dump, not a table fact (#812, #1017)",
	"EventEntryRefused":  "a refused entry (#1985) changes nothing: the card stays where it was, and naming it would leak a card from a hidden zone (a fetched land still in the library); a refused land play is already told to its player by the refusal's toast",
	// #1382. A card becomes plotted two ways and the table is told
	// both: the plot special action's LogSpecialAction line names the
	// card and the price ("Plot {3}{R}"), and an "it becomes plotted"
	// effect is the resolution of a spell or ability whose LogResolve
	// names it, with the LogZone line for the exile beside it. The
	// plotted state itself is on the wire as the card's cast
	// permission. The kind exists for "when this card becomes plotted"
	// to watch, not for the log to say a third time.
	"EventBecomesPlotted": "the plot special action's LogSpecialAction line, or the LogResolve of the effect that plotted it plus its LogZone exile, already tells the table (#1382)",
	// EventInitiativeTaken and EventMonarchChanged left this list with
	// #4450: a new holder is a LogInitiative / LogMonarch line the
	// client's cue reads (ADR 0209 §3); clearing either has no line.
	// #1722 / ADR 0096. The crown moves three ways and the table is
	// told each time by the line that moved it: a card's "you become
	// the monarch" and the CR 725.2 steal are both the LogResolve of
	// an ability whose label says so ("Palace Jailer — you become the
	// monarch", "the monarch — Bob becomes the monarch"), and the
	// CR 725.4 hand-on happens inside the LogEliminated line of the
	// player who left. The holder itself is GameView.monarch. The kind
	// exists for "whenever you become the monarch" to watch and for
	// the layer pass to invalidate on.

	// --- visible board state -------------------------------------------
	"EventTapCard":   silentBoardStateIsVisible,
	"EventUntapCard": silentBoardStateIsVisible,
	// EventAttach left this list with #4444: an equip or an Aura
	// landing is a play the table announces ("equip to the Bear"), and
	// the client's attach cue reads its LogAttach line (ADR 0209 §3).
	// Breaking the link stays silent: the board shows it, and an Aura
	// that falls off is its graveyard LogZone line.
	"EventUnattach":    silentBoardStateIsVisible,
	"EventCopyApplied": silentBoardStateIsVisible,
	"EventCaseSolved":  silentBoardStateIsVisible,
	// S11-14: the charge counters that reached the number are their own
	// LogCounters line.
	"EventFullyStationed":  silentBoardStateIsVisible,
	"EventHarnessed":       silentBoardStateIsVisible,
	"EventBecameMonstrous": silentBoardStateIsVisible,
	"EventBecameSaddled":   silentBoardStateIsVisible,
	"EventCrewedVehicle":   silentImpliedByAnotherLine, // #3545: the activation line and the taps already say it
	"EventSaddledMount":    silentImpliedByAnotherLine, // #3545
	"EventBecameCrewed":    silentImpliedByAnotherLine, // #5671: the crew ability's resolve line already says it
	"EventFacedDilemma":    silentImpliedByAnotherLine, // #4973: the cast, activation or mode-choice line already names the modes
	"EventBecameRenowned":  silentBoardStateIsVisible,
	"EventRegenerated":     silentImpliedByAnotherLine,
	"EventBattleDefeated":  silentBoardStateIsVisible,
	"EventEvolved":         silentImpliedByAnotherLine, // #1805: the +1/+1 counter is the `counters` line

	// #6096: a loss replaced (The Golden Throne). The exile and the
	// life-change lines already say what happened instead.
	"EventGameLossReplaced": silentImpliedByAnotherLine,

	// --- waiting on the PR that writes the line ------------------------
	// The same posture as EventSettingsChanged above, and the same
	// shape of promise: the kind lands with the engine seam, the line
	// lands with the client PR that has somewhere to put it.
	//
	// ADR 0056 Decision 6 specifies it exactly — "Alice got 3 poison
	// counters (7/10)", one entry per placement with a positive delta,
	// the total in brackets — and puts it in PR 3 with the N/10 poison
	// chip and the damage-result suffixes it has to read alongside.
	// Writing half of it here would mean a LogKind and a protocol.ts
	// shape that PR 3 immediately rewrites.
	//
	// Until then PlayerView.poison carries the number to every viewer
	// on every frame, which is what the table has read since S10; what
	// is missing is the HISTORY, and that is what makes this a
	// temporary silence rather than a permanent one.
	"EventPlayerCounterPlaced": "TEMPORARY: ADR 0056 Decision 6 gives it the `poison` line (\"Alice got 3 poison counters (7/10)\") in the client PR; until then PlayerView.poison shows every viewer the current total",

	// #6101: the trigger signal for "whenever you discard one or more
	// cards at random, select one or more targets at random, choose one
	// or more modes at random" (Chira, All In). The discard is already
	// the LogZone line for each card, and each drawn target or mode is
	// already an EventOptionChosen "… (at random)" line.
	"EventDiscardedAtRandom":       silentImpliedByAnotherLine,
	"EventTargetsSelectedAtRandom": silentImpliedByAnotherLine,
	"EventModesChosenAtRandom":     silentImpliedByAnotherLine,
}

// TestEveryEventKindIsNarratedOrDeliberatelySilent is the mechanism.
func TestEveryEventKindIsNarratedOrDeliberatelySilent(t *testing.T) {
	declared := declaredEventKinds(t)
	if len(declared) < 50 {
		t.Fatalf("found only %d EventKind constants in ../game — the scanner has stopped working", len(declared))
	}
	arms := narratedEventKinds(t)
	if len(arms) < 10 {
		t.Fatalf("found only %d arms in projectEvent — the scanner has stopped working", len(arms))
	}

	names := make([]string, 0, len(declared))
	for name := range declared {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if arms[name] {
			continue
		}
		reason, listed := silentEventKinds[name]
		if !listed {
			t.Errorf("game.%s (%q) has no arm in projectEvent and no entry in silentEventKinds: "+
				"either narrate it in server/internal/protocol/log.go or say in silentEventKinds why the table is not told (#984)",
				name, declared[name])
			continue
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("game.%s (%q) is listed as a deliberate silence with an EMPTY reason — say why, or give it an arm",
				name, declared[name])
		}
	}

	// The reverse direction, twice over. A stale arm is dead code; a
	// stale silence is a reason nobody will ever read again, and both
	// are the only evidence that a deletion was incomplete.
	for name := range arms {
		if _, ok := declared[name]; !ok {
			t.Errorf("projectEvent has an arm for game.%s, which is not a declared EventKind", name)
		}
	}
	silent := make([]string, 0, len(silentEventKinds))
	for name := range silentEventKinds {
		silent = append(silent, name)
	}
	sort.Strings(silent)
	for _, name := range silent {
		if _, ok := declared[name]; !ok {
			t.Errorf("silentEventKinds explains game.%s, which is not a declared EventKind", name)
		}
		if arms[name] {
			t.Errorf("game.%s has BOTH an arm in projectEvent and an entry in silentEventKinds — one of the two is a leftover", name)
		}
	}
}

// TestTheThreeChosenValueKindsAreNarrated is #984 stated as a fact
// rather than as a mechanism: the three kinds the gate above was
// written for have arms, and would fail it if they lost them.
func TestTheThreeChosenValueKindsAreNarrated(t *testing.T) {
	arms := narratedEventKinds(t)
	for _, name := range []string{"EventColorChosen", "EventCreatureTypeChosen", "EventPlayerChosen"} {
		if !arms[name] {
			t.Errorf("projectEvent has no arm for game.%s — a chosen colour, type or player is never narrated (#984)", name)
		}
	}
}

// TestTheSixReadSilencesAreNarrated is the same statement for #1021:
// the six silences that read as gaps when the table was first written
// down are lines now, and losing one puts it back in the dark rather
// than failing the gate above (which a re-added silentEventKinds row
// would satisfy).
func TestTheSixReadSilencesAreNarrated(t *testing.T) {
	arms := narratedEventKinds(t)
	for _, name := range []string{
		"EventControlChanged",
		"EventSpecialAction",
		"EventCycle",
		"EventCounterPlaced",
		"EventScry",
		"EventSurveil",
		"EventSagaChapter",
		"EventClassLevel",
	} {
		if !arms[name] {
			t.Errorf("projectEvent has no arm for game.%s — one of #1021's six narrations is gone", name)
		}
		if _, listed := silentEventKinds[name]; listed {
			t.Errorf("game.%s is back in silentEventKinds; #1021 decided it is a line", name)
		}
	}
}

// declaredEventKinds parses ../game for every `const X EventKind =
// "..."` and returns constant name → value. Source scanning rather
// than reflection, because Go cannot enumerate the constants of a
// named string type at runtime and a hand-kept list here would be the
// second copy of the thing this file exists to stop drifting.
//
// `ReplacementEventKind` constants are a DIFFERENT type with its own
// gate (internal/game/replacement_kind_gate_test.go) and are excluded
// by the exact type-name match.
func declaredEventKinds(t *testing.T) map[string]game.EventKind {
	t.Helper()
	dir := filepath.Join("..", "game")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	fset := gotoken.NewFileSet()
	out := map[string]game.EventKind{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s/%s: %v", dir, name, err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != gotoken.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				ident, ok := vs.Type.(*ast.Ident)
				if !ok || ident.Name != "EventKind" {
					continue
				}
				for i, constName := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != gotoken.STRING {
						continue
					}
					value, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatalf("unquote %s = %s: %v", constName.Name, lit.Value, err)
					}
					out[constName.Name] = game.EventKind(value)
				}
			}
		}
	}
	return out
}

// narratedEventKinds parses log.go and returns the set of
// `game.EventXxx` names that appear as a case of projectEvent's
// `switch ev.Kind`. That switch IS the log's coverage, so reading it
// is reading the answer rather than a record of it.
func narratedEventKinds(t *testing.T) map[string]bool {
	t.Helper()
	fset := gotoken.NewFileSet()
	parsed, err := parser.ParseFile(fset, "log.go", nil, 0)
	if err != nil {
		t.Fatalf("parse log.go: %v", err)
	}
	for _, decl := range parsed.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name == nil || fd.Name.Name != "projectEvent" || fd.Body == nil {
			continue
		}
		out := map[string]bool{}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok || !isEventKindTag(sw.Tag) {
				return true
			}
			for _, stmt := range sw.Body.List {
				clause, ok := stmt.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range clause.List {
					sel, ok := expr.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "game" {
						out[sel.Sel.Name] = true
					}
				}
			}
			return true
		})
		return out
	}
	t.Fatal("no func projectEvent in log.go")
	return nil
}

// isEventKindTag matches the `ev.Kind` projectEvent's switch keys on.
func isEventKindTag(tag ast.Expr) bool {
	sel, ok := tag.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil || sel.Sel.Name != "Kind" {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "ev"
}
