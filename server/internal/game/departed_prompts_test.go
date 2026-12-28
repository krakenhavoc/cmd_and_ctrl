package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// departed_prompts_test.go — a survivor's prompt over things that leave with
// another player (#9497's audit of every kind, CR 800.4a). The as-enters
// kinds and aura_host are pinned on real cards in cards/effects/tests/p and
// tests/g. All at three seats or more: at two the departure ends the game.

func promptOf(g *Game, kind PendingChoiceKind) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind {
			return c
		}
	}
	return nil
}

// Two lands under Winter Orb, one of them or both borrowed from Cy.
func TestUntapChoiceFollowsWhatIsLeft(t *testing.T) {
	for _, lent := range []int{1, 2} {
		g := newActiveGameWithSeats(t, 3)
		ana, cy := g.Seats[0], g.Seats[2]
		const orb = "winter-orb"
		var lands []uuid.UUID
		for i := range 3 {
			lands = append(lands, pushTappedPermanent(g, ana.ID, "Forest", "", "Land", true))
			if i < lent+(lent-1) {
				lend(g, lands[i], cy, ana)
			}
		}
		bear := pushTappedPermanent(g, ana.ID, "Bear", "", "Creature", true)
		pushTappedPermanent(g, ana.ID, "Orb", orb, "Artifact", false)
		withCatalogUntapCaps(t, capOverLands(orb, 1))
		g.WithWriteLock(func() {
			g.Turn.Step = StepUntap
			if !g.performUntapStepLocked(0) {
				t.Fatal("the step did not pause")
			}
		})
		leave(t, g, cy)
		c := promptOf(g, PendingChoiceUntapChoice)
		if lent == 2 {
			if c != nil {
				t.Fatalf("still asking about %d lands that left", len(c.ChooseCards))
			}
		} else {
			if c == nil {
				t.Fatal("the choice between the two lands left was closed")
			}
			wantIDs(t, c.ChooseCards, lands[1], lands[2])
			if err := g.ResolveUntapChoice(c.ID, ana.ID, []uuid.UUID{lands[1]}); err != nil {
				t.Fatalf("ResolveUntapChoice: %v", err)
			}
			if cardByIDForUntapTest(g, lands[1]).Tapped || !cardByIDForUntapTest(g, lands[2]).Tapped {
				t.Error("the answer was not the lands' determination")
			}
		}
		if cardByIDForUntapTest(g, bear).Tapped || g.Turn.Step == StepUntap {
			t.Errorf("%d lent: the untap step did not finish", lent)
		}
	}
}

// "Change the target" with somewhere to go must be taken. When everywhere it
// could go leaves the game, the target stays.
func TestRetargetClosesWhenEveryNewTargetLeaves(t *testing.T) {
	for _, anotherLeft := range []bool{false, true} {
		retargetSpecs(t)
		g := newActiveGameWithSeats(t, 3)
		ana, bo, cy := g.Seats[0], g.Seats[1], g.Seats[2]
		first := pushRetargetCreature(g, bo, "First")
		pushRetargetCreature(g, cy, "Cy's")
		var other uuid.UUID
		if anotherLeft {
			other = pushRetargetCreature(g, bo, "Other")
		}
		item := castTargeted(t, g, ana, retargetOneOracle, []TargetRef{{Kind: TargetCard, ID: first}})
		g.WithWriteLock(func() {
			if err := g.OfferRetargetForEffect(RetargetOffer{ItemID: item.ID, Chooser: bo.ID, Policy: RetargetChangeOne}); err != nil {
				t.Fatal(err)
			}
		})
		if findRetargetPrompt(g, bo.ID) == nil {
			t.Fatal("setup: no retarget prompt")
		}
		leave(t, g, cy)
		c := findRetargetPrompt(g, bo.ID)
		if anotherLeft {
			if c == nil {
				t.Fatal("closed with a creature left to choose")
			}
			wantIDs(t, c.PickTargetCards, other)
			continue
		}
		if c != nil {
			t.Fatalf("still asking, with %d creatures that left", len(c.PickTargetCards))
		}
		if got := g.StackMeta[item.ID].Targets; len(got) != 1 || got[0].ID != first {
			t.Errorf("targets = %+v, want the first creature still", got)
		}
	}
}

