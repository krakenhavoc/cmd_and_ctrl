package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const knightInBlankArmorOracle = "3fb59fc3-080b-4511-8a47-f7b21dc1532e"

// knightArmorTable is a catalog game whose seat 0 has one sticker sheet,
// Night Brushwagg Ringmaster: the name stickers "Night", "Brushwagg" and
// "Ringmaster".
func knightArmorTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		me.StickerSheets = []game.StickerSheet{deck.StickerSheetOf(cards.Card{
			OracleID: uuid.MustParse(effectstest.NightBrushwaggOracle), Name: "Night Brushwagg Ringmaster",
			TypeLine: effectstest.StickerSheetTypeLine, OracleText: effectstest.NightBrushwaggText,
		})}
	})
	return g, me, g.Seats[1]
}

func knightArmorEnters(t *testing.T, g *game.Game, me *game.Player, sticker string) uuid.UUID {
	t.Helper()
	knight := effectstest.CastAndResolveCreature(t, g, "Knight in _____ Armor", "Creature — Human Knight Performer", knightInBlankArmorOracle)
	pick := effectstest.LatestChooseCardsFor(g, me.ID)
	if pick == nil {
		t.Fatal("no as-enters question offers a name sticker")
	}
	if sticker == "" {
		if err := g.ResolveChooseCards(pick.ID, me.ID, nil); err != nil {
			t.Fatal(err)
		}
	} else {
		effectstest.StkPutOn(t, g, me, knight, "Name sticker “"+sticker+"”", 0)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, knight); c != nil {
			c.Power, c.Toughness = 2, 3 // sturdier than printed, so a point of damage stays marked
		}
	})
	g.BumpLayerVersionForTest()
	return knight
}

func TestKnightInBlankArmorIsProtectedFromItsStickersLetter(t *testing.T) {
	for _, tc := range []struct {
		sticker, source string
		protected       bool
	}{
		{"Night", "Nyxborn Brute", true},
		{"Night", "nameless nemesis", true},
		{"Night", "Grizzly Bears", false},
		{"Ringmaster", "Raging Goblin", true},
		{"Ringmaster", "Nyxborn Brute", false},
		{"", "Nyxborn Brute", false},
	} {
		g, me, opp := knightArmorTable(t)
		knight := knightArmorEnters(t, g, me, tc.sticker)
		k := effectstest.LayeredCard(t, g, knight)
		if !game.HasKeyword(&k, "first strike") || !game.HasKeyword(&k, game.ProtectionFromNameStickerLetters) {
			t.Fatalf("abilities %v: want first strike and the protection", k.Effective().Abilities)
		}
		if tc.sticker != "" && (len(k.Stickers) != 1 || k.Stickers[0].Print.Text != tc.sticker) {
			t.Fatalf("stickers %+v, want %q", k.Stickers, tc.sticker)
		}
		src := effectstest.B12Creature(g, opp.ID, tc.source, "Creature — Beast", 3, 3)
		effectstest.Pr6Damage(t, g, src, knight, 1)
		if dealt := effectstest.Pr6Marked(g, knight) > 0; dealt == tc.protected {
			t.Errorf("sticker %q, source %q: damage dealt=%v, want protected=%v", tc.sticker, tc.source, dealt, tc.protected)
		}
	}
}

// Its own name changes with the sticker (CR 123.6), and the letter is the
// sticker's, so an opponent's targeted spell named with it can't target it.
func TestKnightInBlankArmorCantBeTargetedByAMatchingName(t *testing.T) {
	g, me, opp := knightArmorTable(t)
	knight := knightArmorEnters(t, g, me, "Brushwagg")
	if name := effectstest.LayeredCard(t, g, knight).Effective().Name; name == "Knight in _____ Armor" {
		t.Fatalf("name %q: the name sticker did not change it", name)
	}
	bolt := effectstest.B12Creature(g, opp.ID, "Bolt Brushwagg", "Creature — Beast", 1, 1)
	other := effectstest.B12Creature(g, opp.ID, "Ox", "Creature — Ox", 1, 1)
	var byB, byO bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		k, _ := g.LookupCardForEffect(knight)
		b, _ := g.LookupCardForEffect(bolt)
		o, _ := g.LookupCardForEffect(other)
		byB = game.ProtectedFrom(nil, &k, game.SourceCharacteristics(&b))
		byO = game.ProtectedFrom(nil, &k, game.SourceCharacteristics(&o))
	})
	if !byB || byO {
		t.Fatalf("protected from Bolt Brushwagg=%v (want true), from Ox=%v (want false)", byB, byO)
	}
}
