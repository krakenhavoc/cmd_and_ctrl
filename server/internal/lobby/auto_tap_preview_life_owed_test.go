package lobby

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_life_owed_test.go — #8676. The payment's own life
// comes off the auto-tapper's pain budget: an activation's "Pay N life"
// and Phyrexian life (#7937), and a cast's "pay X life", Phyrexian life,
// alternative or optional cost's life, commander tax in life and target
// tax (tap71, #8664). The preview planned with none of it, so the cast
// modal listed City of Brass and the click was then refused for want of
// mana. Each test asks the preview, then makes the click on the same
// board, and holds the two to one answer.

const (
	lifeOwedGreedOracle       = "1ff62220-be95-4901-b8d8-812b9a1a1b0a"
	lifeOwedCityOfBrassOracle = "f25351e3-539b-4bbc-b92d-6480acf4d722"
	lifeOwedToxicDelugeOracle = "afaef788-34d1-460b-b884-9d7ae6ddeb18"
	lifeOwedDismemberOracle   = "fd74f8eb-0253-42dd-8277-186d4934da38"
)

// lifeOwedBoard is Alice in her main phase at `life`, with City of Brass
// and `swamps` Swamps untapped. It returns City's ID.
func lifeOwedBoard(t *testing.T, life, swamps int) (*previewFixture, uuid.UUID) {
	t.Helper()
	f := newPreviewFixture(t)
	f.mainPhase()
	g := f.game()
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			if p.ID == f.alice {
				p.Life = life
			}
		}
	})
	city := f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "City of Brass", TypeLine: "Land", OracleID: lifeOwedCityOfBrassOracle}, 1)[0]
	if swamps > 0 {
		f.lands("Swamp", swamps)
	}
	return f, city
}

func lifeOwedPlans(got previewBody, id uuid.UUID) bool {
	for _, p := range got.Plan {
		if p == id.String() {
			return true
		}
	}
	return false
}

// Greed ({B}, Pay 2 life: draw a card) at 3 life with only City of Brass:
// 2 life and City's 1 damage leave 0, so the activation is refused
// (#7937) and the preview now says so. At 4 life both plan City.
func TestAutoTapPreviewAbilityOwesItsOwnLife(t *testing.T) {
	for _, tc := range []struct {
		life int
		ok   bool
	}{{3, false}, {4, true}} {
		f, city := lifeOwedBoard(t, tc.life, 0)
		greed := f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "Greed", TypeLine: "Enchantment", OracleID: lifeOwedGreedOracle}, 1)[0]
		got := f.previewAbility(greed, "")
		if got.OK != tc.ok {
			t.Errorf("Greed at %d life, City of Brass: preview ok=%v plan=%v, want ok=%v", tc.life, got.OK, got.Plan, tc.ok)
		}
		if tc.ok && !lifeOwedPlans(got, city) {
			t.Errorf("Greed at %d life: plan %v, want City of Brass", tc.life, got.Plan)
		}
		err := f.activate(greed, nil)
		if (err == nil) != tc.ok {
			t.Errorf("Greed at %d life: activation err = %v, but the preview said ok=%v", tc.life, err, got.OK)
		}
	}
}

// Toxic Deluge ({2}{B}, pay X life) at X = 3 with Swamp, Swamp, City of
// Brass: at 4 life, 3 life and City's 1 leave 0, so the cast is refused
// (#8664) and the preview with ?x=3 now says so. At 5 life both plan City.
func TestAutoTapPreviewCastOwesItsPayXLife(t *testing.T) {
	for _, tc := range []struct {
		life int
		ok   bool
	}{{4, false}, {5, true}} {
		f, city := lifeOwedBoard(t, tc.life, 2)
		deluge := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: lifeOwedToxicDelugeOracle}, 1)[0]
		got := f.preview(deluge, 3)
		if got.OK != tc.ok {
			t.Errorf("Toxic Deluge X=3 at %d life: preview ok=%v plan=%v, want ok=%v", tc.life, got.OK, got.Plan, tc.ok)
		}
		if tc.ok && !lifeOwedPlans(got, city) {
			t.Errorf("Toxic Deluge X=3 at %d life: plan %v, want City of Brass", tc.life, got.Plan)
		}
		if cast := f.castsWithAutoTap(deluge, game.CastSpellParams{XValue: 3}); cast != tc.ok {
			t.Errorf("Toxic Deluge X=3 at %d life: cast went through = %v, but the preview said ok=%v", tc.life, cast, got.OK)
		}
	}
}

