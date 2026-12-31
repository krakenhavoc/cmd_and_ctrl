package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_defender_count_8990_test.go — #8990 (the trig113
// audit). Wingmantle Chaplain's "create a 1/1 white Bird creature token
// with flying for each creature with defender you control" was a
// closure, so every batch it sat in asked for an order, though the Birds
// and life gains beside it can't change how many creatures have
// defender.

func TestWingmantleChaplainsCountDeclaresATokenStep(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Wingmantle Chaplain"))
	if len(rows) == 0 || len(rows[0].Footprint) != 1 {
		t.Fatalf("%d rows; want the first to declare one step", len(rows))
	}
	if s := rows[0].Footprint[0]; s.Kind != game.FootprintCreateToken || !s.AmountFromDefendersYouControl {
		t.Errorf("the enter row declares %+v, want a token step counted off the defenders", s)
	}
}

// enter8990 puts the named cards onto the battlefield under me together,
// from my graveyard, with another Wingmantle Chaplain already in play if
// chaplainInPlay, settles the stack and returns the first order
// prompt.
func enter8990(t *testing.T, chaplainInPlay bool, names ...[2]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g, me := t8708Game(t)
	if chaplainInPlay {
		pushLandfallCard(t, g, me, chaplain8990[0], chaplain8990[1])
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	var batch []game.BatchEntry
	for _, n := range names {
		card := game.NewCard(n[0], me.ID)
		card.TypeLine, card.OracleID = n[1], effectstest.OracleByName(n[0])
		if card.OracleID == "" {
			t.Fatalf("no catalog row for %s", n[0])
		}
		me.Graveyard.PushTop(card)
		batch = append(batch, game.BatchEntry{CardID: card.InstanceID, From: game.ZoneGraveyard})
	}
	g.WithWriteLock(func() {
		if err := g.PutOntoBattlefieldTogetherKeyedForEffect(batch, game.ZoneEntryOptions{}, game.KeyedTail{}); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, settle8990(t, g)
}

// settle8990 is t8616Settle, answering a target prompt with its first
// player or card and a "you may" with yes.
func settle8990(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoiceConfirm:
				err = g.ResolveConfirm(c.ID, c.Chooser, true)
			case game.PendingChoicePickTarget:
				var refs []game.TargetRef
				switch {
				case len(c.PickTargetPlayers) > 0:
					refs = effectstest.PlayerRefs(c.PickTargetPlayers[0])
				case len(c.PickTargetCards) > 0:
					refs = effectstest.CardRefs(c.PickTargetCards[0])
				}
				err = g.ResolvePickTargets(c.ID, c.Chooser, refs)
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

var (
	chaplain8990 = [2]string{"Wingmantle Chaplain", "Creature — Human Cleric"}
	thopter8990  = [2]string{"Thopter Engineer", "Artifact Creature — Human Artificer"}
)

// The issue's seed 11300003, turn 9, without Tataru Taru, whose own
// enter row declares nothing yet: Thopter Engineer's Thopter beside the
// Chaplain's count. A Thopter with flying doesn't change which creatures
// have defender. With a second Chaplain already in play, its "another
// creature with defender" Bird joins the batch, and it sees neither the
// Birds nor the Thopter enter.
func TestWingmantleChaplainBesideAThopterDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name   string
		inPlay bool
		birds  int
	}{
		{"one Chaplain", false, 1},
		{"a Chaplain already in play", true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ch := enter8990(t, tc.inPlay, chaplain8990, thopter8990)
			if ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if n := t8708Tokens(g, me, "Bird"); n != tc.birds {
				t.Errorf("%d Birds, want %d", n, tc.birds)
			}
			if n := t8708Tokens(g, me, "Thopter"); n != 1 {
				t.Errorf("%d Thopters, want 1", n)
			}
		})
	}
}

// Every row that declares a keyword entry filter matches a creature of
// mine entering with that keyword, and none without it (#8990).
func TestEntryWatchKeywordRowsMatchOnlyTheirKeyword(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			kw := r.EntryWatch.Keyword
			if kw == "" {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: an entry watch with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(id uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventETB, CardID: id}, src, game.Characteristic{}, g)
				})
				return out
			}
			// #9829: a row that also declares subtypes (Swooping Pteranodon's
			// "another Dinosaur you control with flying") is probed with them.
			subs := strings.Join(r.EntryWatch.Subtypes, " ")
			with := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "With", TypeLine: strings.TrimSpace("Creature — Wall " + subs),
				Power: 0, Toughness: 4, Keywords: []string{kw}, Owner: me.ID, Controller: me.ID})
			without := effectstest.B21Push(g, me.ID, "Without", strings.TrimSpace("Creature — Bird "+subs), "", 1, 1)
			if !applies(with) {
				t.Errorf("%s row %d matches no creature with %s entering: the probe's events are wrong", key, i, kw)
			}
			if applies(without) {
				t.Errorf("%s row %d declares %s but matches a creature without it entering", key, i, kw)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no keyword entry watch in the catalog: the probe reads the wrong registry")
	}
}
