package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_saves_source_only_test.go — #8243, the rows that save
// only their own source through other bodies than Mondrak's and Blight
// Mamba's, `protect` rows included, and what still has to stop for them:
// removal aimed at the source or at what it is attached to, removal that
// hits more than it targets, a wipe, combat, and a payment that gives up
// the target.

const (
	oidMurderSS  = "8243b000-0000-4000-8000-000000000001"
	oidPulseSS   = "8243b000-0000-4000-8000-000000000002"
	oidStarSS    = "48220e6c-5752-46e0-9b7f-f0eef274d929"
	oidBeamSS    = "5c208258-f987-4d41-8eee-62e188d47ffb"
	oidNimSS     = "83d2ff7f-4d6e-4cc0-b8a9-3c5b3236eea0"
	oidWingsSS   = "7d892d61-5a69-4500-9fb2-7cf50728aedd"
	oidMysticsSS = "12134f7d-433a-416a-b668-c1a21984c94b"
	oidMorphSS   = "19f233b2-8be6-4172-abf9-b132fc3393d9"
	oidYahenniSS = "fdba89eb-1cf5-46e6-9d09-1adb9bc40fcd"
	oidEfreetSS  = "7c158405-d3ef-4c10-a504-7b061ef71a74"
	oidThornSS   = "55a59d01-b2cf-4c17-89c5-ce8312a85740"
)

// sourceOnlyRows is one real card for each shape of a row that saves only
// its source: `card` is it on the battlefield, `row` a part of the row's
// label.
var sourceOnlyRows = []struct {
	shape string
	card  game.Card
	row   string
}{
	{"regenerate, its own closure", game.Card{Name: "River Boa", TypeLine: "Creature — Snake", ManaCost: "{1}{G}", OracleID: "86187aed-77ce-4b2d-aab0-0a8f807a9451", Power: 2, Toughness: 1}, "Regenerate"},
	{"regenerate, LrwB1RegenerateThisRow", game.Card{Name: "Wall of Bone", TypeLine: "Creature — Skeleton Wall", ManaCost: "{2}{B}", OracleID: "8ffe4986-9e09-4421-ad26-296a4c0df9e4", Power: 1, Toughness: 4}, "Regenerate"},
	{"gains indestructible (survive)", game.Card{Name: "Thornling", TypeLine: "Creature — Elemental Shapeshifter", ManaCost: "{3}{G}{G}", OracleID: oidThornSS, Power: 4, Toughness: 4}, "indestructible"},
	{"gains indestructible (protect)", game.Card{Name: "Adanto Vanguard", TypeLine: "Creature — Vampire Soldier", ManaCost: "{1}{W}", OracleID: "91c380f6-2c41-48b7-9f07-104e8659e397", Power: 1, Toughness: 1}, "indestructible"},
	{"gains shroud", game.Card{Name: "Morphling", TypeLine: "Creature — Shapeshifter", ManaCost: "{3}{U}{U}", OracleID: oidMorphSS, Power: 3, Toughness: 3}, "gains shroud"},
	{"gains protection from a chosen color", game.Card{Name: "Knight of Dawn", TypeLine: "Creature — Human Knight", ManaCost: "{1}{W}{W}", OracleID: "51262155-f1be-45a8-a21f-94e920a93e55", Power: 2, Toughness: 2}, "protection"},
	{"returns to hand", game.Card{Name: "Blinking Spirit", TypeLine: "Creature — Spirit", ManaCost: "{3}{W}", OracleID: "a26f6958-9bc8-46f8-8ca7-7f55098e1291", Power: 2, Toughness: 2}, "Return this creature"},
	{"exiled until the end step", game.Card{Name: "Aetherling", TypeLine: "Creature — Shapeshifter", ManaCost: "{4}{U}{U}", OracleID: "b980bf11-9e12-4ee9-83c1-45706d9ae344", Power: 4, Toughness: 5}, "Exile this creature"},
}

// sourceOnlyBoard is surviveBoard with `c` beside it and every color of
// mana for its rows.
func sourceOnlyBoard(t *testing.T, c game.Card) (g *game.Game, me, opp *game.Player, bear, row uuid.UUID) {
	t.Helper()
	g, me, opp, _, bear, _, _ = surviveBoard(t)
	withOracleTexts(t, map[string]string{
		oidMurderSS: "Destroy target creature.",
		oidPulseSS:  "Destroy target nonland permanent and all other permanents with the same name as that permanent.",
		oidStarSS:   "Destroy target land. Star of Extinction deals 20 damage to each creature and each planeswalker.",
		oidBeamSS:   "Radiance — Cleansing Beam deals 2 damage to target creature and each other creature that shares a color with it.",
	})
	row = battlefieldCard(g, me, c)
	for _, l := range [][2]string{{"Swamp", "Swamp"}, {"Forest", "Forest"}, {"Island", "Island"}} {
		lands(g, me, l[0], l[1], 3)
	}
	return g, me, opp, bear, row
}