// Dismember ({1}{B/P}{B/P}) with both symbols paid by life and only City
// of Brass for the {1}: at 5 life, 4 life and City's 1 leave 0. The
// Phyrexian life claimed (?phyrexian=2) is owed too.
func TestAutoTapPreviewCastOwesItsPhyrexianLife(t *testing.T) {
	for _, tc := range []struct {
		life int
		ok   bool
	}{{5, false}, {6, true}} {
		f, city := lifeOwedBoard(t, tc.life, 0)
		dismember := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Dismember", TypeLine: "Instant", ManaCost: "{1}{B/P}{B/P}", OracleID: lifeOwedDismemberOracle}, 1)[0]
		target := f.spawn(f.bob, game.ZoneBattlefield, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, 1)[0]
		got := f.previewWith(dismember, "&phyrexian=2")
		if got.OK != tc.ok {
			t.Errorf("Dismember by 4 life at %d life: preview ok=%v plan=%v, want ok=%v", tc.life, got.OK, got.Plan, tc.ok)
		}
		if tc.ok && !lifeOwedPlans(got, city) {
			t.Errorf("Dismember at %d life: plan %v, want City of Brass", tc.life, got.Plan)
		}
		cast := f.castsWithAutoTap(dismember, game.CastSpellParams{
			PhyrexianLife: 2,
			Targets:       []game.TargetRef{{Kind: game.TargetCard, ID: target}},
		})
		if cast != tc.ok {
			t.Errorf("Dismember by 4 life at %d life: cast went through = %v, but the preview said ok=%v", tc.life, cast, got.OK)
		}
	}
}

// optional_best (#7760) plans each count of an optional cost as the cast
// would pay it, so the cast's own life is owed there too. A {B/P} sorcery
// with "Kicker {1}", its symbol paid by life, and only City of Brass: at
// 3 life the kicked cast's 2 life and City's 1 leave 0, so the kicker is
// not payable, and the kicked click is refused. At 4 life both pay it.
func TestAutoTapPreviewOptionalBestOwesTheCastsLife(t *testing.T) {
	const kicked = "test-lobby-8676-phyrexian-kicker"
	prev := game.CatalogOptionalCosts
	game.CatalogOptionalCosts = func(id string) []game.AdditionalCost {
		if id == kicked {
			return []game.AdditionalCost{{Optional: true, Key: game.KickerKey, ManaCost: "{1}", Label: "Kicker {1}"}}
		}
		if prev != nil {
			return prev(id)
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogOptionalCosts = prev })

	for _, tc := range []struct {
		life, best int
	}{{3, 0}, {4, 1}} {
		f, _ := lifeOwedBoard(t, tc.life, 0)
		card := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Kicked Probe", TypeLine: "Sorcery", ManaCost: "{B/P}", OracleID: kicked}, 1)[0]
		resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?card=" + card.String() + "&phyrexian=1&optional_best=1")
		var body struct {
			OptionalBest []optionalBestView `json:"optional_best"`
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		resp.Body.Close()
		if len(body.OptionalBest) != 1 || body.OptionalBest[0].Best != tc.best {
			t.Errorf("{B/P} by life, kicker {1}, City of Brass, %d life: optional_best = %v, want best %d", tc.life, body.OptionalBest, tc.best)
		}
		kickedCast := f.castsWithAutoTap(card, game.CastSpellParams{PhyrexianLife: 1, OptionalCosts: []int{0}})
		if kickedCast != (tc.best == 1) {
			t.Errorf("%d life: the kicked cast went through = %v, but optional_best said %d", tc.life, kickedCast, tc.best)
		}
	}
}

// #9403: `life_owed` is that life without the Phyrexian symbols, for the
// client's Phyrexian picker.
func TestAutoTapPreviewReportsTheLifeOwed(t *testing.T) {
	f, _ := lifeOwedBoard(t, 20, 2)
	deluge := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: lifeOwedToxicDelugeOracle}, 1)[0]
	greed := f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "Greed", TypeLine: "Enchantment", OracleID: lifeOwedGreedOracle}, 1)[0]
	dismember := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Dismember", TypeLine: "Instant", ManaCost: "{1}{B/P}{B/P}", OracleID: lifeOwedDismemberOracle}, 1)[0]
	for _, tc := range []struct {
		name  string
		card  uuid.UUID
		query string
		want  int
	}{
		{"Toxic Deluge at X=3", deluge, "&x=3", 3},
		{"Greed", greed, "&ability=0", 2},
		{"Dismember with both symbols claimed", dismember, "&phyrexian=2", 0},
	} {
		var body struct {
			LifeOwed int `json:"life_owed"`
		}
		f.previewInto(t, tc.card, tc.query, &body)
		if body.LifeOwed != tc.want {
			t.Errorf("%s: life_owed = %d, want %d", tc.name, body.LifeOwed, tc.want)
		}
	}
}

// previewInto decodes the raw preview of `card` into `body`.
func (f *previewFixture) previewInto(t *testing.T, card uuid.UUID, query string, body any) {
	t.Helper()
	resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?card=" + card.String() + query)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(body); err != nil {
		t.Fatalf("decode: %v", err)
	}
}
