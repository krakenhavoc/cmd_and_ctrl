package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// q1_narrow_ap3_test.go is ADR 0009's amendment of 2026-12-29, its
// second part (the owner's decisions of 12-29 04:50 ET): #10092's
// narrowing above an opponent's spell, #10094's union for a move that
// declares `remove` with other kinds, and #10095's stop for a removal
// aimed at a permanent an opponent's ability equips or protects.

const (
	oracleEternalWitnessQ1  = "30b24e8e-3b0e-4d8e-90f3-f66eb7c1858c"
	oracleSwiftfootBootsQ1  = "c8b143ad-43ec-4e0d-a440-e348daa31391"
	oracleLightningGreaveQ1 = "ca204b66-8d0c-431a-8d34-282f7c2d17da"
	oracleMotherOfRunesQ1   = "60433b48-d27f-413c-905c-43839b1943f1"
	oracleSkullclampQ1      = "65986c1b-8e51-4604-b685-d82fa7d1263a"
)

func swordsQ1() game.Card {
	return game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW}
}

// pushActivatedQ1 puts `c`'s catalog activated row whose label contains
// `label` on the stack under `by`, from the permanent `src`.
func pushActivatedQ1(t *testing.T, g *game.Game, by *game.Player, src uuid.UUID, c game.Card, label string, targets ...game.TargetRef) {
	t.Helper()
	ref, key := activatedRefAW(t, c, label)
	pushAbilityAW(g, by, src, game.StackItemActivated, key, ref, targets...)
}

