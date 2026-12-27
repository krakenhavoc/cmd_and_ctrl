package testsg

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsr "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/r"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hideaway_offer_9082_test.go — #9082, ADR 0091's 2026-12-27 amendment: a
// hidden spell is offered while the ability resolves, or not at all.

const (
	hidBolt         = "4457ed35-7c10-48c8-9776-456485fdf070"
	hidCounterspell = "cc187110-1148-4090-bbb8-e205694a39f5"
	hidBlaze        = "0596920f-9946-42f4-a03b-24aab67f9f1b"
)

// hidTable is a Windbrisk Heights that hid one card, its controller having
// attacked with three creatures this combat.
type hidTable struct {
	g       *game.Game
	me, opp *game.Player
	heights uuid.UUID
	card    uuid.UUID
}

func newHidTable(t *testing.T, hidden game.Card) hidTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	top := effectstest.StackTopLibrary(me, "A", "B", "C", "D")
	hidden.InstanceID, hidden.Owner, hidden.Controller = top[1], me.ID, me.ID
	for i := range me.Library.Cards {
		if me.Library.Cards[i].InstanceID == top[1] {
			me.Library.Cards[i] = hidden
		}
	}
	heights := game.NewCard("Windbrisk Heights", me.ID)
	heights.OracleID = "3589bcfc-42b0-414a-adce-bc690dc631c8"
	heights.TypeLine = "Land"
	effectstest.EnterWithHideaway(t, g, heights, top[1])
	var attackers []uuid.UUID
	for _, n := range []string{"A1", "A2", "A3"} {
		attackers = append(attackers, effectstest.PushVanillaCreature(g, me.ID, n, 1, 1))
	}
	effectstest.DeclareAttack(t, g, opp.ID, attackers...)
	return hidTable{g: g, me: me, opp: opp, heights: heights.InstanceID, card: top[1]}
}

func (h hidTable) activate(t *testing.T) {
	t.Helper()
	effectstest.UntapForTest(h.g, h.heights)
	effectstest.FloatForTest(h.g, h.me, "W")
	if err := h.g.ActivateCatalogAbility(h.me.ID, h.heights, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, h.g)
}

func (h hidTable) offer(t *testing.T) *game.PendingChoice {
	t.Helper()
	c := effectstest.HiddenCastOffer(h.g, h.card)
	if c == nil {
		t.Fatalf("the hidden card was not offered: %+v", h.g.PendingChoices)
	}
	if !h.g.ResolutionPaused() {
		t.Error("the offer is not inside the resolution")
	}
	if c.Chooser != h.me.ID || c.MayCastKeyword != game.MayCastKeywordFreeCast || c.Reason != "Windbrisk Heights" ||
		c.AcceptLabel != "Cast it free" || c.DeclineLabel != "Leave it hidden" {
		t.Errorf("offer = %+v", c)
	}
	return c
}

func (h hidTable) cast(c *game.PendingChoice, p game.CastSpellParams) error {
	p.FromZone = string(game.ZoneExile)
	return h.g.CastForResolutionChoice(h.me.ID, c.ID, h.card, p)
}

