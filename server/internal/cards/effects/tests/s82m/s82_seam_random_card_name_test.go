package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_random_card_name_test.go — the S82 random-card-name seam (#5458;
// ADR 0099's 2026-11-30 amendment): Discord, Lord of Disharmony, played from
// its catalog entry through the engine.
//
//	"At the beginning of your end step, choose a random nonland Magic card
//	 name. Until your next end step, you may cast a copy of a spell with that
//	 name, and mana of any type can be spent to cast it. If you cast a spell
//	 this way, copy this ability if Discord is on the battlefield."

const seamDiscord = "b57d28e8-09dc-441e-837d-cffd81ad78c9"

func TestSeamDiscordIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(seamDiscord)
	if !ok || spec.Name != "Discord, Lord of Disharmony" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v %v", spec, ok)
	}
}

// discordTable is a catalog game whose card database knows one nonland card,
// Grizzly Bears, which is the whole random-name pool, with Discord on seat 0's
// battlefield.
func discordTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	bear := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, OracleID: "test-grizzly-bears"}
	prevCol, prevPool := game.OutsideCollection, game.CatalogNonlandCardNames
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{bear}}
	game.CatalogNonlandCardNames = func() []string { return []string{"Grizzly Bears"} }
	t.Cleanup(func() { game.OutsideCollection, game.CatalogNonlandCardNames = prevCol, prevPool })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	discord := effectstest.GaPut(g, me.ID, "Discord, Lord of Disharmony", "Legendary Creature — Chimera", seamDiscord)
	return g, me, discord
}

func discordCopies(me *game.Player) []game.Card {
	var out []game.Card
	for _, c := range me.SideboardCards() {
		if c.CardCopy && c.Name == "Grizzly Bears" {
			out = append(out, c)
		}
	}
	return out
}

// The end step trigger chooses the name and offers a copy; the copy is cast
// with mana of any type; casting it copies the ability while Discord is on
// the battlefield, and that copy offers another.
func TestSeamDiscordOffersACopyAndCopiesItsAbilityWhenCast(t *testing.T) {
	g, me, _ := discordTable(t)
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	copies := discordCopies(me)
	if len(copies) != 1 {
		t.Fatalf("%d copies offered, want 1", len(copies))
	}
	// On my next turn, two colourless mana pay its {1}{G}.
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	if len(discordCopies(me)) != 1 {
		t.Fatal("the copy was gone before the next end step")
	}
	effectstest.FillPoolColored(me, "C", 2)
	if err := g.CastSpell(me.ID, copies[0].InstanceID, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("cast the copy with colourless mana: %v", err)
	}
	// The copied ability resolves first (it is above the spell) and offers a
	// new copy.
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(discordCopies(me)); n != 1 {
		t.Errorf("%d copies after casting one, want the new one", n)
	}
	if effectstest.NamedOnBattlefield(g, "Grizzly Bears", me.ID) != 1 {
		t.Error("the cast copy did not resolve")
	}
}

// "copy this ability if Discord is on the battlefield": not once it has left.
func TestSeamDiscordDoesNotCopyItsAbilityOnceItHasLeft(t *testing.T) {
	g, me, discord := discordTable(t)
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	copies := discordCopies(me)
	if len(copies) != 1 {
		t.Fatalf("%d copies offered, want 1", len(copies))
	}
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, discord); err != nil {
		t.Fatalf("move Discord: %v", err)
	}
	effectstest.FillPoolColored(me, "C", 2)
	if err := g.CastSpell(me.ID, copies[0].InstanceID, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(discordCopies(me)); n != 0 {
		t.Errorf("%d new copies with Discord gone, want 0", n)
	}
}

// Without the cost: the copy is a spell cast for its own costs, so an empty
// pool cannot cast it.
func TestSeamDiscordCopyStillCostsItsManaCost(t *testing.T) {
	g, me, _ := discordTable(t)
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	copies := discordCopies(me)
	if len(copies) != 1 {
		t.Fatalf("%d copies offered, want 1", len(copies))
	}
	effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := g.CastSpell(me.ID, copies[0].InstanceID, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("the copy was cast with no mana")
	}
}
