package legal

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A sacrifice cost is an outlet when it can eat a creature, and a price
// when it names a land, a token kind or a plain artifact.
func TestSacrificeInteracts(t *testing.T) {
	outlets := []string{
		"a creature", "another creature", "an artifact or creature", "a permanent",
		"another black creature", "a Goblin", "two Eldrazi", "an artifact creature",
	}
	prices := []string{
		"a land", "a Food", "a Treasure", "three Clues", "two artifacts",
		"a noncreature artifact", "a Swamp and a Forest", "a Desert", "a token",
	}
	for _, l := range outlets {
		if !sacrificeInteracts(&game.TargetSpec{Label: l}) {
			t.Errorf("sacrifice %q should be an outlet", l)
		}
	}
	for _, l := range prices {
		if sacrificeInteracts(&game.TargetSpec{Label: l}) {
			t.Errorf("sacrifice %q is a price, not an outlet", l)
		}
	}
	if sacrificeInteracts(nil) {
		t.Error("no sacrifice cost is not an outlet")
	}
}

// #3825: a sweep reaches the seat only when the seat controls something of
// the class it matches. Matches is an upper bound (Sweep.Partial), so a
// miss is certain and a hit is a possibility.
func TestSweepReaches(t *testing.T) {
	g := game.NewGame()
	seat, opp := uuid.New(), uuid.New()
	put := func(owner uuid.UUID, typeLine, cost string) {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Controller: owner, Owner: owner, TypeLine: typeLine, ManaCost: cost})
	}
	put(seat, "Basic Land — Swamp", "")
	put(seat, "Artifact", "{3}")
	put(opp, "Creature — Bear", "{1}{G}")

	cases := []struct {
		m    game.SweepMatch
		want bool
	}{
		{game.SweepCreatures, false},
		{game.SweepCreaturesManaValue3OrLess, false},
		{game.SweepCreaturesManaValue4OrMore, false},
		{game.SweepAttackingCreatures, false},
		{game.SweepCreaturesPower4OrMore, false},
		{game.SweepEnchantments, false},
		{game.SweepColoredManaValueXOrLess, false},
		{game.SweepArtifacts, true},
		{game.SweepArtifactsAndEnchantments, true},
		{game.SweepNonlandPermanents, true},
		{game.SweepAllPermanents, true},
		{"", true}, // an unnamed class is a stop over a miss
	}
	for _, tc := range cases {
		if got := sweepReaches(g, seat, tc.m); got != tc.want {
			t.Errorf("sweepReaches(%q) = %v, want %v", tc.m, got, tc.want)
		}
	}

	put(seat, "Creature — Bear", "{1}{G}")
	for _, m := range []game.SweepMatch{game.SweepCreatures, game.SweepCreaturesManaValue3OrLess, game.SweepColoredManaValueXOrLess} {
		if !sweepReaches(g, seat, m) {
			t.Errorf("sweepReaches(%q) = false with a 2-mana creature of the seat's", m)
		}
	}
	if sweepReaches(g, seat, game.SweepCreaturesManaValue4OrMore) {
		t.Error("a 2-mana creature is not in the 4-or-more class")
	}
	// #3615: Aetherize's class is the creatures attacking now.
	if sweepReaches(g, seat, game.SweepAttackingCreatures) {
		t.Error("a creature that is not attacking is not in the attacking class")
	}
	g.Battlefield.Cards[len(g.Battlefield.Cards)-1].AttackingTarget = opp
	if !sweepReaches(g, seat, game.SweepAttackingCreatures) {
		t.Error("sweepReaches(attacking_creatures) = false with an attacking creature of the seat's")
	}
	// #6788: Elspeth, Sun's Champion's −3 reaches a creature of power 4
	// or more, and not the 2/2 Bear.
	if sweepReaches(g, seat, game.SweepCreaturesPower4OrMore) {
		t.Error("a creature with no power is not in the power-4-or-more class")
	}
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Controller: seat, Owner: seat, TypeLine: "Creature — Wurm", ManaCost: "{6}", Power: 6, Toughness: 6})
	if !sweepReaches(g, seat, game.SweepCreaturesPower4OrMore) {
		t.Error("sweepReaches(creatures_power_4_or_greater) = false with a 6/6 of the seat's")
	}
}

