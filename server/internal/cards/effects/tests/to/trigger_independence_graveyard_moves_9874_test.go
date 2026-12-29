package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_graveyard_moves_9874_test.go — #9874, from the
// trig132 audit. #8403's GraveyardWatch.GraveyardMovesOnly was declared
// by 7 rows while 88 more see only cards put into a graveyard or leaving
// one (Yuma's Desert row asked beside a Treasure and a life gain), and a
// card exiled from a library still read as a graveyard move (Turntimber
// Sower asked beside Gonti's exile and a Treasure).

const (
	t132YumaOracle          = "b8a0b967-3b5b-46f5-830b-5c8f1037784a"
	t132DesecratedTomb      = "07ff619a-21ee-44b6-b666-ceab4a78096a"
	t132QuintoriusOracle    = "28b64167-b7ea-4b4f-8434-061298050366"
	impulseOnNoncreature132 = "test-9874-impulse-on-noncreature"
)

// t132Probe is the probe of TestGraveyardOnlyRowsDeclareGraveyardMovesOnly
// and TestGraveyardMovesOnlyRowsMatchNoMoveOutsideAGraveyard: zone moves
// that touch no graveyard, and moves into or out of one.
type t132Move struct {
	name     string
	from, to game.ZoneKind
}

var (
	t132Outside = []t132Move{
		{"a token's entry", "", game.ZoneBattlefield},
		{"an entry from the hand", game.ZoneHand, game.ZoneBattlefield},
		{"an entry from the stack", game.ZoneStack, game.ZoneBattlefield},
		{"an entry from the library", game.ZoneLibrary, game.ZoneBattlefield},
		{"an entry from exile", game.ZoneExile, game.ZoneBattlefield},
		{"an exile from the library", game.ZoneLibrary, game.ZoneExile},
		{"an exile from the hand", game.ZoneHand, game.ZoneExile},
		{"an exile from the battlefield", game.ZoneBattlefield, game.ZoneExile},
		{"a bounce", game.ZoneBattlefield, game.ZoneHand},
		{"a tuck from the battlefield", game.ZoneBattlefield, game.ZoneLibrary},
		{"a tuck from the hand", game.ZoneHand, game.ZoneLibrary},
		{"a tutor to the hand", game.ZoneLibrary, game.ZoneHand},
		{"a card played from exile", game.ZoneExile, game.ZoneHand},
	}
	t132Graveyard = []t132Move{
		{"a mill", game.ZoneLibrary, game.ZoneGraveyard},
		{"a discard", game.ZoneHand, game.ZoneGraveyard},
		{"a death", game.ZoneBattlefield, game.ZoneGraveyard},
		{"a resolved spell", game.ZoneStack, game.ZoneGraveyard},
		{"an exile from the graveyard", game.ZoneGraveyard, game.ZoneExile},
		{"a reanimation", game.ZoneGraveyard, game.ZoneBattlefield},
		{"a regrowth", game.ZoneGraveyard, game.ZoneHand},
	}
	t132TypeLines = []string{
		"Creature — Bear", "Basic Land — Forest", "Land — Desert", "Artifact", "Enchantment",
		"Instant", "Sorcery", "Legendary Planeswalker — Jace", "Legendary Creature — Elf Druid",
		"Artifact Creature — Golem", "Land Creature — Forest Dryad",
	}
)

// t132Prober moves probe cards of every type, owned by the row's
// controller and by an opponent, along each move. The probe card waits in
// the move's destination, as a card that has just moved does.
type t132Prober struct {
	g   *game.Game
	me  *game.Player
	ids map[game.ZoneKind][]uuid.UUID
}

func newT132Prober(t *testing.T) *t132Prober {
	g := effectstest.NewCatalogGame(t)
	p := &t132Prober{g: g, me: g.Seats[0], ids: map[game.ZoneKind][]uuid.UUID{}}
	for _, owner := range []*game.Player{g.Seats[0], g.Seats[1]} {
		for _, tl := range t132TypeLines {
			for _, z := range []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneExile, game.ZoneHand, game.ZoneLibrary} {
				c := game.Card{InstanceID: uuid.New(), Name: "Probe " + tl, TypeLine: tl, Owner: owner.ID, Controller: owner.ID}
				switch z {
				case game.ZoneBattlefield:
					g.Battlefield.PushTop(c)
				case game.ZoneGraveyard:
					owner.Graveyard.PushTop(c)
				case game.ZoneExile:
					g.Exile.PushTop(c)
				case game.ZoneHand:
					owner.Hand.PushTop(c)
				case game.ZoneLibrary:
					owner.Library.PushTop(c)
				}
				p.ids[z] = append(p.ids[z], c.InstanceID)
			}
		}
	}
	return p
}

// matches reports whether row r, on a source its controller controls,
// matches any of moves for any probe card.
func (p *t132Prober) matches(key string, r game.TriggeredAbility, moves []t132Move) (string, bool) {
	src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: p.me.ID, Controller: p.me.ID}
	for _, m := range moves {
		for _, id := range p.ids[m.to] {
			var out bool
			p.g.WithWriteLock(func() {
				out = r.AppliesTo(game.Event{Kind: game.EventZoneMove, CardID: id, Actor: p.me.ID, OldZone: m.from, NewZone: m.to}, src, game.Characteristic{}, p.g)
			})
			if out {
				return m.name, true
			}
		}
	}
	return "", false
}

func watchesZoneMoves(r game.TriggeredAbility) bool {
	for _, k := range r.Watches {
		if k == game.EventZoneMove {
			return true
		}
	}
	return false
}

