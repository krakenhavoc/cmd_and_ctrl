package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	s82OldE006StrikeOracle = "7dba798b-170c-4176-8c35-fb01778e1ff5"
	s82OldE006RipOracle    = "f6ffb133-cecd-4dd1-848c-5956f5bef70d"
	s82OldE006ChargeOracle = "58d40557-159b-4633-bc7b-294299c0aef3"
	s82OldE006PanicOracle  = "ae863ce4-e490-436c-8d13-9c6a093a2790"
	s82OldE006ScornOracle  = "8584f219-8f9e-42b3-9b81-58dd117b5910"
)

func e006MustAttack(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := effectstest.FindBattlefieldCardByID(g, id)
	if c == nil {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return len(c.Effective().AttackRequirements) > 0
}

// Xenagos's Strike: 4 damage to each player.
func TestS82OldE006XenagossStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	effectstest.P1g2Cast(t, g, "Xenagos's Strike", "Sorcery", s82OldE006StrikeOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != before[p.ID]-4 {
			t.Errorf("%s has %d life, want %d", p.Name, p.Life, before[p.ID]-4)
		}
	}
}

// Rip to Pieces: at the beginning of combat each Reveler deals 1 to each player
// and each creature (two Revelers: 2 each).
func TestS82OldE006RipToPieces(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	r1 := effectstest.B12Creature(g, me.ID, "Reveler One", "Creature — Satyr Reveler", 1, 5)
	r2 := effectstest.B12Creature(g, opp.ID, "Reveler Two", "Creature — Satyr Reveler", 1, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.P1g2Cast(t, g, "Rip to Pieces", "Sorcery", s82OldE006RipOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, bear) {
		t.Fatal("the Bear died before combat")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != before[p.ID]-2 {
			t.Errorf("%s has %d life, want %d", p.Name, p.Life, before[p.ID]-2)
		}
	}
	if effects.OnBattlefield(g, bear) {
		t.Error("the Bear survived two Revelers' damage")
	}
	if !effects.OnBattlefield(g, r1) || !effects.OnBattlefield(g, r2) {
		t.Error("a 1/5 Reveler died to 2 damage")
	}
}

// Impulsive Charge: Revelers gain haste and must attack this combat; a Bear does not.
func TestS82OldE006ImpulsiveCharge(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Reveler One", "Creature — Satyr Reveler", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Reveler Two", "Creature — Satyr Reveler", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.P1g2Cast(t, g, "Impulsive Charge", "Sorcery", s82OldE006ChargeOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if e006MustAttack(t, g, mine) {
		t.Fatal("a Reveler must attack before combat begins")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.EffectiveAbilitiesContain(t, g, id, "haste") || !e006MustAttack(t, g, id) {
			t.Errorf("%s: haste=%v mustAttack=%v, want both", id, effectstest.EffectiveAbilitiesContain(t, g, id, "haste"), e006MustAttack(t, g, id))
		}
	}
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "haste") || e006MustAttack(t, g, bear) {
		t.Error("the Bear was affected")
	}
}

// Dance of Panic: only with five or more Revelers on the battlefield.
func TestS82OldE006DanceOfPanic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Dance of Panic", "Enchantment", s82OldE006PanicOracle, false)
	var revelers []uuid.UUID
	for i := 0; i < 4; i++ {
		owner := me.ID
		if i%2 == 1 {
			owner = opp.ID
		}
		revelers = append(revelers, effectstest.B12Creature(g, owner, "Reveler", "Creature — Satyr Reveler", 1, 1))
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range revelers {
		if effectstest.EffectiveAbilitiesContain(t, g, id, "haste") || e006MustAttack(t, g, id) {
			t.Fatal("four Revelers: haste or an attack requirement already applies")
		}
	}
	fifth := effectstest.B12Creature(g, opp.ID, "Reveler", "Creature — Satyr Reveler", 1, 1)
	for _, id := range append(revelers, fifth) {
		if !effectstest.EffectiveAbilitiesContain(t, g, id, "haste") || !e006MustAttack(t, g, id) {
			t.Errorf("five Revelers: %s lacks haste or the attack requirement", id)
		}
	}
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "haste") || e006MustAttack(t, g, bear) {
		t.Error("the Bear was affected")
	}
}

// Xenagos's Scorn: a permanent named Xenagos Ascended gains trample and must attack.
func TestS82OldE006XenagossScorn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	xenagos := effectstest.B12Creature(g, me.ID, "Xenagos Ascended", "Legendary Creature — God", 7, 7)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.P1g2Cast(t, g, "Xenagos's Scorn", "Sorcery", s82OldE006ScornOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.EffectiveAbilitiesContain(t, g, xenagos, "trample") || !e006MustAttack(t, g, xenagos) {
		t.Error("Xenagos Ascended lacks trample or the attack requirement")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "trample") || e006MustAttack(t, g, bear) {
		t.Error("the Bear was affected")
	}
}