// ADR 0142 owner answer 3: with the text read gone, a row that declares
// nothing (an ability carried on a card instance) interacts, and a
// declared row is read from its declaration alone, whatever its label
// says.
func TestUndeclaredRowInteracts(t *testing.T) {
	cases := []struct {
		name      string
		ab        game.ActivatedAbilityShape
		targeted  bool
		interacts bool
		combat    bool
	}{
		{name: "undeclared draw", ab: game.ActivatedAbilityShape{Label: "{T}: Draw a card."}, interacts: true},
		{name: "undeclared, announced with a target", ab: game.ActivatedAbilityShape{Label: "{T}: Draw a card."}, targeted: true},
		{name: "declared value, printed regenerate", ab: game.ActivatedAbilityShape{
			Label: "{1}{G}: Regenerate this creature.", Purpose: game.Purpose{Answers: game.AnswerValue},
		}},
		{name: "declared protect, printed draw", ab: game.ActivatedAbilityShape{
			Label: "{T}: Draw a card.", Purpose: game.Purpose{Answers: game.AnswerProtect},
		}, interacts: true},
		{name: "declared combat grant", ab: game.ActivatedAbilityShape{
			Label: "{B}: This creature gains deathtouch until end of turn.", Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
		}, combat: true},
	}
	for _, c := range cases {
		var targets []game.TargetRef
		if c.targeted {
			targets = []game.TargetRef{{Kind: game.TargetCard}}
		}
		interacts, combat := untargetedFlags(nil, uuid.Nil, nil, game.ZoneBattlefield, c.ab, targets)
		if interacts != c.interacts || combat.any != c.combat {
			t.Errorf("%s: interacts=%v combat_interacts=%v, want %v/%v", c.name, interacts, combat.any, c.interacts, c.combat)
		}
	}
}

// ADR 0142 amendment (2026-10-10): an "up to one target" row is announced
// with no target beside its targeted moves. The empty announcement reads
// the row's declaration, so a row declared value does not interact, and a
// row declared protect does; a targeted announcement carries has_targets
// and sets neither.
func TestUpToOneTargetRowReadsItsDeclaration(t *testing.T) {
	upTo := &game.TargetSpec{Min: 0, Max: 1}
	value := game.ActivatedAbilityShape{
		Label:   "{2}, Exile this artifact: Shuffle any number of target cards from your graveyard into your library.",
		Targets: upTo, Purpose: game.Purpose{Answers: game.AnswerValue},
	}
	protect := game.ActivatedAbilityShape{
		Label:   "{T}: Choose any number of target creatures. Each gains persist until end of turn.",
		Targets: upTo, Purpose: game.Purpose{Answers: game.AnswerProtect},
	}
	if interacts, combat := untargetedFlags(nil, uuid.Nil, nil, game.ZoneBattlefield, value, nil); interacts || combat.any {
		t.Errorf("value, no target: interacts=%v combat=%v, want neither", interacts, combat.any)
	}
	if interacts, _ := untargetedFlags(nil, uuid.Nil, nil, game.ZoneBattlefield, protect, nil); !interacts {
		t.Error("protect, no target: want interacts")
	}
	targeted := []game.TargetRef{{Kind: game.TargetCard}}
	if interacts, combat := untargetedFlags(nil, uuid.Nil, nil, game.ZoneBattlefield, protect, targeted); interacts || combat.any {
		t.Error("a targeted announcement sets no interacts (has_targets stops you)")
	}
}

// #3555 (ADR 0009 amendment, owner 2026-10-15): protect, survive, pump, prevent
// and sac_outlet interact only against a threat, and otherwise count in
// the combat tier. remove and restrict are not gated, so a row that
// declares one of them beside a gated answer still interacts. Owner
// answer 4's threatened self-sacrifice interacts whatever the gate says.
func TestAnswerFlagsThreatGate(t *testing.T) {
	cases := []struct {
		name                         string
		answers                      game.Answers
		threatened, fighting, threat bool
		interacts, combat, defender  bool
	}{
		{name: "sac_outlet, no threat", answers: game.AnswerSacOutlet, combat: true},
		{name: "sac_outlet, threat", answers: game.AnswerSacOutlet, threat: true, interacts: true},
		{name: "protect, no threat", answers: game.AnswerProtect, combat: true},
		{name: "pump, threat", answers: game.AnswerPump, threat: true, interacts: true},
		{name: "prevent, no threat", answers: game.AnswerPrevent, combat: true},
		{name: "remove, no threat", answers: game.AnswerRemove, interacts: true},
		{name: "restrict, no threat", answers: game.AnswerRestrict, interacts: true},
		{name: "protect|remove, no threat", answers: game.AnswerProtect | game.AnswerRemove, interacts: true},
		{name: "pump|makes_blocker, no threat", answers: game.AnswerPump | game.AnswerMakesBlocker, combat: true},
		{name: "makes_blocker alone", answers: game.AnswerMakesBlocker, combat: true, defender: true},
		{name: "value, threat", answers: game.AnswerValue, threat: true},
		{name: "value, self-sacrifice threatened", answers: game.AnswerValue, threatened: true, interacts: true},
		{name: "protect, self-sacrifice threatened", answers: game.AnswerProtect, threatened: true, interacts: true},
		{name: "value, fighting", answers: game.AnswerValue, fighting: true, combat: true},
	}
	for _, c := range cases {
		interacts, combat := answerFlags(c.answers, c.threatened, c.fighting, c.threat)
		if interacts != c.interacts || combat.any != c.combat || combat.defenderOnly != c.defender {
			t.Errorf("%s: interacts=%v combat=%v defender=%v, want %v/%v/%v",
				c.name, interacts, combat.any, combat.defenderOnly, c.interacts, c.combat, c.defender)
		}
	}
}