func (h hidTable) decline(t *testing.T, c *game.PendingChoice) {
	t.Helper()
	if err := h.g.ResolvePendingChoice(c.ID, h.me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
}

// stillHidden checks the card is exiled face down, linked, and has no
// permission or move left over it.
func (h hidTable) stillHidden(t *testing.T) {
	t.Helper()
	if h.g.ResolutionPaused() || len(h.g.PendingChoices) != 0 {
		t.Fatalf("a prompt is still open: %+v", h.g.PendingChoices)
	}
	hidden := effectstest.HiddenCardsIn(h.g)
	if len(hidden) != 1 || hidden[0].InstanceID != h.card || !hidden[0].FaceDown || hidden[0].HiddenBy.ID != h.heights {
		t.Fatalf("hidden cards = %+v, want the one card, face down and linked", hidden)
	}
	if len(h.me.CastPermissions) != 0 {
		t.Errorf("a permission lingers: %+v", h.me.CastPermissions)
	}
	if err := h.g.CastSpell(h.me.ID, h.card, game.CastSpellParams{FromZone: string(game.ZoneExile)}); err == nil {
		t.Error("the declined card could still be cast")
	}
	for _, m := range legal.EnumerateFor(h.g, h.me.ID) {
		if m.Source == h.card {
			t.Errorf("a move over the declined card: %q", m.Label)
		}
	}
}

// A sorcery is cast during combat, for nothing.
func TestAHiddenSorceryIsCastAsTheAbilityResolves(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Hidden Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"})
	h.activate(t)
	c := h.offer(t)
	if err := h.cast(c, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	spell, ok := effectstest.StackCardOf(h.g, h.card)
	if !ok || spell.FaceDown || h.g.ResolutionPaused() || len(h.me.CastPermissions) != 0 {
		t.Fatalf("on the stack %v (%+v), paused %v, permissions %+v", ok, spell, h.g.ResolutionPaused(), h.me.CastPermissions)
	}
	if s := h.g.Turn.Step; s == game.StepPrecombatMain || s == game.StepPostcombatMain {
		t.Errorf("setup: step %v, want combat, where a sorcery has no timing of its own", s)
	}
	effectstest.PassPriorityAroundTable(t, h.g)
	if !h.me.Graveyard.Contains(h.card) {
		t.Error("the free sorcery did not resolve")
	}
}

// Declining, then activating again, offers it again.
func TestADeclinedHiddenSpellIsOfferedAgainOnlyByALaterActivation(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Hidden Instant", TypeLine: "Instant", ManaCost: "{R}"})
	h.activate(t)
	h.decline(t, h.offer(t))
	h.stillHidden(t)
	effectstest.AdvanceTo(t, h.g, game.StepPostcombatMain)
	h.stillHidden(t)

	h.activate(t)
	if err := h.cast(h.offer(t), game.CastSpellParams{}); err != nil {
		t.Fatalf("cast at the second activation: %v", err)
	}
}

// Targets are chosen in the cast; one the engine refuses leaves the offer
// open, to try again or to decline.
func TestAHiddenSpellWithATargetIsRetriedOrDeclined(t *testing.T) {
	for _, retry := range []bool{true, false} {
		h := newHidTable(t, game.Card{Name: "Lightning Bolt", OracleID: hidBolt, TypeLine: "Instant", ManaCost: "{R}"})
		h.activate(t)
		c := h.offer(t)
		if err := h.cast(c, game.CastSpellParams{}); err == nil {
			t.Fatal("Lightning Bolt was cast with no target")
		}
		c = h.offer(t)
		if !retry {
			h.decline(t, c)
			h.stillHidden(t)
			continue
		}
		life := h.opp.Life
		if err := h.cast(c, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: h.opp.ID}}}); err != nil {
			t.Fatalf("cast at the opponent: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, h.g)
		if h.opp.Life != life-3 {
			t.Errorf("life %d, want %d", h.opp.Life, life-3)
		}
	}
}

// Nothing to counter: the only answer is to leave it hidden.
func TestAHiddenSpellThatCannotBeCastNowStaysHidden(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Counterspell", OracleID: hidCounterspell, TypeLine: "Instant", ManaCost: "{U}{U}"})
	h.activate(t)
	c := h.offer(t)
	moves := legal.EnumerateFor(h.g, h.me.ID)
	if len(moves) != 1 || moves[0].Kind != legal.KindChoice || !moves[0].AlwaysLegal {
		t.Fatalf("moves = %+v, want the decline alone", moves)
	}
	h.decline(t, c)
	h.stillHidden(t)
}

// X is 0 when the mana cost isn't paid (CR 107.3b).
func TestAHiddenSpellWithXIsCastForZero(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Blaze", OracleID: hidBlaze, TypeLine: "Sorcery", ManaCost: "{X}{R}"})
	h.activate(t)
	c := h.offer(t)
	at := []game.TargetRef{{Kind: game.TargetPlayer, ID: h.opp.ID}}
	if err := h.cast(c, game.CastSpellParams{XValue: 5, Targets: at}); err == nil {
		t.Fatal("X = 5 was accepted for a free cast")
	}
	life := h.opp.Life
	if err := h.cast(h.offer(t), game.CastSpellParams{Targets: at}); err != nil {
		t.Fatalf("cast for X = 0: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, h.g)
	if h.opp.Life != life {
		t.Errorf("life %d, want %d", h.opp.Life, life)
	}
}

func hidMDFC() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", game.LayoutModalDFC,
		game.Face{Name: "Hidden Restoration", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}{U}"},
		game.Face{Name: "Hidden Shore", TypeLine: "Land"})
}

func hidTown() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", "adventure",
		game.Face{Name: "Hidden Town", TypeLine: "Land — Town"},
		game.Face{Name: "Hidden Trip", TypeLine: "Sorcery — Adventure", ManaCost: "{4}{U}"})
}

