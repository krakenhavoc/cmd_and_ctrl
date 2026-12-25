package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// player_tap_test.go is #7758 (the owner's decision of 2026-12-24): a {T}
// row whose every target is a player is no response, but at the end step
// just before the seat's turn, as an untargeted {T} row (#7542). A row that
// declares what it answers is judged by that.

var (
	loranPT       = game.Card{Name: "Loran of the Third Path", TypeLine: "Legendary Creature — Human Artificer", ManaCost: "{2}{W}", Power: 2, Toughness: 1, OracleID: "b3d81980-76f2-44e2-b1c9-01e30c726312"}
	shredderPT    = catalogArtifact("Codex Shredder", "Artifact", "ef7b11ab-24e7-4e7c-91a7-920bade6e60b")
	speakerPT     = game.Card{Name: "Blightspeaker", TypeLine: "Creature — Human Rebel Cleric", ManaCost: "{1}{B}", Power: 1, Toughness: 1, OracleID: "0d16e52a-a7d0-4850-b49d-99f7978133e4"}
	medKitPT      = catalogArtifact("Survivor's Med Kit", "Artifact", "fa08400f-b7ca-4c5c-b7ca-a6583b783878")
	relicPT       = catalogArtifact("Relic of Progenitus", "Artifact", "6a9c3401-570c-41cb-a605-75dfa57d6ab7")
	endbringerPT  = game.Card{Name: "Endbringer", TypeLine: "Creature — Eldrazi", ManaCost: "{5}{C}", Power: 5, Toughness: 5, OracleID: "db1ea6e0-4076-49dd-92f7-7e6d7eb65a27"}
	cryptkeeperPT = catalogArtifact("Tormod's Cryptkeeper", "Artifact Creature — Golem", "8c846841-1b44-4bc5-b803-76baaa217548")
)

// playerVerdicts is the verdicts of source's activations that target a
// player, one string when they agree.
func playerVerdicts(t *testing.T, moves []legal.Move, source uuid.UUID, players ...*game.Player) string {
	t.Helper()
	got := targetVerdicts(t, moves, source, legal.KindActivate)
	out := ""
	for _, p := range players {
		v, ok := got[p.ID.String()]
		switch {
		case !ok:
		case out == "":
			out = v
		case out != v:
			t.Fatalf("mixed verdicts %v", got)
		}
	}
	if out == "" {
		t.Fatalf("no activation targets a player: %v", got)
	}
	return out
}

func TestAnswersNowPlayerTapWindow(t *testing.T) {
	spell := func(_ *testing.T, b *kindBoard) {
		pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
	}
	attacked := func(t *testing.T, b *kindBoard) {
		b.attack(t, battlefieldCard(b.g, b.active, firstStriker), b.seat.ID)
	}
	for _, tc := range []struct {
		name   string
		offset int
		step   game.Step
		setup  func(*testing.T, *kindBoard)
		want   string
	}{
		{"the end step just before the seat's turn", 1, game.StepEnd, nil, "true"},
		{"an earlier opponent's end step", 2, game.StepEnd, nil, "false"},
		{"the seat's own end step", 0, game.StepEnd, nil, "false"},
		{"an opponent's upkeep", 2, game.StepUpkeep, nil, "false"}, // turn 2's: the table starts past turn 1's
		{"under an opponent's spell", 1, game.StepPrecombatMain, spell, "false"},
		{"under an opponent's spell in that end step", 1, game.StepEnd, spell, "false"},
		{"attacked", 1, game.StepDeclareAttackers, attacked, "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, tc.offset, loranPT, shredderPT, speakerPT, medKitPT)
			advanceTo(t, b.g, tc.step)
			if tc.setup != nil {
				tc.setup(t, b)
			}
			givePriority(b.g, b.seat)
			if own := b.g.Seats[b.g.Turn.ActiveSeat] == b.seat; own != (tc.offset == 0) {
				t.Fatalf("setup: the seat is the active player: %v", own)
			}
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			for i, name := range []string{"Loran of the Third Path", "Codex Shredder", "Blightspeaker", "Survivor's Med Kit"} {
				if got := playerVerdicts(t, moves, ids[i], b.g.Seats...); got != tc.want {
					t.Errorf("%s: answers_now %s, want %s", name, got, tc.want)
				}
			}
		})
	}
}