// The spell being retargeted leaves with its caster.
func TestRetargetClosesWhenTheSpellLeaves(t *testing.T) {
	retargetSpecs(t)
	g := newActiveGameWithSeats(t, 3)
	ana, bo := g.Seats[0], g.Seats[1]
	first := pushRetargetCreature(g, bo, "First")
	pushRetargetCreature(g, bo, "Second")
	item := castTargeted(t, g, ana, retargetOneOracle, []TargetRef{{Kind: TargetCard, ID: first}})
	g.WithWriteLock(func() {
		_ = g.OfferRetargetForEffect(RetargetOffer{ItemID: item.ID, Chooser: bo.ID, Policy: RetargetChangeOne})
	})
	leave(t, g, ana)
	if findRetargetPrompt(g, bo.ID) != nil {
		t.Error("still asking for a new target for a spell that left the game")
	}
}

// A choose_source has no live zone, so the zone prune never sees it.
func TestChooseSourceFollowsWhatIsLeft(t *testing.T) {
	for _, anotherLeft := range []bool{false, true} {
		chooseSourceProbeSeen = nil
		g := newActiveGameWithSeats(t, 3)
		ana, bo, cy := g.Seats[0], g.Seats[1], g.Seats[2]
		source := departureTestSource(g, ana.ID, "Shield")
		red := func(p *Player) uuid.UUID {
			c := NewCard("Red", p.ID)
			c.TypeLine, c.Colors, c.Power, c.Toughness = "Creature — Test", []string{"R"}, 1, 1
			g.Battlefield.PushTop(c)
			return c.InstanceID
		}
		red(cy)
		var other uuid.UUID
		if anotherLeft {
			other = red(bo)
		}
		g.WithWriteLock(func() {
			if queued, err := g.ChooseDamageSourceThenForEffect(ChooseSourcePrompt{
				Chooser: ana.ID, Source: source, Queries: []PermanentQuery{{Colors: []string{"R"}}}, Then: chooseSourceProbe,
			}); err != nil || !queued {
				t.Fatalf("queued %v, err %v", queued, err)
			}
		})
		leave(t, g, cy)
		c := openChooseSource(g)
		if anotherLeft {
			if c == nil {
				t.Fatal("closed with a source left to choose")
			}
			wantIDs(t, c.ChooseCards, other)
			continue
		}
		if c != nil {
			t.Fatal("still asking for a source that left the game")
		}
		if len(chooseSourceProbeSeen) != 1 || chooseSourceProbeSeen[0].Ref.ID != uuid.Nil {
			t.Errorf("the rest of the card saw %+v, want one run with no source", chooseSourceProbeSeen)
		}
	}
}

func TestChooseProtectorOffersOnlySeatsLeft(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	ana, bo, cy := g.Seats[0], g.Seats[1], g.Seats[2]
	battle := departureTestSource(g, ana.ID, "Battle")
	g.WithWriteLock(func() { g.queueChooseProtectorLocked(battle, ana.ID) })
	leave(t, g, cy)
	c := promptOf(g, PendingChoiceChooseProtector)
	if c == nil {
		t.Fatal("the question closed with an opponent left")
	}
	wantIDs(t, c.PickTargetPlayers, bo.ID)
}

// What a survivor's open prompt of each kind does when the cards, permanents
// or seats it lists leave the game with another player. A new kind needs a
// row here: an open prompt stops priority, so one nobody can answer holds
// the table (#9497).
const (
	listsOwnOnly  = "lists no card, permanent or seat another player could take along"
	listTrimmed   = "trimmed to what is left, settled when that is nothing"
	listLiveRead  = "the answer is checked against the board as it is; one is always accepted"
	listEntryGone = "the paused move goes with its card"
)