// A card that is a spell on one face and a land on the other: the spell is
// offered, and if it isn't cast, the land.
func TestAHiddenCardThatIsASpellAndALandIsOfferedAsBoth(t *testing.T) {
	for _, tc := range []struct {
		name                string
		card                func() game.Card
		spellFace, landFace int
		landName            string
	}{
		{"modal double-faced card", hidMDFC, 0, 1, "Hidden Shore"},
		{"land with an Adventure", hidTown, 1, 0, "Hidden Town"},
	} {
		t.Run(tc.name+", cast", func(t *testing.T) {
			h := newHidTable(t, tc.card())
			h.g.WithWriteLock(func() { h.g.LandsPlayedThisTurn[h.me.ID] = 0 })
			h.activate(t)
			if err := h.cast(h.offer(t), game.CastSpellParams{Face: tc.spellFace}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			if spell, ok := effectstest.StackCardOf(h.g, h.card); !ok || spell.IsLand() || len(h.g.PendingChoices) != 0 {
				t.Fatalf("stack %v %+v, choices %+v", ok, spell, h.g.PendingChoices)
			}
		})
		for _, play := range []bool{true, false} {
			t.Run(tc.name+", not cast", func(t *testing.T) {
				h := newHidTable(t, tc.card())
				h.g.WithWriteLock(func() { h.g.LandsPlayedThisTurn[h.me.ID] = 0 })
				h.activate(t)
				h.decline(t, h.offer(t))
				c := effectstest.LatestChoiceOfKindFor(h.g, game.PendingChoiceMayCast, h.me.ID)
				if c == nil || c.Reason != "Windbrisk Heights — play "+tc.landName+"?" || !h.g.ResolutionPaused() {
					t.Fatalf("land offer = %+v", c)
				}
				g := effectstest.RestoreRoundTrip(t, h.g, true)
				if err := g.ResolveMayCast(c.ID, h.me.ID, play); err != nil {
					t.Fatalf("answer: %v", err)
				}
				land, ok := effectstest.CardOnBattlefield(g, h.card)
				if ok != play || (ok && (!land.IsLand() || land.ActiveFace != tc.landFace)) {
					t.Fatalf("on the battlefield %v: %+v", ok, land)
				}
				if !play {
					h.g, h.me, h.opp = g, g.Seats[0], g.Seats[1]
					h.stillHidden(t)
				}
			})
		}
		t.Run(tc.name+", no land drop", func(t *testing.T) {
			h := newHidTable(t, tc.card()) // the Heights was the turn's land
			h.activate(t)
			h.decline(t, h.offer(t))
			h.stillHidden(t)
		})
	}
}

func hidPathway() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", game.LayoutModalDFC,
		game.Face{Name: "Hidden Branch", TypeLine: "Land"},
		game.Face{Name: "Hidden Boulder", TypeLine: "Land"})
}

// A land on both faces is played as either (CR 712.12, #9151): the front is
// asked about, then the back, and declining both leaves it hidden.
func TestAHiddenLandWithTwoLandFacesIsPlayedAsEither(t *testing.T) {
	for _, tc := range []struct {
		name     string
		declines int
		face     int // -1: neither
	}{{"front", 0, 0}, {"back", 1, 1}, {"neither", 2, -1}} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHidTable(t, hidPathway())
			h.g.WithWriteLock(func() { h.g.LandsPlayedThisTurn[h.me.ID] = 0 })
			h.activate(t)
			g := h.g
			for i, want := range []struct{ land, decline string }{{"Hidden Branch", "Not this side"}, {"Hidden Boulder", "Leave it hidden"}} {
				c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMayCast, h.me.ID)
				if c == nil || c.Reason != "Windbrisk Heights — play "+want.land+"?" || c.DeclineLabel != want.decline || !g.ResolutionPaused() {
					t.Fatalf("offer %d = %+v", i, c)
				}
				g = effectstest.RestoreRoundTrip(t, g, true)
				play := i == tc.declines
				if err := g.ResolveMayCast(c.ID, h.me.ID, play); err != nil {
					t.Fatalf("answer %d: %v", i, err)
				}
				if play {
					break
				}
			}
			land, ok := effectstest.CardOnBattlefield(g, h.card)
			if ok != (tc.face >= 0) || (ok && land.ActiveFace != tc.face) {
				t.Fatalf("on the battlefield %v: %+v", ok, land)
			}
			if !ok {
				h.g, h.me, h.opp = g, g.Seats[0], g.Seats[1]
				h.stillHidden(t)
			}
		})
	}
}

