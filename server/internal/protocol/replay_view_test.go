package protocol

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replay_view_test.go — #7948. A replay line is the unfiltered frame as JSON,
// decoded and filtered for its reader. For every viewer it may say less than
// their live frame did, never more.

// replayFrameFor writes v as the replay file does and reads it for viewer.
func replayFrameFor(t *testing.T, v GameView, viewer string) GameView {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var dec GameView
	if err := json.Unmarshal(raw, &dec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return FilterReplayViewFor(dec, viewer)
}

// logKindsInSource is every LogKind log.go declares, by constant name.
func logKindsInSource(t *testing.T) map[string]LogKind {
	t.Helper()
	parsed, err := parser.ParseFile(gotoken.NewFileSet(), "log.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]LogKind{}
	ast.Inspect(parsed, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || len(vs.Values) != 1 {
			return true
		}
		if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != "LogKind" {
			return true
		}
		value, err := strconv.Unquote(vs.Values[0].(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		out[vs.Names[0].Name] = LogKind(value)
		return true
	})
	if len(out) < 100 {
		t.Fatalf("found %d log kinds in log.go, want the whole list", len(out))
	}
	return out
}

// replayTestCards is one card in each state a line can name.
type replayTestCard struct {
	where, id, name string
	public          bool
}

const (
	replayTestLabel  = "Secret Label"
	replayTestChoice = "Secret Choice"
	replayTestAmount = 7341
)

func replayTestBoard(t *testing.T) (*game.Game, GameView, []replayTestCard) {
	t.Helper()
	g := buildThreeSeatGame(t)
	v := ViewOfGame(g)
	all, one := map[string]bool{}, map[string]bool{v.Seats[1].ID: true}
	for _, s := range v.Seats {
		all[s.ID] = true
	}
	var cards []replayTestCard
	put := func(z *ZoneView, where, name string, knowers map[string]bool, public bool, change func(*CardView)) {
		c := CardView{InstanceID: uuid.NewString(), Name: name, knowers: knowers}
		if change != nil {
			change(&c)
		}
		z.Cards = append(append([]CardView(nil), z.Cards...), c)
		cards = append(cards, replayTestCard{where, c.InstanceID, name, public})
	}
	put(&v.Battlefield, "battlefield", "Public Bear", all, true, nil)
	put(&v.Seats[0].Graveyard, "graveyard", "Public Corpse", all, true, nil)
	put(&v.Seats[1].Hand, "hand", "Hand Secret", one, false, nil)
	put(&v.Seats[0].Library, "library", "Library Secret", nil, false, nil)
	put(&v.Exile, "exile, face down", "Exile Secret", one, false, func(c *CardView) { c.FaceDown = true })
	put(&v.Seats[1].Command, "command zone, secret commander", "Commander Secret", one, false, func(c *CardView) { c.IsCommander = true })
	return g, v, append(cards,
		replayTestCard{where: "nowhere", id: uuid.NewString()},
		replayTestCard{where: "no card"})
}

// assertSaysNoMore fails when a replayed entry holds anything the viewer's
// live entry did not: a field with another value, or a secret word.
func assertSaysNoMore(t *testing.T, what string, live, replayed LogEvent, secrets []string) {
	t.Helper()
	l, r := reflect.ValueOf(live), reflect.ValueOf(replayed)
	for i := 0; i < l.NumField(); i++ {
		f := l.Type().Field(i)
		if !f.IsExported() || f.Name == "Text" || r.Field(i).IsZero() {
			continue
		}
		if !reflect.DeepEqual(l.Field(i).Interface(), r.Field(i).Interface()) {
			t.Errorf("%s: %s is %v in the replay and %v live", what, f.Name, r.Field(i).Interface(), l.Field(i).Interface())
		}
	}
	if replayed.Text == "" {
		t.Errorf("%s: the replay line has no text", what)
	}
	for _, s := range secrets {
		if strings.Contains(replayed.Text, s) && !strings.Contains(live.Text, s) {
			t.Errorf("%s: the replay reads %q, live %q", what, replayed.Text, live.Text)
		}
	}
}

// TestEveryLogKindSaysNoMoreInAReplay puts a card in each state on both ends
// of a line of every kind, with every answer a kind words its line by, and
// reads it live and replayed as each seat and a spectator.
func TestEveryLogKindSaysNoMoreInAReplay(t *testing.T) {
	g, board, cards := replayTestBoard(t)
	secrets := []string{replayTestLabel, replayTestChoice, strconv.Itoa(replayTestAmount), replayHiddenName}
	for _, c := range cards {
		if c.name != "" {
			secrets = append(secrets, c.name)
		}
	}
	calls := []string{"", game.FizzleCallCondition, game.AutoAnswerCallPay, game.AutoAnswerCallDontPay,
		game.AutoAnswerCallCantPay, game.AutoAnswerCallTarget, game.AutoAnswerCallOrder, game.AutoAnswerCallYes}
	causes := []string{"", string(game.LossEffect), game.OutcomeCauseEffect, game.OutcomeCauseMandatoryLoop, game.RingTemptedForced}
	for name, kind := range logKindsInSource(t) {
		words := replayLogKinds[kind]
		if words == replayWordsUnknown {
			t.Errorf("%s is not in replayLogKinds: check what its line is worded from and add it, or a replay withholds it", name)
			continue
		}
		var entries []LogEvent
		var about []string
		var bothPublic []bool
		for _, card := range cards {
			if words == replayWordsTold && card.where != "nowhere" && card.where != "no card" {
				continue // its card is in no zone the log reads
			}
			for _, target := range cards {
				for _, label := range []string{"", replayTestLabel} {
					for n := 0; n < max(len(calls), len(causes)); n++ {
						e := LogEvent{
							Seq: uint64(len(entries) + 1), Kind: kind, Seat: 1, Turn: 2, Batch: 3,
							CardID: card.id, Target: target.id, Source: card.id, StackItemID: "item",
							Amount: replayTestAmount, Delta: 2, Label: label, Choice: replayTestChoice,
							OldZone: "hand", NewZone: "battlefield",
							Call: calls[n%len(calls)], Cause: causes[n%len(causes)],
						}
						// As projectEvent sets it.
						e.ability = kind == LogTrigger || kind == LogActivate ||
							(kind == LogResolve || kind == LogFizzle) && label != ""
						entries = append(entries, e)
						about = append(about, fmt.Sprintf("%s, card in %s, target in %s, label %q, call %q", name, card.where, target.where, label, e.Call))
						bothPublic = append(bothPublic, (card.public || card.id == "") && (target.public || target.id == ""))
					}
				}
			}
		}
		v := board
		v.Log = finishLog(entries, &v)
		for _, viewer := range tableViewers(g) {
			live, replayed := FilterViewFor(v, viewer), replayFrameFor(t, v, viewer)
			if len(live.Log) != len(entries) || len(replayed.Log) != len(entries) {
				t.Fatalf("%s: %d lines, %d live, %d replayed", name, len(entries), len(live.Log), len(replayed.Log))
			}
			for i := range entries {
				assertSaysNoMore(t, viewer+": "+about[i], live.Log[i], replayed.Log[i], secrets)
				if bothPublic[i] && replayed.Log[i].Text != live.Log[i].Text {
					t.Errorf("%s: %s: a public line reads %q in the replay, live %q", viewer, about[i], replayed.Log[i].Text, live.Log[i].Text)
				}
			}
		}
		if t.Failed() {
			return // one kind's failures are enough to read
		}
	}
}

// A kind this server does not know is a line it cannot vouch for.
func TestAReplayWithholdsALineOfAnUnknownKind(t *testing.T) {
	g, v, cards := replayTestBoard(t)
	seat := 0
	v.Log = []LogEvent{{
		Seq: 9, Kind: "from_the_future", Turn: 2, Seat: 1, TargetSeat: &seat, Batch: 4,
		CardID: cards[2].id, Target: cards[0].id, Label: "Hand Secret", Choice: "Hand Secret", Text: "P2 did it with Hand Secret",
	}}
	for _, viewer := range append(tableViewers(g), "") {
		got := replayFrameFor(t, v, viewer).Log
		want := LogEvent{Seq: 9, Kind: "from_the_future", Turn: 2, Seat: 1, Batch: 4, Text: v.Seats[1].Name + ": not shown in this replay"}
		if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("viewer %q reads %+v, want %+v", viewer, got, want)
		}
	}
}

// logEventReplayFields says how a replay treats each field of a LogEvent, so
// a new one is looked at before it is shipped: anything about a card that not
// every seat may know has to go with the name.
var logEventReplayFields = map[string]string{}

func init() {
	for how, names := range map[string]string{
		"public": "Seq Kind Turn Round Step Batch Seat TargetSeat LibrarySeat StackItemID Cause LookedAt OldZone NewZone " +
			"Combat Converted CombatStep Unpaid PaperPaid PaperDeclared Sides Results Faces PlanarFace Call Wins Seats Votes " +
			"RollID ActorIsHost CardIDs FinalLife",
		"goes with the name":                 "CardID Target Amount Delta Choice Label Text",
		"always dropped":                     "Source",
		"the seat's own, by its seat number": "AutoAnswerKey",
		"rebuilt from the frame, or hidden": "cardName cardKnowers targetName targetKnowers sourceKnowers actorName targetSeatName " +
			"seatNames ability cardFound",
		"not in the file, and the line is kept or worded without it": "revealSeq revealIDs revealNames revealTo batchSeq revealHints cardHint " +
			"targetHint cardThen targetThen",
	} {
		for _, n := range strings.Fields(names) {
			logEventReplayFields[n] = how
		}
	}
}

func TestEveryLogFieldIsAccountedForInAReplay(t *testing.T) {
	typ := reflect.TypeOf(LogEvent{})
	for i := 0; i < typ.NumField(); i++ {
		if n := typ.Field(i).Name; logEventReplayFields[n] == "" {
			t.Errorf("LogEvent.%s is not in logEventReplayFields: say what a replay does with it (replay_view.go)", n)
		}
	}
}

// The order prompt's rows about a card still in a hidden zone (#7555) are
// the chooser's, and the file does not say which rows those are.
func TestAReplayKeepsAnOrderPromptsRowsToItsChooser(t *testing.T) {
	g, v, _ := replayTestBoard(t)
	chooser := g.Seats[1].ID.String()
	v.PendingChoices = []PendingChoiceView{{
		ID: "choice", Kind: string(game.PendingChoiceReplacementOrder), Chooser: chooser,
		ReplacementOptions: []ReplacementOptionView{{ID: "row", Label: "Hand Secret — enters tapped", SourceCardID: "secret-id", hidden: true}},
	}}
	for _, viewer := range append(tableViewers(g), "") {
		live := FilterViewFor(v, viewer).PendingChoices[0].ReplacementOptions[0]
		got := replayFrameFor(t, v, viewer).PendingChoices[0].ReplacementOptions[0]
		if viewer == chooser {
			if got.Label != live.Label || got.SourceCardID != "secret-id" {
				t.Errorf("the chooser lost their own row: %+v", got)
			}
			continue
		}
		if got.Label != hiddenReplacementLabel || got.SourceCardID != "" {
			t.Errorf("viewer %q reads the chooser's row: %+v", viewer, got)
		}
	}
}