var departureOfListed = map[PendingChoiceKind]string{
	PendingChoiceCardName:          listsOwnOnly,
	PendingChoiceCoinCall:          listsOwnOnly,
	PendingChoiceColor:             listsOwnOnly,
	PendingChoiceCommanderReturn:   listsOwnOnly,
	PendingChoiceConfirm:           listsOwnOnly,
	PendingChoiceCreatureType:      listsOwnOnly,
	PendingChoiceEntryCounterKind:  listsOwnOnly,
	PendingChoiceEntryPayLife:      listsOwnOnly,
	PendingChoiceEntryReadAhead:    listsOwnOnly,
	PendingChoiceEntryRiot:         listsOwnOnly,
	PendingChoiceGraveyardOrder:    listsOwnOnly,
	PendingChoiceLoopProposal:      listsOwnOnly,
	PendingChoiceLoopShortcut:      listsOwnOnly,
	PendingChoiceMana:              listsOwnOnly,
	PendingChoiceManaForPlayer:     listsOwnOnly,
	PendingChoiceModePick:          listsOwnOnly,
	PendingChoiceOutsideCollection: listsOwnOnly,
	PendingChoicePayAmount:         listsOwnOnly,
	PendingChoicePayUnless:         listsOwnOnly,
	PendingChoiceTriggerOrder:      listsOwnOnly,
	PendingChoiceTriggerPrompt:     listsOwnOnly,
	PendingChoiceTurnSkipOrder:     listsOwnOnly,
	PendingChoiceWord:              listsOwnOnly,
	PendingChoiceDivideShield:      listsOwnOnly,

	PendingChoiceAuraHost:                      listTrimmed,
	PendingChoiceChooseCards:                   listTrimmed,
	PendingChoiceChooseProtector:               listTrimmed,
	PendingChoiceChooseSource:                  listTrimmed,
	PendingChoiceDamageAssignment:              listTrimmed,
	PendingChoiceDiscardFromHand:               listTrimmed,
	PendingChoiceEntryChoosePermanents:         listTrimmed,
	PendingChoiceEntryController:               listTrimmed,
	PendingChoiceEntryDiscardFromHand:          listTrimmed,
	PendingChoiceEntryExileFromGraveyard:       listTrimmed,
	PendingChoiceEntryExileFromGraveyardOrHand: listTrimmed,
	PendingChoiceEntryExileToGraveyard:         listTrimmed,
	PendingChoiceEntryRevealFromHand:           listTrimmed,
	PendingChoiceEntrySacrifice:                listTrimmed,
	PendingChoiceLegendRule:                    listTrimmed,
	PendingChoiceOptionPick:                    listTrimmed,
	PendingChoiceOwnPermanents:                 listTrimmed,
	PendingChoicePickTarget:                    listTrimmed,
	PendingChoiceRetarget:                      listTrimmed,
	PendingChoiceRevealPick:                    listTrimmed,
	PendingChoiceRevealedHandPick:              listTrimmed,
	PendingChoiceRingBearer:                    listTrimmed,
	PendingChoiceSacrifice:                     listTrimmed,
	PendingChoiceTheirPermanents:               listTrimmed,
	PendingChoiceUntapChoice:                   listTrimmed,

	PendingChoiceControlledPlay:    listLiveRead,
	PendingChoiceCopyTarget:        listLiveRead,
	PendingChoiceEntryAttackTarget: listLiveRead,
	PendingChoiceLookAtTop:         listLiveRead,
	PendingChoiceMayCast:           listLiveRead,
	PendingChoiceProliferate:       listLiveRead,
	PendingChoicePutInLibrary:      listLiveRead,
	PendingChoiceRedistributeLife:  listLiveRead,
	PendingChoiceResolutionCast:    listLiveRead,
	PendingChoiceScry:              listLiveRead,
	PendingChoiceSearchLibrary:     listLiveRead,
	PendingChoiceSurveil:           listLiveRead,

	PendingChoiceOptionalReplacement: listEntryGone,
	PendingChoiceReplacementOrder:    listEntryGone,
}

func TestEveryChoiceKindSaysWhatADepartureLeaves(t *testing.T) {
	kinds := ClassifiedChoiceKinds()
	for _, kind := range kinds {
		if departureOfListed[kind] == "" {
			t.Errorf("%q has no row: say what an open one does when what it lists leaves the game, and trim it in departed_prompts.go or a prune if nothing else does", kind)
		}
	}
	for kind := range departureOfListed {
		if !slices.Contains(kinds, kind) {
			t.Errorf("row for %q, which no longer exists", kind)
		}
	}
}