// rowVerdict is "true" when a move of `source`'s whose label holds `row`
// answers now, else the verdict of the first one.
func rowVerdict(t *testing.T, g *game.Game, me *game.Player, source uuid.UUID, row string) string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	got := ""
	for _, m := range movesFrom(moves, source, legal.KindActivate) {
		if !strings.Contains(m.Label, row) {
			continue
		}
		if v := verdictString(m.AnswersNow); got == "" || v == "true" {
			got = v
		}
	}
	if got == "" {
		t.Fatalf("no %q move from %s: %v", row, source, labels(moves))
	}
	return got
}

func murderSS(oid string) game.Card {
	return game.Card{Name: "Removal", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oid}
}

func at(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }

func TestAnswersNowSourceOnlyRowsReadTheirSource(t *testing.T) {
	for _, r := range sourceOnlyRows {
		for _, tc := range []struct {
			name string
			push func(g *game.Game, opp *game.Player, bear, row uuid.UUID)
			want string
		}{
			{"a Murder at your other creature", func(g *game.Game, opp *game.Player, bear, _ uuid.UUID) {
				pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
			}, "false"},
			{"a Murder at it", func(g *game.Game, opp *game.Player, _, row uuid.UUID) {
				pushSpellAW(g, opp, murderSS(oidMurderSS), at(row))
			}, "true"},
			{"a Murder at each", func(g *game.Game, opp *game.Player, bear, row uuid.UUID) {
				pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
				pushSpellAW(g, opp, murderSS(oidMurderSS), at(row))
			}, "true"},
			{"an untargeted wipe", func(g *game.Game, opp *game.Player, _, _ uuid.UUID) {
				pushSpellAW(g, opp, game.Card{Name: "Wrath", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}"})
			}, "true"},
			{"a Murder at your other creature under a wipe", func(g *game.Game, opp *game.Player, bear, _ uuid.UUID) {
				pushSpellAW(g, opp, game.Card{Name: "Wrath", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}"})
				pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
			}, "true"},
			{"Star of Extinction at your land", func(g *game.Game, opp *game.Player, _, _ uuid.UUID) {
				var land uuid.UUID
				for _, c := range g.Battlefield.Cards {
					if c.IsLand() && c.Controller != opp.ID {
						land = c.InstanceID
					}
				}
				pushSpellAW(g, opp, game.Card{Name: "Star of Extinction", TypeLine: "Sorcery", ManaCost: "{5}{R}{R}", OracleID: oidStarSS}, at(land))
			}, "true"},
			{"Cleansing Beam at your other creature", func(g *game.Game, opp *game.Player, bear, _ uuid.UUID) {
				pushSpellAW(g, opp, game.Card{Name: "Cleansing Beam", TypeLine: "Instant", ManaCost: "{4}{R}", OracleID: oidBeamSS}, at(bear))
			}, "true"},
		} {
			t.Run(r.shape+"/"+tc.name, func(t *testing.T) {
				g, me, opp, bear, row := sourceOnlyBoard(t, r.card)
				tc.push(g, opp, bear, row)
				if got := rowVerdict(t, g, me, row, r.row); got != tc.want {
					t.Errorf("%s under %s: answers_now %s, want %s", r.card.Name, tc.name, got, tc.want)
				}
			})
		}
	}
}

// TestAnswersNowSourceOnlyRowsInCombat: a creature of yours in the fight
// keeps the stop while an opponent's spell is aimed at another.
func TestAnswersNowSourceOnlyRowsInCombat(t *testing.T) {
	for _, r := range sourceOnlyRows {
		t.Run(r.shape, func(t *testing.T) {
			g, me, opp, bear, row := sourceOnlyBoard(t, r.card)
			attacker := battlefieldCard(g, opp, creature("Attacker", "{4}{G}", 5, 5))
			set := func(id uuid.UUID, to func(c *game.Card)) {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
						to(c)
					}
				}
			}
			advanceTo(t, g, game.StepDeclareAttackers)
			set(attacker, func(c *game.Card) { c.AttackingTarget = me.ID })
			advanceTo(t, g, game.StepDeclareBlockers)
			set(row, func(c *game.Card) { c.BlockingTarget = attacker })
			pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
			if got := rowVerdict(t, g, me, row, r.row); got != "true" {
				t.Errorf("%s blocking, under a Murder at another creature: answers_now %s, want true", r.card.Name, got)
			}
		})
	}
}