// A game saved while the old rest-of-turn permission was open still uses
// it: the permission is the one GrantHiddenPlay wrote before #9082.
func TestASavedRestOfTurnHiddenPermissionStillCasts(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Hidden Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"})
	h.g.WithWriteLock(func() {
		h.g.GrantCastPermissionOverCardForEffect(h.card, game.CastPermission{
			Player: h.me.ID, Zone: game.ZoneExile, Cost: "{0}", Timing: game.TimingFlash,
			Source: h.heights, Label: "Windbrisk Heights — play the exiled card without paying its mana cost",
		})
	})
	g := effectstest.RestoreRoundTrip(t, h.g, true)
	effectstest.PassPriorityAroundTable(t, g) // it outlives a pass, as it did
	if err := g.CastSpell(h.me.ID, h.card, game.CastSpellParams{FromZone: string(game.ZoneExile), Strict: true}); err != nil {
		t.Fatalf("the saved permission no longer casts: %v", err)
	}
	if _, ok := effectstest.StackCardOf(g, h.card); !ok {
		t.Fatal("the card is not on the stack")
	}
}

// The ability resolving again while an old permission is open: declining the
// new offer leaves neither.
func TestDecliningTheOfferAlsoEndsASavedPermission(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Hidden Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"})
	h.g.WithWriteLock(func() {
		h.g.GrantCastPermissionOverCardForEffect(h.card, game.CastPermission{
			Player: h.me.ID, Zone: game.ZoneExile, Cost: "{0}", Timing: game.TimingFlash, Source: h.heights,
		})
	})
	h.activate(t)
	h.decline(t, h.offer(t))
	h.stillHidden(t)
}

// The open offer survives a restore, answered either way.
func TestAHiddenSpellOfferIsARestorePoint(t *testing.T) {
	for _, take := range []bool{true, false} {
		h := newHidTable(t, game.Card{Name: "Hidden Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"})
		h.activate(t)
		h.g = effectstest.RestoreRoundTrip(t, h.g, true)
		h.me, h.opp = h.g.Seats[0], h.g.Seats[1]
		c := h.offer(t)
		if !take {
			h.decline(t, c)
			h.stillHidden(t)
			continue
		}
		if err := h.cast(c, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast on the restored table: %v", err)
		}
	}
}

