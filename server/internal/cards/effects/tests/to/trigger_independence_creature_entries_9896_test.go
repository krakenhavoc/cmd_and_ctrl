package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_creature_entries_9896_test.go — #9896 (trig189).
// Kinjalli's Sunwing's "creatures your opponents control enter tapped" and
// Curator Beastie's "colorless creatures you control enter with two
// additional +1/+1 counters" are replacements, and the trigger-order check
// read each as a reactor for every batch that moved a card ("Kinjalli's
// Sunwing watches cards changing zones", trig132's audit 13601 t10 beside
// Pitiless Plunderer's Treasure; "Curator Beastie watches cards changing
// zones", 13403 t7 beside two Treasures). Each applies only to a creature
// entering on one side of its controller (CR 614.1c), so each declares
// CreatureEntriesOnly, and a batch that puts no such creature onto the
// battlefield reads past it.

// A creature of mine dies beside my Pitiless Plunderer's Treasure and
// Zulaport Cutthroat's drain, with the named card under owner: the batch
// moves cards and makes a noncreature token, and nothing else.
func t189TreasureBatch(t *testing.T, name, typeLine string, mine bool) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g, me, opp := t162ChatterfangBatchWithout(t)
	owner := opp
	if mine {
		owner = me
	}
	effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, effectstest.OracleByName(name), false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	return g, me, opp
}

// t162ChatterfangBatchWithout is t162ChatterfangBatch's board without
// Chatterfang and without the dying Bear: Pitiless Plunderer and Zulaport
// Cutthroat under the first seat.
func t162ChatterfangBatchWithout(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	return g, me, opp
}

// Demonic Covenant's Demon, mill and self-sacrifice beside Athreos, with
// the named card under owner (tTrig156Covenant's batch): a 5/5 creature
// token enters under the active player.
func t189CovenantBatch(t *testing.T, name, typeLine string, mine bool) (why string, g *game.Game, me *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Demonic Covenant", "Kindred Enchantment — Demon", effectstest.OracleByName("Demonic Covenant"), false)
	a := athreos8617()
	effectstest.PushCatalogPermanent(g, me.ID, a[0], a[1], a[2], false)
	owner := opp
	if mine {
		owner = me
	}
	effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, effectstest.OracleByName(name), false)
	bear := effectstest.B12Creature(g, me.ID, "Coin Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 3; i++ {
		effectstest.B17GraveyardCard(me, "Dead Bear", "Creature — Bear", "{1}{G}")
	}
	effectstest.B02TopOfLibrary(me, "Stacked", "Land")
	effectstest.B02TopOfLibrary(me, "Stacked", "Land")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 16; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch.TriggerOrderWhy, g, me
		}
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if len(g.PendingTriggers) == 0 && len(g.StackMeta) > 0 {
			break
		}
		_ = g.PassPriority()
	}
	return "", g, me
}

const (
	t189Sunwing      = "Kinjalli's Sunwing"
	t189SunwingType  = "Creature — Dinosaur"
	t189Beastie      = "Curator Beastie"
	t189BeastieType  = "Creature — Beast"
	t189SunwingWhy   = "Kinjalli's Sunwing watches cards changing zones."
	t189BeastieWhy   = "Curator Beastie watches cards changing zones."
	t189TreasureName = "Treasure"
)

// An opponent's Sunwing beside my Treasure and drain: the Treasure isn't a
// creature, so the Sunwing taps nothing. On develop this asked.
func TestAnOpponentsSunwingBesideATreasureMakerDoesNotAsk9896(t *testing.T) {
	g, me, opp := t189TreasureBatch(t, t189Sunwing, t189SunwingType, false)
	life := opp.Life
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("an opponent's Kinjalli's Sunwing beside a Treasure and a drain asked: %q", ch.TriggerOrderWhy)
	}
	if n := t162Count(g, me, t189TreasureName); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == t189TreasureName && c.Tapped {
			t.Errorf("the Treasure entered tapped: the Sunwing applied to a noncreature")
		}
	}
	if opp.Life != life-1 {
		t.Errorf("opponent's life %d → %d, want -1", life, opp.Life)
	}
}

// My own Sunwing beside my Covenant's Demon: the Demon enters under the
// Sunwing's controller, which the Sunwing doesn't see.
func TestMySunwingBesideMyCreatureTokenDoesNotAsk9896(t *testing.T) {
	why, g, me := t189CovenantBatch(t, t189Sunwing, t189SunwingType, true)
	if why != "" {
		t.Fatalf("asked for an order: %q", why)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Demon" && c.Controller == me.ID && c.Tapped {
			t.Errorf("my Demon entered tapped under my own Sunwing")
		}
	}
	if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
		t.Errorf("%d Demons, want 1", got)
	}
}

// The control: an opponent's Sunwing beside my Covenant's Demon. The Demon
// is a creature entering under its opponent, so the Sunwing applies and the
// batch still asks.
func TestAnOpponentsSunwingBesideMyCreatureTokenStillAsks9896(t *testing.T) {
	why, _, _ := t189CovenantBatch(t, t189Sunwing, t189SunwingType, false)
	if why != t189SunwingWhy {
		t.Errorf("asked %q, want %q", why, t189SunwingWhy)
	}
}

// My Beastie beside my Treasure and drain: no creature enters.
func TestMyBeastieBesideATreasureMakerDoesNotAsk9896(t *testing.T) {
	g, me, _ := t189TreasureBatch(t, t189Beastie, t189BeastieType, true)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("my Curator Beastie beside a Treasure and a drain asked: %q", ch.TriggerOrderWhy)
	}
	if n := t162Count(g, me, t189TreasureName); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// An opponent's Beastie beside my Covenant's Demon: the Demon enters under
// someone else, which the Beastie doesn't see.
func TestAnOpponentsBeastieBesideMyCreatureTokenDoesNotAsk9896(t *testing.T) {
	why, g, me := t189CovenantBatch(t, t189Beastie, t189BeastieType, false)
	if why != "" {
		t.Fatalf("asked for an order: %q", why)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
		t.Errorf("%d Demons, want 1", got)
	}
}

// The control: my Beastie beside my Covenant's Demon. The Demon is a
// creature entering under the Beastie's controller (the check doesn't read
// its color), so the batch still asks.
func TestMyBeastieBesideMyCreatureTokenStillAsks9896(t *testing.T) {
	why, _, _ := t189CovenantBatch(t, t189Beastie, t189BeastieType, true)
	if why != t189BeastieWhy {
		t.Errorf("asked %q, want %q", why, t189BeastieWhy)
	}
}
