package coverage

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// host_trigger_test.go — #7669: AbilityRow.HostTrigger is read off the
// events an Equipment's row watches, so it is held to the printed words, by
// kind and count: a row marked "attacks" is a printed "whenever equipped
// creature attacks", one marked "combat_damage" a printed "deals combat
// damage" (or "deals damage", which combat damage is) that is not to a
// creature. The quoted ability an Equipment gives its creature ("Whenever
// this creature deals combat damage ...") counts, since the catalog may
// write it as the Equipment's own row.

var hostTriggerWords = map[game.HostTrigger]*regexp.Regexp{
	game.HostAttacks:      regexp.MustCompile(`when(?:ever)? (?:this creature or )?(?:equipped|this) creature (?:and at least [a-z]+ other creatures? )?attacks?\b(?: or)?`),
	game.HostCombatDamage: regexp.MustCompile(`when(?:ever)? (?:this creature or )?(?:equipped|this) creature deals (?:combat )?damage(?: to (?:a|a blocking) creature)?`),
}

// equipWords is an equip or reconfigure line: the fixture has no type line.
var equipWords = regexp.MustCompile(`(?m)^(?:equip|reconfigure)\b`)

func TestEquipmentHostTriggersMatchThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	marked := map[game.HostTrigger]int{}
	for _, s := range effects.All() {
		base, face, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok || len(s.Triggered) == 0 {
			continue
		}
		// A back face's Spec carries its number.
		n, _ := strconv.Atoi(face)
		if n >= len(card.AllFaces()) {
			continue
		}
		text := strings.ToLower(oracletext.StripReminder(card.AllFaces()[n].Text))
		if !equipWords.MatchString(text) {
			continue
		}
		rows := map[game.HostTrigger]int{}
		for _, r := range game.AbilityRowsOf(game.Card{Name: s.Name, OracleID: s.OracleID, TypeLine: "Artifact — Equipment"}) {
			if r.HostTrigger != "" {
				rows[r.HostTrigger]++
				marked[r.HostTrigger]++
			}
		}
		for kind, re := range hostTriggerWords {
			printed, quoted := 0, 0
			for _, m := range re.FindAllString(text, -1) {
				switch {
				case strings.HasSuffix(m, " or") || strings.HasSuffix(m, " creature") && strings.Contains(m, "damage"):
					// "Attacks or blocks" watches two events and is not read.
				case strings.HasPrefix(m, "when") && strings.Contains(m, " this creature ") && !strings.Contains(m, "equipped"):
					quoted++
				default:
					printed++
				}
			}
			if got := rows[kind]; got < printed || got > printed+quoted {
				t.Errorf("%s has %d rows marked %q and prints %d (and %d quoted): a row that watches attacks or damage for something "+
					"else is wrapped in effects.NotHostTrigger; one that is the host's trigger watches that event alone",
					s.Name, got, kind, printed, quoted)
			}
		}
	}
	for kind := range hostTriggerWords {
		if marked[kind] == 0 {
			t.Errorf("no Equipment row is marked %q — a guard that reads nothing passes everything", kind)
		}
	}
}
