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

var (
	// printedGraveyardLeave is a trigger on cards leaving its controller's
	// graveyard that hurts each opponent. A row that works only on some
	// turn ("during your turn") does not match.
	printedGraveyardLeave = regexp.MustCompile(`^(?:.+ \x{2014} )?whenever (?:.*\b(a|one or more) (creature |)cards?) leaves? your graveyard, .*?(?:deals (\d+) damage to each opponent|each opponent loses (\d+) life)`)
	printedGraveyardExile = regexp.MustCompile(`exile target (?:player|opponent)'s graveyard`)
)

// TestGraveyardLeavePayoffMatchesThePrintedCard holds
// Purpose.GraveyardLeavePayoff (#6767) to the printed card, both ways, and
// Purpose.ExilesTargetGraveyard to a card that prints it.
func TestGraveyardLeavePayoffMatchesThePrintedCard(t *testing.T) {
	// Its row works only at level 2, which the row's purpose cannot say.
	undeclared := map[string]bool{"Advanced Reconstruction": true}
	fx := loadOracleFixture(t)
	payoffs, exiles := 0, 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		var want, got game.GraveyardLeavePayoff
		printsExile, declaresExile := false, false
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			for _, line := range strings.Split(f.Text, "\n") {
				line = strings.ToLower(strings.TrimSpace(oracletext.StripReminder(line)))
				printsExile = printsExile || printedGraveyardExile.MatchString(line)
				if m := printedGraveyardLeave.FindStringSubmatch(line); m != nil {
					want.OncePerBatch, want.CreatureCards = m[1] == "one or more", m[2] != ""
					want.DamageEachOpponent, _ = strconv.Atoi(m[3])
					want.LoseLifeEachOpponent, _ = strconv.Atoi(m[4])
				}
			}
		}
		for _, row := range s.Triggered {
			if p := row.Purpose.GraveyardLeavePayoff; p != nil {
				got = *p
				payoffs++
			}
			declaresExile = declaresExile || row.Purpose.ExilesTargetGraveyard
		}
		for _, row := range s.Activated {
			declaresExile = declaresExile || row.Purpose.ExilesTargetGraveyard
		}
		if undeclared[s.Name] {
			want = game.GraveyardLeavePayoff{}
		}
		if got != want {
			t.Errorf("%s declares GraveyardLeavePayoff %+v, the card prints %+v", s.Name, got, want)
		}
		if declaresExile {
			exiles++
			if !printsExile {
				t.Errorf("%s declares ExilesTargetGraveyard, the card does not print it", s.Name)
			}
		}
	}
	if payoffs == 0 || exiles == 0 {
		t.Fatalf("%d payoffs and %d graveyard exiles declared: the guard reads nothing", payoffs, exiles)
	}
}
