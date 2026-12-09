package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const commandTheChaffOracle = "c1b8145a-7c54-49fb-b1be-9c745a581e56"

func TestCommandTheChaffIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(commandTheChaffOracle)
	if !ok {
		t.Fatal("Command the Chaff is not registered")
	}
	if spec.Name != "Command the Chaff" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// castCommandTheChaff has `caster` cast Command the Chaff at `target` and
// resolves it up to its offer. Answers the spell's card ID.
func castCommandTheChaff(t *testing.T, g *game.Game, caster *game.Player, target uuid.UUID) uuid.UUID {
	t.Helper()
	effectstest.FloatForTest(g, caster, "CCCCUU")
	id := uuid.New()
	g.WithWriteLock(func() {
		caster.Hand.PushTop(game.Card{InstanceID: id, Name: "Command the Chaff", TypeLine: "Instant", ManaCost: "{4}{U}{U}",
			OracleID: commandTheChaffOracle, Owner: caster.ID, Controller: caster.ID})
	})
	if err := g.CastSpell(caster.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(target)}); err != nil {
		t.Fatalf("cast Command the Chaff: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func chaffBears() game.Card {
	bears := effectstest.OutsideCard("Grizzly Bears", "Creature — Bear")
	bears.ManaCost, bears.Power, bears.Toughness = "{1}{G}", 2, 2
	return bears
}

// The caster looks at the opponent's sideboard, alone, and casts a card
// from it free: they control the spell, its owner keeps the card, and
// Command the Chaff is exiled.
func TestCommandTheChaffCastsACardFromTheOpponentsSideboard(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 3, effectstest.OutsideCard("Island", "Basic Land — Island"), chaffBears())
	opp, me, other := g.Seats[0], g.Seats[1], g.Seats[2]
	spell := castCommandTheChaff(t, g, me, opp.ID)
	c := effectstest.ResolutionCastOfferFor(g, me.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("want one offer (the land is not cast), got %+v", c)
	}
	card, zone, ok := g.ResolutionCastCandidateLocked(me.ID, c.DiscardOptions[0])
	if !ok || zone != game.ZoneOutside || card.Name != "Grizzly Bears" {
		t.Fatalf("offered %q in %q, want Grizzly Bears outside the game", card.Name, zone)
	}
	for _, sc := range opp.SideboardCards() {
		if !sc.KnownBy[me.ID] {
			t.Errorf("%s: the caster did not look at it", sc.Name)
		}
		if sc.KnownBy[other.ID] {
			t.Errorf("%s: a third player learned it", sc.Name)
		}
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, c.DiscardOptions[0], game.CastSpellParams{
		Strict: true, FromZone: string(game.ZoneOutside),
	}); err != nil {
		t.Fatalf("cast it free: %v", err)
	}
	if !effectstest.InExile(g, spell) {
		t.Error("Command the Chaff was not exiled")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.NamedOnBattlefield(g, "Grizzly Bears", me.ID) != 1 {
		t.Fatal("the free Grizzly Bears did not resolve under the caster")
	}
	for _, perm := range g.Battlefield.Cards {
		if perm.Name == "Grizzly Bears" && perm.Owner != opp.ID {
			t.Errorf("owner %v, want the sideboard's owner", perm.Owner)
		}
	}
	if names := effectstest.SideNamed(opp); !slices.Equal(names, []string{"Island"}) {
		t.Errorf("sideboard %v, want the Island left outside", names)
	}
}

// Declining leaves the card in the sideboard, and the spell still exiles
// itself; the permission is gone with the prompt.
func TestCommandTheChaffDeclinedCardStaysInTheSideboard(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, chaffBears())
	opp, me := g.Seats[0], g.Seats[1]
	spell := castCommandTheChaff(t, g, me, opp.ID)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, spell) {
		t.Error("Command the Chaff was not exiled")
	}
	if names := effectstest.SideNamed(opp); !slices.Equal(names, []string{"Grizzly Bears"}) {
		t.Errorf("sideboard %v, want the declined card still outside", names)
	}
	bears := opp.SideboardCards()[0]
	if err := g.CastSpell(me.ID, bears.InstanceID, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneOutside)}); err == nil {
		t.Error("a declined card could still be cast from the opponent's sideboard")
	}
}

// Without the spell, nothing reaches another player's sideboard: the cast
// is refused.
func TestNoPermissionNoCastFromAnOpponentsSideboard(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, chaffBears())
	opp, me := g.Seats[0], g.Seats[1]
	effectstest.FloatForTest(g, me, "CG")
	bears := opp.SideboardCards()[0]
	if err := g.CastSpell(me.ID, bears.InstanceID, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneOutside)}); err == nil {
		t.Error("a card in another player's sideboard was cast with no permission")
	}
}

// A deck that seated no sideboard has none to look at (CR 903.5e): nothing
// is offered and the spell exiles itself.
func TestCommandTheChaffWithoutASideboardOffersNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	spell := castCommandTheChaff(t, g, me, opp.ID)
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Error("an offer with no sideboard")
	}
	if !effectstest.InExile(g, spell) {
		t.Error("Command the Chaff was not exiled")
	}
}

// The enumerator offers the cast out of the opponent's sideboard under the
// prompt, and the view shows the offered card to the caster alone: the
// third player and the owner's opponents see no option they did not look at.
func TestCommandTheChaffOfferReachesTheEnumeratorAndOnlyTheCastersView(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 3, chaffBears())
	opp, me, other := g.Seats[0], g.Seats[1], g.Seats[2]
	castCommandTheChaff(t, g, me, opp.ID)
	c := effectstest.ResolutionCastOfferFor(g, me.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no offer: %+v", c)
	}
	bears := c.DiscardOptions[0]
	var move *legal.Move
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeCastSpell && m.Source == bears && m.ResolutionCast == c.ID.String() {
			move = &m
			break
		}
	}
	if move == nil {
		t.Fatal("the enumerator offers no cast of the sideboard card under the prompt")
	}
	for _, m := range legal.EnumerateFor(g, other.ID) {
		if m.Source == bears {
			t.Errorf("a third player is offered %q", m.Label)
		}
	}
	optionNamed := func(viewer uuid.UUID) string {
		v := protocol.ViewOfGameFor(g, viewer.String())
		for _, pc := range v.PendingChoices {
			if pc.ID != c.ID.String() {
				continue
			}
			for _, o := range pc.Options {
				if o.InstanceID == bears.String() {
					return o.Name
				}
			}
		}
		return ""
	}
	if got := optionNamed(me.ID); got != "Grizzly Bears" {
		t.Errorf("the caster's frame shows %q, want Grizzly Bears", got)
	}
	if got := optionNamed(other.ID); got != "" {
		t.Errorf("a third player's frame shows %q", got)
	}
}
