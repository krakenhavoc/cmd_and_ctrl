package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_ward_counters_test.go — #8254, pass53. An opponent's ward
// trigger counters the seat's spell unless it pays (CR 702.21a), and
// Vexing Bauble's trigger counters a spell cast for no mana (#7855). Neither
// has a target, so the answer window never saw that it is aimed at the
// seat's spell: Veil of Summer was answers_now false under it, and smart
// auto-pass passed the window it saves the spell in. It is read now as
// #8126 reads a Counterspell at the seat's spell: only a row that makes
// spells uncounterable answers it.

const (
	oracleTangletroveKelpWC = "1d7d9404-cad6-4c1a-bd47-7a31ebb2791c"
	oracleVexingBaubleWC    = "4514777d-0589-4631-978b-ff244167c176"
)

// pushCatalogTriggerWC puts an opponent's catalog trigger on the stack as
// the harvest builds it: no target, the triggering event on the item.
func pushCatalogTriggerWC(t *testing.T, g *game.Game, opp *game.Player, src game.Card, row string, ev game.Event) uuid.UUID {
	t.Helper()
	ref, key := triggerRefAW(t, src, row)
	id := pushAbilityAW(g, opp, src.InstanceID, game.StackItemTriggered, key, ref)
	g.WithWriteLock(func() {
		it := g.StackMeta[id]
		it.Body = game.CatalogTriggeredBodyKey
		it.Trigger = &game.TriggerContext{Event: ev}
	})
	return id
}

func kelpWC(g *game.Game, opp *game.Player) game.Card {
	c := game.Card{Name: "Tangletrove Kelp", TypeLine: "Creature — Plant Fish", ManaCost: "{4}{G}{U}", OracleID: oracleTangletroveKelpWC, Power: 6, Toughness: 6}
	c.InstanceID = battlefieldCard(g, opp, c)
	return c
}

func TestAnswersNowProtectUnderATriggerThatCountersYourSpell(t *testing.T) {
	murderAt := func(g *game.Game, by *game.Player, target uuid.UUID) uuid.UUID {
		return pushSpellAW(g, by, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: target})
	}
	t.Run("a ward trigger at your Murder", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, _, _, hand := protectOwnStackBoard(t)
		kelp := kelpWC(g, opp)
		murder := murderAt(g, me, kelp.InstanceID)
		pushCatalogTriggerWC(t, g, opp, kelp, "ward", game.Event{Kind: game.EventBecomesTarget, CardID: kelp.InstanceID, StackItemID: murder, Actor: me.ID})
		wantOwnStackCastVerdicts(t, "under a ward trigger at your Murder", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "false", "Heroic Intervention": "false", "Veil of Summer": "true",
		})
	})
	t.Run("a ward trigger at another opponent's Murder", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, _, _, hand := protectOwnStackBoard(t)
		third := g.Seats[(g.Turn.ActiveSeat+2)%4]
		kelp := kelpWC(g, opp)
		murder := murderAt(g, third, kelp.InstanceID)
		pushCatalogTriggerWC(t, g, opp, kelp, "ward", game.Event{Kind: game.EventBecomesTarget, CardID: kelp.InstanceID, StackItemID: murder, Actor: third.ID})
		wantOwnStackCastVerdicts(t, "under a ward trigger at another's Murder", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "false", "Heroic Intervention": "false", "Veil of Summer": "false",
		})
	})
	t.Run("Vexing Bauble's trigger at your Opt", func(t *testing.T) {
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, _, opt, hand := protectOwnStackBoard(t)
		bauble := game.Card{Name: "Vexing Bauble", TypeLine: "Artifact", ManaCost: "{1}", OracleID: oracleVexingBaubleWC}
		bauble.InstanceID = battlefieldCard(g, opp, bauble)
		pushCatalogTriggerWC(t, g, opp, bauble, "counter", game.Event{Kind: game.EventCast, CardID: opt, Actor: me.ID})
		wantOwnStackCastVerdicts(t, "under Vexing Bauble's trigger at your Opt", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "false", "Heroic Intervention": "false", "Veil of Summer": "true",
		})
	})
	t.Run("a face-down permanent's ward {2} at your Murder", func(t *testing.T) {
		// #8269: the face-down ward is a keyed body, not a catalog row.
		withOracleTexts(t, protectOwnStackTexts)
		g, me, opp, _, _, hand := protectOwnStackBoard(t)
		disguised := game.Card{Name: "a face-down creature", TypeLine: "Creature", Power: 2, Toughness: 2, FaceDown: true, FaceDownKind: game.FaceDownDisguised}
		disguised.InstanceID = battlefieldCard(g, opp, disguised)
		murder := murderAt(g, me, disguised.InstanceID)
		id := pushAbilityAW(g, opp, disguised.InstanceID, game.StackItemTriggered, "Ward {2}", nil)
		g.WithWriteLock(func() {
			it := g.StackMeta[id]
			it.Body = game.FaceDownWardBodyKey
			it.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventBecomesTarget, CardID: disguised.InstanceID, StackItemID: murder, Actor: me.ID}}
		})
		wantOwnStackCastVerdicts(t, "under a face-down ward at your Murder", ownStackCastVerdicts(t, g, me, hand), map[string]string{
			"Teferi's Protection": "false", "Heroic Intervention": "false", "Veil of Summer": "true",
		})
	})
}
