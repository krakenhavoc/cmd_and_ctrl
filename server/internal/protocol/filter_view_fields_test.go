package protocol

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// filter_view_fields_test.go — #1250. FilterViewFor rebuilds GameView
// from a struct literal rather than copying its input and editing it,
// so a field added to GameView is silently dropped from every
// filtered view — which is every view a player, a spectator or a bot
// ever sees — until somebody remembers to add a line to that literal.
// TestProtocolDocGameViewFieldsMatchStruct (#805) catches a field
// docs/protocol.md and the struct disagree about; it says nothing
// about whether FilterViewFor carries a field through, so a new field
// that is both documented and populated by ViewOfGame still reaches
// nobody.
//
// The shape mirrors everyFieldCardView / assertEveryExportedFieldSet
// in face_down_view_test.go, one level up: build a GameView with
// every top-level exported field non-zero, run it through
// FilterViewFor, and fail on any field that came back zero and is not
// on the allowlist below. The allowlist is the useful half — it says,
// in one place, which parts of a GameView are legitimately per-viewer
// rather than table-wide, which today is only knowable by reading the
// function.

// filterViewDeliberatelyZeroed names the GameView fields a given
// viewer is legitimately handed zero for. Every other exported field
// that is non-zero going in and comes back zero is a field
// FilterViewFor's struct literal forgot.
func filterViewDeliberatelyZeroed(viewerID string) map[string]bool {
	if viewerID != "" {
		// A seated viewer with a legal-move enumeration of their own
		// (set on legalBySeat below) gets a populated LegalMoves too,
		// so nothing is exempted for them.
		return map[string]bool{}
	}
	// legalMovesFor's own contract: "the empty viewerID — spectator,
	// admin, replay reader — gets nothing." A move list names a
	// specific seat's hand; there is no seat an unseated viewer's
	// moves could be, so LegalMoves is the one field a spectator is
	// deliberately handed zero for.
	// LegalActions (ADR 0105) is the digest of that same list and
	// follows the same rule, and so does LegalMovesTruncated (ADR 0122
	// §6.1), the flag that says the list was cut, and LegalPromptCuts
	// (#4765), what the enumerator cut from its prompts.
	// ControlledLegalActions (ADR 0167 §7) is the digest of the moves in
	// that list made for a seat the viewer controls, under the same rule.
	// StackPositions (#3429) is a seat's own placement; the fixture gives
	// it to the owner only, so this unseated viewer has none.
	return map[string]bool{"LegalMoves": true, "LegalActions": true, "LegalMovesTruncated": true, "LegalPromptCuts": true, "ControlledLegalActions": true, "StackPositions": true}
}

