package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	backdraftOracle      = "80734bb0-5032-4355-9304-49f4a4557aba"
	backdraftChainOracle = "8785f42f-87b9-4a0a-89ce-ea423649ba9c"
)

func TestBackdraftIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(backdraftOracle)
	if !ok || spec.Name != "Backdraft" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// backdraftCastChain casts a real Chain Lightning at `target` (3 damage), then
// settles it, declining the copy offer.
func backdraftCastChain(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Chain Lightning", TypeLine: "Sorcery", OracleID: backdraftChainOracle,
		Colors: []string{"R"}, ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "R")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: target}}}); err != nil {
		t.Fatalf("cast Chain Lightning: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, target) {
		effectstest.AnswerPayUnless(t, g, target, false)
		effectstest.PassPriorityAroundTable(t, g)
	}
	return id
}

func backdraftCast(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Backdraft", TypeLine: "Instant", OracleID: backdraftOracle,
		Colors: []string{"R"}, ManaCost: "{1}{R}", Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "R", "R")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Backdraft: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// CR 608.2h: the damage record's source is the cast spell's own ID, which is
// what ties "damage dealt by one of those sorcery spells" to a cast.
func TestBackdraftDamageRecordSourceIsTheCastSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	spell := backdraftCastChain(t, g, me, opp.ID)
	var sorceries []uuid.UUID
	var dealt int
	g.WithWriteLock(func() {
		sorceries = g.SorceriesCastThisTurnForEffect(me.ID)
		dealt = g.NoncombatDamageDealtBySourceThisTurnForEffect(spell)
	})
	if len(sorceries) != 1 || sorceries[0] != spell || dealt != 3 {
		t.Fatalf("sorceries %v (want [%v]), damage %d (want 3)", sorceries, spell, dealt)
	}
}

// The chosen player takes half of that sorcery's damage, rounded down:
// 3 damage is 1.
func TestBackdraftDealsHalfTheSpellsDamageRoundedDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	backdraftCastChain(t, g, me, opp.ID)
	life := me.Life
	backdraftCast(t, g, me)
	effectstest.AnswerChoosePlayer(t, g, me.ID, me)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Fatalf("life %d, want %d", me.Life, life-1)
	}
}

// Only a player who cast a sorcery may be chosen: the opponent who was hit
// but cast nothing is not offered.
func TestBackdraftOffersOnlyPlayersWhoCastASorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	backdraftCastChain(t, g, me, opp.ID)
	backdraftCast(t, g, me)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil || len(c.PickOptions) != 1 || c.PickOptions[0].Label != me.Name {
		t.Fatalf("options = %+v, want only the caster", c)
	}
}

// With no sorcery cast this turn nobody can be chosen and nothing happens.
func TestBackdraftWithNoSorceryDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	backdraftCast(t, g, me)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil || me.Life != life {
		t.Fatalf("a prompt was queued or life changed (%d, want %d)", me.Life, life)
	}
}