// t132NotGraveyardOnly are rows the probe reads as graveyard-only but are
// not: what they watch is a permanent leaving the battlefield, which the
// probe's cards, never on the battlefield before they move, can't show.
var t132NotGraveyardOnly = map[string]string{
	"0a094c5f-cefb-4ba1-90c8-dd78ae8efe95": "Kaya, Spirits' Justice: creatures you control put into exile",
	"de41ad94-b9d7-4c2b-bfa6-394d18737228": "Ketramose, the New Dawn: cards put into exile from the battlefield",
}

// Every catalog row that watches zone moves, matches none that leaves
// the graveyards alone and does match one into or out of a graveyard
// declares GraveyardMovesOnly, so the check reads its filter (#9874).
func TestGraveyardOnlyRowsDeclareGraveyardMovesOnly(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	p := newT132Prober(t)
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil || t132NotGraveyardOnly[key] != "" {
			continue
		}
		for i, r := range d.Triggered {
			if r.GraveyardWatch.GraveyardMovesOnly || r.AppliesTo == nil || !watchesZoneMoves(r) {
				continue
			}
			if _, out := p.matches(key, r, t132Outside); out {
				continue
			}
			if m, in := p.matches(key, r, t132Graveyard); in {
				t.Errorf("%s row %d sees only graveyard moves (it matches %s) but does not declare GraveyardMovesOnly", key, i, m)
			}
		}
	}
}

// Every row that declares GraveyardMovesOnly matches no move outside a
// graveyard, for every probe card, and matches one into or out of a
// graveyard, or the probe proves nothing for it.
func TestGraveyardMovesOnlyRowsMatchNoMoveOutsideAGraveyard(t *testing.T) {
	p := newT132Prober(t)
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.GraveyardWatch.GraveyardMovesOnly {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: GraveyardMovesOnly with no AppliesTo matches everything", key, i)
				continue
			}
			if m, out := p.matches(key, r, t132Outside); out {
				t.Errorf("%s row %d declares GraveyardMovesOnly but matches %s", key, i, m)
			}
			if _, in := p.matches(key, r, t132Graveyard); !in {
				t.Errorf("%s row %d declares GraveyardMovesOnly but matches no graveyard move: the probe proves nothing for it", key, i)
			}
		}
	}
	if seen < 80 {
		t.Errorf("%d GraveyardMovesOnly rows, want the 7 of #8403 and the 80 or so of #9874", seen)
	}
}

// registerImpulseProbe is "whenever you cast a noncreature spell, exile
// the top card of your library; you may play it this turn".
func registerImpulseProbe(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: impulseOnNoncreature132, Name: "Impulse Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou, "Impulse Probe — exile the top card, you may play it",
				effects.Do(effects.ExileTopYouMayPlay{N: 1})),
		},
	})
}

// An instant under Young Pyromancer and the impulse probe makes an
// Elemental and exiles the top card. Beside Turntimber Sower or Syr
// Konrad, which see no card moved from a library to exile, no prompt.
func TestGraveyardMoveWatchersDoNotAskBesideALibraryExile(t *testing.T) {
	registerImpulseProbe(t)
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Syr Konrad, the Grim", "Legendary Creature — Human Knight", t65SyrKonradOracle},
		{"Turntimber Sower", "Creature — Elf Druid", t65TurntimberOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			for i := 0; i < 3; i++ {
				effectstest.B02TopOfLibrary(me, "Library Land", "Basic Land — Forest")
			}
			effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Impulse Probe", "Enchantment", impulseOnNoncreature132, false)
			exiled := g.Exile.Size()
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("Young Pyromancer and an impulse exile beside %s asked: %q", w.name, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
				t.Errorf("%d Elementals, want 1", n)
			}
			if g.Exile.Size() != exiled+1 {
				t.Errorf("exile %d → %d, want one card exiled", exiled, g.Exile.Size())
			}
		})
	}
}

// Young Pyromancer's Elemental beside Guttersnipe's damage: none of these
// rows sees a token come into the game, so no prompt. Before #9874 they
// declared no filter and every token batch beside them asked.
func TestNewlyDeclaredGraveyardWatchersDoNotAskBesideATokenBatch(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Yuma, Proud Protector", "Legendary Creature — Elf Ranger", t132YumaOracle},
		{"Desecrated Tomb", "Enchantment", t132DesecratedTomb},
		{"Quintorius, Field Historian", "Legendary Creature — Elephant Spirit", t132QuintoriusOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
			oppLife := opp.Life
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("Young Pyromancer and Guttersnipe beside %s asked: %q", w.name, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
				t.Errorf("%d Elementals, want 1", n)
			}
			if opp.Life != oppLife-2 {
				t.Errorf("opponent's life %d → %d, want -2", oppLife, opp.Life)
			}
		})
	}
}

// A mill of a Desert beside the token can make Yuma's Plant Warrior,
// which goes on the stack between the batch's items: the prompt stays.
func TestYumaStillAsksBesideAMill(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: millOnNoncreature8156, Name: "Noncreature Mill Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou, "Noncreature Mill Probe — mill a card",
				effects.Do(effects.MillCards{N: 1})),
		},
	})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Desert", "Land — Desert")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Yuma, Proud Protector", "Legendary Creature — Elf Ranger", t132YumaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Noncreature Mill Probe", "Enchantment", millOnNoncreature8156, false)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a mill beside Young Pyromancer under Yuma did not ask")
	}
}