// everyFieldGameView returns a GameView with every top-level exported
// field set to a non-zero value, plus a non-empty legalBySeat entry
// for `ownerID` — the one field ViewOfGame itself never populates
// (LegalMoves stays zero on the unfiltered view by design; only
// legalBySeat carries it), so the completeness check below excludes
// it by name rather than by reflection, and the FilterViewFor check
// covers it separately: legalBySeat in, LegalMoves out.
func everyFieldGameView(ownerID, oppID string) GameView {
	zone := func(kind string) ZoneView {
		return ZoneView{
			Kind:  kind,
			Owner: ownerID,
			Count: 1,
			Cards: []CardView{{InstanceID: uuid.NewString(), Name: "Card", Owner: ownerID, Controller: ownerID}},
		}
	}
	seat := func(id, name string, n int) PlayerView {
		return PlayerView{
			ID: id, Name: name, Seat: n, Life: 40,
			Library: zone("library"), Hand: zone("hand"),
			Graveyard: zone("graveyard"), Command: zone("command"),
		}
	}
	v := GameView{
		ID:    "game-1",
		State: "active",
		Seats: []PlayerView{seat(ownerID, "Owner", 0), seat(oppID, "Opponent", 1)},

		Battlefield: zone("battlefield"),
		Stack:       zone("stack"),
		Exile:       zone("exile"),
		PhasedOut:   zone("phased_out"),

		Turn: TurnView{Number: 3, ActiveSeat: 0, PriorityHolder: 0, Phase: "main1", Step: "precombat_main"},

		MulligansOpen: true,
		Monarch:       ownerID,
		Initiative:    ownerID,
		DayNight:      "night",
		Promises:      map[string]int{ownerID + "->" + oppID: 1},
		Vote:          &VoteView{ID: "vote-1", Topic: "raise a toast", Options: []string{"yes"}, Initiator: ownerID, Ballots: map[string]int{ownerID: 0}},
		UndoLimit:     3,
		Settings:      &TableSettingsView{UndoLimit: 3, UndoScope: "own", StartingLife: 40, BotPace: "normal"},
		Voice: &VoiceView{Enabled: true, Status: VoiceStatusReady, URL: "https://discord.com/channels/1/2",
			Access: map[string]string{ownerID: VoiceAccessGranted, oppID: VoiceAccessNotInServer}},
		Rematch: &RematchView{GameID: uuid.NewString(), Host: ownerID, HostName: "Owner", Open: true,
			Accepted: []string{oppID}, Left: []string{}},
		RematchUnavailable: true,
		IdleCloseAt:        "2026-11-13T20:14:00Z",
		StackPositions:     map[string]StackPositionView{ownerID: {X: 0.5, Y: 0.25}},
		StartingSeat:       1,
		OpeningRoll: &OpeningRollView{Rounds: []OpeningRollRoundView{
			{Seats: []int{0, 1}, Rolls: []OpeningRollDieView{{Seat: 1, Result: 17}}},
		}},
		Planechase: &PlanechaseView{PlanarController: ownerID, DeckCount: 74,
			FaceUp: []CardView{{InstanceID: "plane-1", Name: "Test Plane", Layout: "planar", KnownByYou: true}}},
		// ADR 0231 §7: the face-up schemes are public.
		Archenemy: &ArchenemyView{Archenemy: ownerID, DeckCount: 19,
			Schemes: []CardView{{InstanceID: "scheme-1", Name: "Test Scheme", Layout: "scheme", KnownByYou: true}}},
		// ADR 0248 §6: the teams and their totals are public.
		Teams: []TeamView{{Team: 1, Players: []string{ownerID}, Life: 30, Poison: 2}},
		// ADR 0222 §3: the score is public; the pool is its owner's.
		Match: &MatchView{BestOf: 3, Game: 1, Wins: []int{1, 0}, Sideboarding: &SideboardingView{
			Deadline: "2026-11-11T00:00:00Z", Ready: []int{}, DeckMin: 60, SideboardMax: 15,
			Pools: []MatchPoolView{{Seat: 0, PlayerID: ownerID, Deck: []CardView{{InstanceID: "pool-1", Name: "Pool Card"}}}},
		}},
		// ADR 0222 slice 1: public, the same for every viewer.
		NoCommanders: true,

		StackItems:      []StackItemView{{ID: "item-1", Kind: "spell", Controller: ownerID, Owner: ownerID, SourceCardID: "card-1"}},
		PendingTriggers: []StackItemView{{ID: "item-2", Kind: "triggered", Controller: ownerID, Owner: ownerID, SourceCardID: "card-2"}},
		DelayedTriggers: []DelayedTriggerView{{ID: "delayed-1", Controller: ownerID, At: "end_step"}},

		SplitSecondActive:     true,
		DamageCantBePrevented: []string{"Skullcrack"},
		ExileIfCreaturesDie:   []string{"Flaying Tendrils"},
		DamageShields:         []string{"Pay No Heed (Goblin Guide)"},
		PlayerShields:         []PlayerShieldView{{Player: "p1"}},
		DamageMultipliers:     []string{"P1's sources deal double damage this turn — Insult"},
		DamageRedirections:    []string{"Damage to P1 is dealt to Beacon of Destiny instead, the next time — Beacon of Destiny"},
		AttackDirections:      []AttackDirectionView{{Direction: "left", Source: "Pramikon, Sky Rampart", Nearest: map[string]string{ownerID: oppID}}},
		GraveyardTargetBans:   []string{"Cards in graveyards can't be the targets of spells or abilities. — Ground Seal"},
		DiscardPending:        map[string]int{ownerID: 1},
		TriggerTurns:          &TriggerTurnsView{Choosing: ownerID, Waiting: []string{oppID}},
		PendingChoices: []PendingChoiceView{{
			ID: "choice-1", Kind: "choose_cards", Chooser: ownerID, FromPlayer: ownerID, Count: 1,
			Options: []CardView{{InstanceID: uuid.NewString(), Name: "Choice Card", Owner: ownerID, Controller: ownerID}},
		}},

		Log:     []LogEvent{{Seq: 1, Kind: LogCast, Turn: 3}},
		Reveals: []RevealView{{Seq: 1, Turn: 3, Seat: 0, Source: "Fact or Fiction"}},

		LoopNotice:              &LoopNoticeView{Source: ownerID, Label: "loop", Controller: ownerID, Count: 3},
		LoopRecording:           &LoopRecordingView{Recorder: ownerID, Status: "ready", Steps: 4, MaxIterations: 1000},
		LoopCycle:               &LoopCycleView{Kind: "mandatory", Outcome: "runs", Controller: ownerID, Iterations: 3},
		PlayerControls:          []PlayerControlView{{Controller: ownerID, Controlled: ownerID, Source: ownerID, Until: "turn"}},
		ScheduledPlayerControls: []ScheduledPlayerControlView{{Controller: ownerID, Controlled: oppID, SourceName: "Emrakul, the Promised End"}},
		DeclarationControls:     []DeclarationControlView{{Declarer: ownerID, SourceName: "Master Warcraft", Attackers: true, Blockers: true, Scope: "turn"}},
		AttackHandoff:           &AttackHandoffView{Stage: "targets", Declarer: ownerID, SourceName: "Master Warcraft"},
		Outcome:                 &OutcomeView{Kind: "win", Winner: ownerID, Cause: "effect"},
	}
	v.controlledLegalActionsBySeat = map[string]map[string]*LegalActionsView{
		ownerID: {oppID: {Pass: true}},
	}
	v.legalBySeat = map[string][]LegalMoveView{
		ownerID: {{Type: "pass_priority", Player: uuid.MustParse(ownerID), Label: "Pass"}},
	}
	v.legalActionsBySeat = map[string]*LegalActionsView{
		ownerID: {Pass: true},
	}
	v.legalTruncatedBySeat = map[string]bool{ownerID: true}
	v.legalPromptCutsBySeat = map[string][]LegalCutView{
		ownerID: {{Choice: "cleanup_discard", Cap: "per_source", Omitted: 24}},
	}
	return v
}