// TestAnswersNowPlayerTapKeeps is the rows the class leaves alone.
func TestAnswersNowPlayerTapKeeps(t *testing.T) {
	player := &game.TargetSpec{Label: "target player", Min: 1, Max: 1, Players: true, Mode: "player"}
	row := func(name string, cost game.AbilityCost, p game.Purpose) game.Card {
		c := tapRow(name, cost, p)
		c.ActivatedAbilities[0].Targets = player
		return c
	}
	sorcery := row("sorcery speed", game.AbilityCost{Tap: true}, game.Purpose{})
	sorcery.ActivatedAbilities[0].SorcerySpeed = true
	creature := row("sacrificed creature", game.AbilityCost{Tap: true, SacrificeSelf: true}, game.Purpose{})
	creature.TypeLine, creature.Power, creature.Toughness = "Artifact Creature — Golem", 3, 2
	b, ids := lastTapBoard(t, 1, relicPT, endbringerPT, cryptkeeperPT,
		row("no tap", game.AbilityCost{}, game.Purpose{}),
		row("prevent", game.AbilityCost{Tap: true}, game.Purpose{Answers: game.AnswerPrevent}),
		row("remove", game.AbilityCost{Tap: true}, game.Purpose{Answers: game.AnswerRemove}),
		row("sacrifice", game.AbilityCost{Tap: true, SacrificeSelf: true}, game.Purpose{}),
		creature)
	advanceTo(t, b.g, game.StepPrecombatMain)
	bolt := func(at game.TargetRef) {
		pushSpellAW(b.g, b.active, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidBoltPP}, at)
	}
	bolt(game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
	check := func(want map[int]string) {
		t.Helper()
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		for i, w := range want {
			if got := playerVerdicts(t, moves, ids[i], b.g.Seats...); got != w {
				t.Errorf("row %d: answers_now %s, want %s", i, got, w)
			}
		}
	}
	check(map[int]string{
		0: "true",   // Relic of Progenitus declares graveyard, under a spell
		1: "absent", // Endbringer's "any target" isn't a player-only row
		2: "true",   // Tormod's Cryptkeeper declares graveyard too
		3: "absent", // no {T}
		4: "true",   // declares prevent, and the Bolt is aimed at you
		5: "absent", // declares remove (Q1)
		6: "false",  // a sacrifice in the price: never the last tap
		7: "false",  // a creature that sacrifices itself, nothing aimed at it
	})
	// Owner answer 4: the creature it sacrifices is about to die.
	bolt(game.TargetRef{Kind: game.TargetCard, ID: ids[7]})
	check(map[int]string{2: "true", 7: "absent"})

	b, ids = lastTapBoard(t, 1, row("sacrifice", game.AbilityCost{Tap: true, SacrificeSelf: true}, game.Purpose{}))
	if got := playerVerdicts(t, b.movesAt(t, game.StepEnd), ids[0], b.g.Seats...); got != "false" {
		t.Errorf("a {T}, sacrifice row at the last end step: answers_now %s, want false", got)
	}
	if legal.PlayerTapRow(sorcery.ActivatedAbilities[0]) {
		t.Error("a sorcery-speed row a grant opens keeps its class (#7759), but PlayerTapRow has it")
	}
}

// TestAnswersNowPlayerTapCombatOnly is Brigid, Hero of Kinsbaile: her sweep
// hits only creatures in combat, so she stops the seat only while another
// player's creature attacks or blocks (the owner's decision of 2026-12-24).
func TestAnswersNowPlayerTapCombatOnly(t *testing.T) {
	brigid := game.Card{Name: "Brigid, Hero of Kinsbaile", TypeLine: "Legendary Creature — Kithkin Archer", ManaCost: "{2}{W}{W}", Power: 2, Toughness: 3, OracleID: "929ad5c3-4efe-44c3-93ac-eda432814385"}
	for _, tc := range []struct {
		name, want string
		offset     int
		setup      func(*testing.T, *kindBoard)
	}{
		{"an opponent's spell, nobody attacking", "false", 1, func(t *testing.T, b *kindBoard) {
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		}},
		{"an opponent's creature attacking", "true", 1, func(t *testing.T, b *kindBoard) {
			b.attack(t, battlefieldCard(b.g, b.active, firstStriker), b.seat.ID)
		}},
		{"only the seat's own creature attacking", "false", 0, func(t *testing.T, b *kindBoard) {
			b.attack(t, battlefieldCard(b.g, b.seat, firstStriker), b.g.Seats[(b.g.Turn.ActiveSeat+1)%len(b.g.Seats)].ID)
		}},
		{"the last end step", "false", 1, func(t *testing.T, b *kindBoard) {
			advanceTo(t, b.g, game.StepEnd)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, tc.offset, brigid)
			tc.setup(t, b)
			givePriority(b.g, b.seat)
			if got := playerVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), ids[0], b.g.Seats...); got != tc.want {
				t.Errorf("answers_now %s, want %s", got, tc.want)
			}
		})
	}
}

// TestPlayerTapRowsThatAnswer is the catalog rows of the class that are real
// answers: each declares its kind, so #7758 leaves its stop.
func TestPlayerTapRowsThatAnswer(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		want         game.Answers
	}{
		{"Tormod's Crypt", "1573f7f9-672c-421a-b1ac-3d0d8aea59ca", game.AnswerGraveyard},
		{"Nihil Spellbomb", "b713e49f-1b13-42d1-91f2-cc7a579e7614", game.AnswerGraveyard},
		{"Stone of Erech", "73dad679-1edb-41c9-9d43-56dc93c3e9fe", game.AnswerGraveyard},
		{"Thran Foundry", "88079144-8d8e-4f98-9bee-3762540c94ca", game.AnswerGraveyard},
		{"Guiding Spirit", "c474b52f-2f50-416e-b6c2-07043c7b339d", game.AnswerGraveyard},
		{"Gríma Wormtongue", "8f98806e-c6b7-44af-b436-88acf36d25ec", game.AnswerSacOutlet},
		{"The Karst, Enchanted", "ea06229f-a3c4-473d-a707-2d7b3446a37a", game.AnswerSacOutlet},
		{"Keeper of the Beasts", "86dcdffd-c14f-4e06-a74f-d2c727f55b1c", game.AnswerMakesBlocker},
		{"Brigid, Hero of Kinsbaile", "929ad5c3-4efe-44c3-93ac-eda432814385", game.AnswerRemove},
	} {
		d := game.CatalogLookup(tc.oracle)
		if d == nil || len(d.Activated) == 0 {
			t.Errorf("%s: no catalog row", tc.name)
			continue
		}
		if ab := d.Activated[0]; !legal.PlayerTapRow(ab) || ab.Purpose.Answers != tc.want {
			t.Errorf("%s: in the class %v, declares %s, want %s", tc.name, legal.PlayerTapRow(ab), ab.Purpose.Answers, tc.want)
		}
	}
}