// An undo back to the open offer, from a cast and from a decline, asks
// again and can be answered the other way.
func TestAnUndoOverAHiddenSpellOfferAsksAgain(t *testing.T) {
	h := newHidTable(t, game.Card{Name: "Hidden Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"})
	h.activate(t)
	before := h.g.Clone()
	if err := h.cast(h.offer(t), game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	h.g.RestoreFrom(before)
	h.me = h.g.Seats[0]
	before = h.g.Clone()
	h.decline(t, h.offer(t))
	h.stillHidden(t)
	h.g.RestoreFrom(before)
	h.me = h.g.Seats[0]
	if err := h.cast(h.offer(t), game.CastSpellParams{}); err != nil {
		t.Fatalf("cast after two undos: %v", err)
	}
	if len(h.me.CastPermissions) != 0 || len(h.g.PendingChoices) != 0 {
		t.Errorf("left over: %+v %+v", h.me.CastPermissions, h.g.PendingChoices)
	}
}

// Nobody but the controller learns the card from the view (the log and the
// prompts included), while the offer is open or after a decline.
func TestAHiddenCardsOfferTellsNobodyElseWhatItIs(t *testing.T) {
	names := []string{"Hidden Restoration", "Hidden Shore", "{4}{U}{U}{U}", "Hidden Branch", "Hidden Boulder", "Secret Meadow"}
	for _, tc := range []struct {
		name string
		card game.Card
	}{
		{"spell and land", hidMDFC()},
		{"land on both sides", hidPathway()},
		{"land", game.Card{Name: "Secret Meadow", TypeLine: "Basic Land — Plains"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHidTable(t, tc.card)
			h.g.WithWriteLock(func() { h.g.LandsPlayedThisTurn[h.me.ID] = 0 })
			check := func(when string) {
				t.Helper()
				for _, viewer := range []string{h.opp.ID.String(), h.g.Seats[2].ID.String(), protocol.SpectatorViewerID} {
					raw, err := json.Marshal(protocol.ViewOfGameFor(h.g, viewer))
					if err != nil {
						t.Fatal(err)
					}
					for _, n := range names {
						if strings.Contains(string(raw), n) {
							t.Errorf("%s: %s reads %q", when, viewer, n)
						}
					}
				}
			}
			h.activate(t)
			if len(h.g.PendingChoices) != 1 {
				t.Fatalf("choices = %+v", h.g.PendingChoices)
			}
			mine, _ := json.Marshal(protocol.ViewOfGameFor(h.g, h.me.ID.String()))
			if !strings.Contains(string(mine), tc.card.Name) {
				t.Fatal("the controller can't read the offered card: the check below would prove nothing")
			}
			check("first offer")
			for len(h.g.PendingChoices) > 0 {
				effectstest.AnswerMayCastPrompt(t, h.g, h.me.ID, false)
				check("after a decline")
			}
			h.stillHidden(t)
		})
	}
}

// Rabble Rousing's trigger with another ability waiting under it: the free
// spell goes on top (CR 608.2g), then the waiting ability resolves.
func TestAHiddenSpellIsCastAboveTheAbilitiesStillWaiting(t *testing.T) {
	for _, take := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		top := effectstest.StackTopLibrary(me, "A", "B", "C", "D", "E")
		rabble := game.NewCard("Rabble Rousing", me.ID)
		rabble.OracleID = cardsr.RabbleRousingOracleID
		rabble.TypeLine = "Enchantment"
		rabble.ManaCost = "{4}{W}"
		effectstest.EnterWithHideaway(t, g, rabble, top[0])
		// A second one that hid nothing. The first is resolved first, so the
		// second's trigger waits under it.
		other := effectstest.PushCatalogPermanent(g, me.ID, "Rabble Rousing", "Enchantment", cardsr.RabbleRousingOracleID, false)
		attacker := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 1, 1)
		for i := 0; i < 9; i++ {
			effectstest.PushVanillaCreature(g, me.ID, "Bystander", 1, 1)
		}
		effectstest.DeclareAttack(t, g, opp.ID, attacker)
		for i := 0; i < 40 && effectstest.HiddenCastOffer(g, top[0]) == nil; i++ {
			effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass: %v", err)
			}
		}
		c := effectstest.HiddenCastOffer(g, top[0])
		if c == nil {
			t.Fatal("never offered")
		}
		if n := effectstest.TriggersOnStackFrom(g, other); n != 1 {
			t.Fatalf("setup: %d abilities wait under the offer, want 1", n)
		}
		effectstest.AnswerKeywordCast(t, g, c, take)
		if _, onStack := effectstest.StackCardOf(g, top[0]); onStack != take {
			t.Fatalf("on the stack = %v, want %v", onStack, take)
		}
		for i := 0; i < 40 && len(g.StackMeta) > 0; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass: %v", err)
			}
		}
		citizens := 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Citizen" {
				citizens++
			}
		}
		if citizens != 2 || len(g.StackMeta) != 0 {
			t.Errorf("take=%v: %d Citizens and %d on the stack, want one per trigger and none", take, citizens, len(g.StackMeta))
		}
	}
}

// Every card whose payoff is GrantHiddenPlay's offer now does what it
// prints (#9082).
func TestCardsThatOfferTheirHiddenCardAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		"2e420001-2b3d-4eb7-b01c-3a49d5e241c2": "Rabble Rousing",
		"7cb9e29f-835f-4155-a2a5-4b778866c773": "Mosswort Bridge",
		"3589bcfc-42b0-414a-adce-bc690dc631c8": "Windbrisk Heights",
		"690c7f8e-fea2-4920-afa7-02ff120701a1": "Spinerock Knoll",
		"463fc699-f4fc-4112-a6b3-6dcb642203e6": "Howltooth Hollow",
		"f748b2fb-6c2a-400a-8e96-fa4e4a1dfe80": "Shelldock Isle",
		"283f743f-6e79-49de-b7ed-08e6ffb64cc6": "Clive's Hideaway",
		"65c32889-3d70-449f-af76-05385c78c5a9": "Evercoat Ursine",
		"117d89b2-b4c0-4421-a631-37810c0e0969": "Fight Rigging",
		"8f5b71fd-469f-4370-a806-9bfefbae03a2": "Collector's Cage",
		"9babcd0a-531f-417d-905e-b916a87112bb": "Cemetery Tampering",
		"befc5986-f06c-40a4-98ee-ffcace4ceaa8": "Wiretapping",
		"2c2e4b19-ac88-426a-9f1b-ac305cd512e8": "Widespread Thieving",
		"e19e1e83-75e5-4cfa-8d50-8ed0b027a202": "Smuggler's Buggy",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %q", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}