// verdictsByTarget is every `kind` move from `source`, keyed by the id
// of its first card target.
func verdictsByTarget(t *testing.T, moves []legal.Move, source uuid.UUID, kind legal.Kind) map[uuid.UUID]*bool {
	t.Helper()
	out := map[uuid.UUID]*bool{}
	for _, m := range movesFrom(moves, source, kind) {
		var p struct {
			Targets []struct {
				Kind string `json:"kind"`
				ID   string `json:"id"`
			} `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("%s: %v", m.Label, err)
		}
		for _, r := range p.Targets {
			if id, err := uuid.Parse(r.ID); err == nil {
				out[id] = m.AnswersNow
				break
			}
		}
	}
	return out
}

// TestAnswersNowRemoveAboveAnOpponentsSpell10092 is #10092: a remove-only
// move is false under an opponent's cast trigger above their spell, and
// keeps no verdict under the spell itself, under a trigger that reaches
// the seat, and when the seat's own item sits above the spell.
func TestAnswersNowRemoveAboveAnOpponentsSpell10092(t *testing.T) {
	bears := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, b *kindBoard)
		want  *bool
	}{
		{"an opponent's trigger that does nothing to you above their spell", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, verdict(false)},
		{"two such triggers from two opponents above the spell", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.other, trackerQ1(), "investigate")
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, verdict(false)},
		{"the spell alone", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
		}, nil},
		{"the spell above the trigger", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
			pushSpellAW(b.g, b.active, bears)
		}, nil},
		{"a drain that reaches you above the spell", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.active, zulaportQ1(), "each opponent loses")
		}, nil},
		{"your own trigger between the spell and the opponent's trigger", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.seat, trackerQ1(), "investigate")
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, nil},
		{"the trigger above two spells, the lower one aimed at your creature", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.other, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt},
				game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, verdict(false)},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			remove := battlefieldCard(b.g, b.seat, declaredRelic(game.AnswerRemove))
			swords := handCard(b.seat, swordsQ1())
			advanceTo(t, b.g, game.StepPrecombatMain)
			c.setup(t, b)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "remove row", remove, legal.KindActivate, c.want)
			wantVerdict(t, moves, "Swords to Plowshares", swords, legal.KindCast, c.want)
		})
	}
}

// TestAnswersNowRemoveWithOtherKinds10094 is #10094: under an opponent's
// ability that does nothing to the seat, a move declaring `remove` with
// other kinds is false when none of the others matches, and true when one
// does (ADR 0142 sweep ruling 4's union). Elsewhere it keeps Q1.
func TestAnswersNowRemoveWithOtherKinds10094(t *testing.T) {
	witness := game.Card{Name: "Eternal Witness", TypeLine: "Creature — Human Shaman", ManaCost: "{1}{G}{G}",
		OracleID: oracleEternalWitnessQ1, Power: 2, Toughness: 1}
	idle := func(t *testing.T, b *kindBoard) { pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate") }
	regrowth := func(t *testing.T, b *kindBoard) {
		card := graveyardCard(b.active, creature("Fallen Bear", "{1}{G}", 2, 2))
		pushTriggerQ1(t, b.g, b.active, witness, "return target card", game.TargetRef{Kind: game.TargetCard, ID: card})
	}
	spell := func(t *testing.T, b *kindBoard) {
		pushSpellAW(b.g, b.active, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	}
	for _, c := range []struct {
		name    string
		answers game.Answers
		setup   func(t *testing.T, b *kindBoard)
		want    *bool
	}{
		{"remove | sac_outlet under an idle trigger", game.AnswerRemove | game.AnswerSacOutlet, idle, verdict(false)},
		{"remove | pump under an idle trigger", game.AnswerRemove | game.AnswerPump, idle, verdict(false)},
		{"remove | makes_blocker under an idle trigger", game.AnswerRemove | game.AnswerMakesBlocker, idle, verdict(false)},
		{"remove | graveyard under a regrowth trigger", game.AnswerRemove | game.AnswerGraveyard, regrowth, verdict(true)},
		{"remove alone under a regrowth trigger", game.AnswerRemove, regrowth, verdict(false)},
		{"remove | sac_outlet under an opponent's spell", game.AnswerRemove | game.AnswerSacOutlet, spell, nil},
		{"remove | sac_outlet, the stack empty", game.AnswerRemove | game.AnswerSacOutlet, func(*testing.T, *kindBoard) {}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			row := battlefieldCard(b.g, b.seat, declaredRelic(c.answers))
			advanceTo(t, b.g, game.StepPrecombatMain)
			c.setup(t, b)
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), c.answers.String()+" row", row, legal.KindActivate, c.want)
		})
	}
}

// TestAnswersNowRemoveAtAContestedPermanent10095 is #10095, the owner's
// "make it smart": under an opponent's ability that targets a permanent
// they control (an equip of Swiftfoot Boots or Lightning Greaves, Mother
// of Runes' protection), a removal the seat can afford that can target
// that permanent stops, and every other removal passes.
func TestAnswersNowRemoveAtAContestedPermanent10095(t *testing.T) {
	boots := game.Card{Name: "Swiftfoot Boots", TypeLine: "Artifact — Equipment", ManaCost: "{2}", OracleID: oracleSwiftfootBootsQ1}
	greaves := game.Card{Name: "Lightning Greaves", TypeLine: "Artifact — Equipment", ManaCost: "{2}", OracleID: oracleLightningGreaveQ1}
	clamp := game.Card{Name: "Skullclamp", TypeLine: "Artifact — Equipment", ManaCost: "{1}", OracleID: oracleSkullclampQ1}
	mother := game.Card{Name: "Mother of Runes", TypeLine: "Creature — Human Cleric", ManaCost: "{W}", OracleID: oracleMotherOfRunesQ1, Power: 1, Toughness: 1}
	equip := func(c game.Card) func(t *testing.T, b *kindBoard, target uuid.UUID) {
		return func(t *testing.T, b *kindBoard, target uuid.UUID) {
			src := battlefieldCard(b.g, b.active, c)
			pushActivatedQ1(t, b.g, b.active, src, c, "Equip", game.TargetRef{Kind: game.TargetCard, ID: target})
		}
	}
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, b *kindBoard, target uuid.UUID)
		mana  bool
	}{
		{"Swiftfoot Boots' equip", equip(boots), true},
		{"Lightning Greaves' equip", equip(greaves), true},
		{"Skullclamp's equip", equip(clamp), true},
		{"Mother of Runes' protection", func(t *testing.T, b *kindBoard, target uuid.UUID) {
			src := battlefieldCard(b.g, b.active, mother)
			pushActivatedQ1(t, b.g, b.active, src, mother, "protection", game.TargetRef{Kind: game.TargetCard, ID: target})
		}, true},
		{"Swiftfoot Boots' equip, the seat unable to pay for Swords", equip(boots), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			if c.mana {
				lands(b.g, b.seat, "Plains", "Plains", 1)
			}
			remove := battlefieldCard(b.g, b.seat, declaredRelic(game.AnswerRemove))
			swords := handCard(b.seat, swordsQ1())
			target := battlefieldCard(b.g, b.active, creature("Commander", "{2}{G}", 4, 4))
			advanceTo(t, b.g, game.StepPrecombatMain)
			c.setup(t, b, target)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			// The untargeted remove row can't reach the creature: it passes.
			wantVerdict(t, moves, "untargeted remove row", remove, legal.KindActivate, verdict(false))
			got := verdictsByTarget(t, moves, swords, legal.KindCast)
			if !c.mana {
				if len(got) != 0 {
					t.Fatalf("Swords offered without a Plains: %v", labels(moves))
				}
				return
			}
			for id, want := range map[uuid.UUID]*bool{target: verdict(true), b.otherBear: verdict(false), b.bear: verdict(false)} {
				v, ok := got[id]
				if !ok {
					t.Fatalf("no Swords move at %s: %v", id, labels(moves))
				}
				if verdictString(v) != verdictString(want) {
					t.Errorf("Swords at %s: answers_now %s, want %s", id, verdictString(v), verdictString(want))
				}
			}
		})
	}
}