// TestAnswersNowSourceOnlyRowsWithTheirTarget: removal aimed at another
// permanent that takes the source along keeps the stop.
func TestAnswersNowSourceOnlyRowsWithTheirTarget(t *testing.T) {
	t.Run("Shimmering Wings", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			onHost bool
			want   string
		}{{"its host", true, "true"}, {"another creature", false, "false"}} {
			g, me, opp, bear, wings := sourceOnlyBoard(t, game.Card{Name: "Shimmering Wings", TypeLine: "Enchantment — Aura", ManaCost: "{U}", OracleID: oidWingsSS})
			other := battlefieldCard(g, me, creature("Your Other Bear", "{1}{G}", 2, 2))
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.InstanceID == wings {
					c.AttachedTo = at(bear)
				}
			}
			target := other
			if tc.onHost {
				target = bear
			}
			pushSpellAW(g, opp, murderSS(oidMurderSS), at(target))
			if got := rowVerdict(t, g, me, wings, "Return this Aura"); got != tc.want {
				t.Errorf("Shimmering Wings under a Murder at %s: answers_now %s, want %s", tc.name, got, tc.want)
			}
		}
	})
	t.Run("a permanent with its name", func(t *testing.T) {
		boa := sourceOnlyRows[0].card
		g, me, opp, _, row := sourceOnlyBoard(t, boa)
		twin := battlefieldCard(g, me, boa)
		pushSpellAW(g, opp, murderSS(oidPulseSS), at(twin))
		if got := rowVerdict(t, g, me, row, "Regenerate"); got != "true" {
			t.Errorf("River Boa under Maelstrom Pulse at its twin: answers_now %s, want true", got)
		}
	})
}

// TestAnswersNowSourceOnlyRowsKeepTheirOtherKinds: the payment that gives
// up the targeted creature answers, with `sac_outlet` declared (Yahenni)
// or not (Nim Shambler), and no other payment does.
func TestAnswersNowSourceOnlyRowsKeepTheirOtherKinds(t *testing.T) {
	for _, c := range []game.Card{
		{Name: "Yahenni, Undying Partisan", TypeLine: "Legendary Creature — Aetherborn Vampire", ManaCost: "{2}{B}", OracleID: oidYahenniSS, Power: 2, Toughness: 2},
		{Name: "Nim Shambler", TypeLine: "Creature — Zombie", ManaCost: "{2}{B}{B}", OracleID: oidNimSS, Power: 2, Toughness: 1},
	} {
		t.Run(c.Name, func(t *testing.T) {
			g, me, opp, bear, row := sourceOnlyBoard(t, c)
			pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
			givePriority(g, me)
			paid, others := 0, 0
			for _, m := range movesFrom(legal.EnumerateFor(g, me.ID), row, legal.KindActivate) {
				got := verdictString(m.AnswersNow)
				if paramsName(m, bear) {
					paid++
					if got != "true" {
						t.Errorf("%s sacrificing the target: answers_now %s, want true", c.Name, got)
					}
				} else {
					others++
					if got != "false" {
						t.Errorf("%s sacrificing another creature (%s): answers_now %s, want false", c.Name, m.Label, got)
					}
				}
			}
			if paid == 0 || others == 0 {
				t.Fatalf("%d moves sacrifice the target and %d another creature, want both", paid, others)
			}
		})
	}
}

// TestAnswersNowWiderSavesStillStop: rows that save more than their source
// keep the stop under a Murder at another creature: a class-wide protect
// (Aerie Mystics) and a phase out, which takes along what is attached to
// it (Rainbow Efreet). Selfless Spirit and Keldon Mantle are in
// TestAnswersNowSurvivesSourceOnlyReadsItsSource.
func TestAnswersNowWiderSavesStillStop(t *testing.T) {
	for _, r := range []struct {
		card game.Card
		row  string
	}{
		{game.Card{Name: "Aerie Mystics", TypeLine: "Creature — Bird Wizard", ManaCost: "{4}{W}", OracleID: oidMysticsSS, Power: 3, Toughness: 3}, "gain shroud"},
		{game.Card{Name: "Rainbow Efreet", TypeLine: "Creature — Efreet", ManaCost: "{3}{U}", OracleID: oidEfreetSS, Power: 3, Toughness: 1}, "phases out"},
	} {
		g, me, opp, bear, row := sourceOnlyBoard(t, r.card)
		pushSpellAW(g, opp, murderSS(oidMurderSS), at(bear))
		if got := rowVerdict(t, g, me, row, r.row); got != "true" {
			t.Errorf("%s under a Murder at your other creature: answers_now %s, want true", r.card.Name, got)
		}
	}
}

// TestAnswersNowSelflessSpiritUnderAStarAtYourLand: a targeted spell that
// also sweeps isn't read against its target alone, for a class-wide save
// either: Star of Extinction aimed at a land kills creatures too.
func TestAnswersNowSelflessSpiritUnderAStarAtYourLand(t *testing.T) {
	g, me, opp, spirit, _, _, _ := surviveBoard(t)
	withOracleTexts(t, map[string]string{oidStarSS: "Destroy target land. Star of Extinction deals 20 damage to each creature and each planeswalker."})
	land := battlefieldCard(g, me, basic("Plains", "Plains"))
	pushSpellAW(g, opp, game.Card{Name: "Star of Extinction", TypeLine: "Sorcery", ManaCost: "{5}{R}{R}", OracleID: oidStarSS}, at(land))
	if got := onlyVerdict(t, g, me, spirit, legal.KindActivate); got != "true" {
		t.Errorf("Selfless Spirit under Star of Extinction at your land: answers_now %s, want true", got)
	}
}