// assertGameViewFixtureComplete fails when everyFieldGameView leaves
// an exported field zero that this test is supposed to be exercising
// — the same discipline assertEveryExportedFieldSet enforces for
// CardView, so a new GameView field added later is caught here rather
// than silently exempted by being left at its zero value in the
// fixture. LegalMoves and LegalActions are excluded by name: they are
// legitimately zero on every unfiltered GameView (see
// everyFieldGameView's doc comment), and are checked separately below.
func assertGameViewFixtureComplete(t *testing.T, v GameView) {
	t.Helper()
	rv := reflect.ValueOf(v)
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() || f.Name == "LegalMoves" || f.Name == "LegalActions" || f.Name == "LegalMovesTruncated" || f.Name == "LegalPromptCuts" || f.Name == "ControlledLegalActions" {
			continue
		}
		if rv.Field(i).IsZero() {
			t.Fatalf("everyFieldGameView leaves GameView.%s zero; set it so the FilterViewFor check below covers it", f.Name)
		}
	}
}

// TestFilterViewForCarriesEveryTopLevelField is the #1250 guard: a
// field FilterViewFor's struct literal forgets comes back zero here
// even though everyFieldGameView set it, and the failure names the
// field rather than requiring someone to read the function to find
// it.
func TestFilterViewForCarriesEveryTopLevelField(t *testing.T) {
	ownerID, oppID := uuid.NewString(), uuid.NewString()
	fixture := everyFieldGameView(ownerID, oppID)
	assertGameViewFixtureComplete(t, fixture)

	for _, viewerID := range []string{ownerID, ""} {
		name := "seated viewer"
		if viewerID == "" {
			name = "spectator"
		}
		t.Run(name, func(t *testing.T) {
			out := FilterViewFor(fixture, viewerID)
			deliberate := filterViewDeliberatelyZeroed(viewerID)

			rv := reflect.ValueOf(out)
			rt := rv.Type()
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if !f.IsExported() {
					continue // legalBySeat: unexported, never on the wire.
				}
				zero := rv.Field(i).IsZero()
				if deliberate[f.Name] {
					if !zero {
						t.Errorf("GameView.%s is on the deliberately-zeroed allowlist for %s but FilterViewFor returned a non-zero value — update the allowlist or the function", f.Name, name)
					}
					continue
				}
				if zero {
					t.Errorf("GameView.%s came back zero for %s — FilterViewFor's struct literal dropped it (add it there, or to filterViewDeliberatelyZeroed with a reason)", f.Name, name)
				}
			}
		})
	}
}
