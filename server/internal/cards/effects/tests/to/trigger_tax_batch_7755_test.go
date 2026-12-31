package teststo

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_tax_batch_7755_test.go — ADR 0018's amendment of 2026-12-24 for
// #7755: a batch made only of fixed mana taxes charged to one player goes
// on with no order prompt.

const (
	taxEsperSentinel    = "5def9f38-0a0b-4e8d-9f9d-29dcb46520b4"
	taxPatchwork        = "0ba86a50-13df-4b26-8b3a-9e3917ff850f"
	taxGrovestrider     = "0ebec97e-3cb1-41e2-a693-0febb5623016"
	taxCryptOfAgadeem   = "4fe8af73-c84a-44bd-9739-ee5c8b027874"
	taxManaConfluence   = "d0ee5bdc-2b69-4b73-9a20-ffcc18783b29"
	taxMayhemDevil      = "4709f11c-aef8-45ac-b2bf-e640c568dfac"
	taxGloriousAnthem   = "e3886fe8-9b76-4613-8891-4ec74657c087"
	taxPsychosisCrawler = "2876e74f-a242-4995-9702-0b737a1ab67a"
	taxSedgemoorWitch   = "25dce517-ac0a-4577-89ed-04296c7c4069"
	taxRestInPeace      = "087f9ad7-e74f-40e2-8102-1ed2925d0418"
)

// taxPermanent is a tax source to seat.
type taxPermanent struct {
	name, typeLine, oracle string
	power                  int
}

var (
	taxStudy    = taxPermanent{"Rhystic Study", "Enchantment", effectstest.RhysticStudyOracle, 0}
	taxRemora   = taxPermanent{"Mystic Remora", "Enchantment", effectstest.OracleMysticRemora, 0}
	taxSentinel = taxPermanent{"Esper Sentinel", "Artifact Creature — Human Soldier", taxEsperSentinel, 1}
	taxWardA    = taxPermanent{"Patchwork Automaton", "Artifact Creature — Construct", taxPatchwork, 1}
	taxWardB    = taxPermanent{"Harmonious Grovestrider", "Creature — Beast", taxGrovestrider, 1}
)

func pushTax(g *game.Game, owner uuid.UUID, p taxPermanent) uuid.UUID {
	return effectstest.B21Push(g, owner, p.name, p.typeLine, p.oracle, p.power, p.power)
}

// taxTable is a table whose active seat is the caster and whose next seat
// controls the taxes.
func taxTable(t *testing.T, taxes ...taxPermanent) (g *game.Game, caster, taxer *game.Player, ids []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	caster, taxer = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	// Harmonious Grovestrider is as big as its controller's land count.
	effectstest.PushLands(g, taxer.ID, 2)
	for _, p := range taxes {
		ids = append(ids, pushTax(g, taxer.ID, p))
	}
	effectstest.ToMain(t, g)
	return g, caster, taxer, ids
}

func castUndoAt(t *testing.T, g *game.Game, ids []uuid.UUID) uuid.UUID {
	t.Helper()
	var targets []game.TargetRef
	for _, id := range ids {
		targets = append(targets, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	return effectstest.CastCatalogSpell(t, g, "Undo", "Sorcery", effectstest.VisUndoOracle, targets)
}

// settleTaxes runs the stack out, answering each tax with pay (asked in
// order) and each "draw a card?" with yes. It returns the costs asked, in
// order, and the ones that were paid.
func settleTaxes(t *testing.T, g *game.Game, payer uuid.UUID, pay func(i int) bool) (asked, paid []string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			t.Fatalf("an order prompt opened while the taxes resolved: %q", ch.TriggerOrderWhy)
		}
		var ch *game.PendingChoice
		if len(g.PendingChoices) > 0 {
			ch = g.PendingChoices[0]
		}
		switch {
		case ch == nil && effectstest.StackFullyEmpty(g):
			return asked, paid
		case ch == nil:
			if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
				t.Fatalf("PassPriority: %v", err)
			}
		case ch.Kind == game.PendingChoicePayUnless:
			if ch.Chooser != payer {
				t.Fatalf("the tax asks %s, want the caster", ch.Chooser)
			}
			asked = append(asked, ch.PayCost)
			before := manaSpentCount(g)
			if err := g.ResolvePayUnless(ch.ID, payer, pay(len(asked)-1)); err != nil {
				t.Fatalf("ResolvePayUnless: %v", err)
			}
			if manaSpentCount(g) > before {
				paid = append(paid, ch.PayCost)
			}
		case ch.Kind == game.PendingChoiceConfirm:
			if err := g.ResolveConfirm(ch.ID, ch.Chooser, true); err != nil {
				t.Fatalf("ResolveConfirm: %v", err)
			}
		default:
			t.Fatalf("unexpected prompt: %+v", ch)
		}
	}
	t.Fatal("the stack never settled")
	return nil, nil
}

func manaSpentCount(g *game.Game) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventManaSpent {
			n++
		}
	}
	return n
}

// Each row of the issue's table: no prompt, and declining every tax does
// everything each one prints.
func TestManaTaxesOfOnePlayerDoNotAskForAnOrder(t *testing.T) {
	for _, c := range []struct {
		name  string
		taxes []taxPermanent
		draws int
		asked int
	}{
		{"Study and Remora", []taxPermanent{taxStudy, taxRemora}, 2, 2},
		{"Study and Sentinel", []taxPermanent{taxStudy, taxSentinel}, 2, 2},
		{"Study, Remora and Sentinel", []taxPermanent{taxStudy, taxRemora, taxSentinel}, 3, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, caster, taxer, _ := taxTable(t, c.taxes...)
			hand := taxer.Hand.Size()
			effectstest.CastNoncreature(t, g)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			asked, _ := settleTaxes(t, g, caster.ID, func(int) bool { return false })
			if len(asked) != c.asked {
				t.Errorf("taxes asked: %v, want %d", asked, c.asked)
			}
			if got := taxer.Hand.Size() - hand; got != c.draws {
				t.Errorf("%d cards drawn, want %d", got, c.draws)
			}
		})
	}
	t.Run("two wards of {2}", func(t *testing.T) {
		for _, pays := range []bool{false, true} {
			g, caster, taxer, ids := taxTable(t, taxWardA, taxWardB)
			effectstest.PushLands(g, caster.ID, 4)
			undo := castUndoAt(t, g, ids)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			asked, paid := settleTaxes(t, g, caster.ID, func(int) bool { return pays })
			left := effectstest.CountOnBattlefield(g, taxWardA.name, taxer.ID) + effectstest.CountOnBattlefield(g, taxWardB.name, taxer.ID)
			if pays && (len(paid) != 2 || left != 0) {
				t.Errorf("both wards paid: asked %v, paid %v, %d creatures left", asked, paid, left)
			}
			if !pays && (len(asked) != 1 || left != 2) {
				t.Errorf("declined: asked %v, %d creatures left; the second ward has no spell to charge for", asked, left)
			}
			if !caster.Graveyard.Contains(undo) {
				t.Error("Undo is not in its owner's graveyard")
			}
		}
	})
	t.Run("a ward beside a Study", func(t *testing.T) {
		g, caster, taxer, ids := taxTable(t, taxWardA, taxWardB, taxStudy)
		hand := taxer.Hand.Size()
		castUndoAt(t, g, ids[:2])
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
		}
		settleTaxes(t, g, caster.ID, func(int) bool { return false })
		if got := taxer.Hand.Size() - hand; got != 1 {
			t.Errorf("%d cards drawn, want 1", got)
		}
	})
}

// The argument the skip rests on, tried rather than assumed: with 0 to 6
// lands, the caster can pay exactly the same sets of taxes whichever one
// resolves first. "Always ask" puts the taxes in each order by hand.
func TestThePayerCanPayTheSameTaxesInEitherOrder(t *testing.T) {
	parallelUnlessRace(t)
	taxes := []taxPermanent{taxStudy, taxRemora, taxSentinel}
	orders := [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	sentinel := taxes[2]
	sentinel.power = 2 // {1}, {4} and {2} tell the three taxes apart
	taxes[2] = sentinel
	outcomes := func(t *testing.T, lands int, order []int) []string {
		set := map[string]bool{}
		for answers := 0; answers < 1<<len(taxes); answers++ {
			g, caster, taxer, ids := taxTable(t, taxes...)
			if err := g.SetTriggerOrderPreference(taxer.ID, game.TriggerOrderAlways); err != nil {
				t.Fatal(err)
			}
			effectstest.PushLands(g, caster.ID, lands)
			hand := taxer.Hand.Size()
			effectstest.CastNoncreature(t, g)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatal("\"always ask\" must ask")
			}
			bySource := map[uuid.UUID]uuid.UUID{}
			for _, it := range g.PendingTriggers {
				bySource[it.SourceCardID] = it.ID
			}
			var want []uuid.UUID
			for _, i := range order {
				want = append(want, bySource[ids[i]])
			}
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, want); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			_, paid := settleTaxes(t, g, caster.ID, func(i int) bool { return answers&(1<<i) != 0 })
			sort.Strings(paid)
			set[fmt.Sprintf("paid %s, drew %d", strings.Join(paid, " "), taxer.Hand.Size()-hand)] = true
		}
		var out []string
		for o := range set {
			out = append(out, o)
		}
		sort.Strings(out)
		return out
	}
	for _, lands := range []int{0, 1, 3, 4, 6, 7} {
		first := outcomes(t, lands, orders[0])
		for _, o := range orders[1:] {
			if got := outcomes(t, lands, o); !slices.Equal(got, first) {
				t.Errorf("%d lands: order %v allows %v, order %v allows %v", lands, orders[0], first, o, got)
			}
		}
	}
}

// Each of these could show the order, or is not a fixed mana tax, so the
// prompt stays, counted under the reason that kept it.
func TestATaxBatchStillAsksWhenTheOrderCanShow(t *testing.T) {
	noncreature := func(t *testing.T, g *game.Game, _ []uuid.UUID) { effectstest.CastNoncreature(t, g) }
	undoFirstTwo := func(t *testing.T, g *game.Game, ids []uuid.UUID) { castUndoAt(t, g, ids[:2]) }
	push := func(name, typeLine, oracle string, payers bool) func(*testing.T, *game.Game, *game.Player, *game.Player) {
		return func(_ *testing.T, g *game.Game, payer, taxer *game.Player) {
			owner := taxer.ID
			if payers {
				owner = payer.ID
			}
			effectstest.B21Push(g, owner, name, typeLine, oracle, 2, 2)
		}
	}
	librarySize := func(n int) func(*testing.T, *game.Game, *game.Player, *game.Player) {
		return func(_ *testing.T, _ *game.Game, _, taxer *game.Player) {
			for taxer.Library.Size() > n {
				_, _ = taxer.Library.PopTop()
			}
		}
	}
	treasure := func(_ *testing.T, g *game.Game, payer, taxer *game.Player) {
		g.WithWriteLock(func() { _ = g.CreateTokenForEffect(payer.ID, effects.TreasureToken(), 1) })
		effectstest.B21Push(g, taxer.ID, "Mayhem Devil", "Creature — Devil", taxMayhemDevil, 3, 3)
	}
	for _, c := range []struct {
		name   string
		taxes  []taxPermanent
		setup  func(t *testing.T, g *game.Game, payer, taxer *game.Player)
		cast   func(t *testing.T, g *game.Game, ids []uuid.UUID)
		reason game.TriggerOrderReason // "" is no prompt
	}{
		{"the payer's Smothering Tithe makes mana between the taxes", []taxPermanent{taxStudy, taxRemora},
			push("Smothering Tithe", "Enchantment", effectstest.SmotheringTitheOracle, true), noncreature, game.TriggerOrderReasonReactor},
		{"another player's draw payoff", []taxPermanent{taxStudy, taxSentinel},
			push("Chasm Skulker", "Creature — Squid Horror", effectstest.S293ChasmSkulkerOracle, false), noncreature, game.TriggerOrderReasonReactor},
		{"the payer's City of Brass", []taxPermanent{taxStudy, taxRemora},
			push("City of Brass", "Land", effectstest.CityOfBrassOracle, true), noncreature, game.TriggerOrderReasonReactor},
		{"a Treasure to pay with beside Mayhem Devil", []taxPermanent{taxStudy, taxRemora}, treasure, noncreature, game.TriggerOrderReasonReactor},
		{"Mayhem Devil and nothing to sacrifice for mana", []taxPermanent{taxStudy, taxRemora},
			push("Mayhem Devil", "Creature — Devil", taxMayhemDevil, false), noncreature, ""},
		// #8617: Athreos' row sees only creatures leave, and a payment can
		// sacrifice one.
		{"a creature to sacrifice for mana beside Athreos", []taxPermanent{taxStudy, taxRemora},
			func(t *testing.T, g *game.Game, payer, taxer *game.Player) {
				push("Ashnod's Altar", "Artifact", effectstest.OracleByName("Ashnod's Altar"), true)(t, g, payer, taxer)
				a := athreos8617()
				push(a[0], a[1], a[2], false)(t, g, payer, taxer)
			}, noncreature, game.TriggerOrderReasonReactor},
		{"Mana Confluence beside a watcher of life lost", []taxPermanent{taxStudy, taxRemora},
			func(t *testing.T, g *game.Game, payer, taxer *game.Player) {
				push("Mana Confluence", "Land", taxManaConfluence, true)(t, g, payer, taxer)
				push("Exquisite Blood", "Enchantment", effectstest.B04ExquisiteBloodOracle, false)(t, g, payer, taxer)
			}, noncreature, game.TriggerOrderReasonReactor},
		{"Rest in Peace moves the countered spell elsewhere", []taxPermanent{taxWardA, taxWardB},
			push("Rest in Peace", "Enchantment", taxRestInPeace, false), undoFirstTwo, game.TriggerOrderReasonReactor},
		{"Sentinel's draw is one too many", []taxPermanent{taxStudy, taxSentinel}, librarySize(1), noncreature, game.TriggerOrderReasonElimination},
		{"the library holds every draw", []taxPermanent{taxStudy, taxSentinel}, librarySize(2), noncreature, ""},
		{"no draw is forced", []taxPermanent{taxStudy, taxRemora}, librarySize(1), noncreature, ""},
		{"an anthem on Sentinel's power", []taxPermanent{taxStudy, taxSentinel},
			push("Glorious Anthem", "Enchantment", taxGloriousAnthem, false), noncreature, game.TriggerOrderReasonCharacteristic},
		{"the same anthem and no Sentinel", []taxPermanent{taxStudy, taxRemora},
			push("Glorious Anthem", "Enchantment", taxGloriousAnthem, false), noncreature, ""},
		{"a ward that costs life", []taxPermanent{taxWardA, {"Sedgemoor Witch", "Creature — Human Warlock", taxSedgemoorWitch, 3}},
			nil, undoFirstTwo, game.TriggerOrderReasonUndescribed},
		{"mana that counts a graveyard, a ward and a Study", []taxPermanent{taxWardA, taxWardB, taxStudy},
			push("Crypt of Agadeem", "Land", taxCryptOfAgadeem, true), undoFirstTwo, game.TriggerOrderReasonUndescribed},
		{"mana that counts a graveyard and one spell's wards", []taxPermanent{taxWardA, taxWardB},
			push("Crypt of Agadeem", "Land", taxCryptOfAgadeem, true), undoFirstTwo, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, caster, taxer, ids := taxTable(t, c.taxes...)
			if c.setup != nil {
				c.setup(t, g, caster, taxer)
			}
			before := promptsByReason(t, c.reason)
			c.cast(t, g, ids)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if c.reason == "" {
				if ch != nil {
					t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
				}
				return
			}
			if ch == nil {
				t.Fatal("must keep the prompt")
			}
			if got := promptsByReason(t, c.reason) - before; got != 1 {
				t.Errorf("counted %v under %s, want 1; the prompt says %q", got, c.reason, ch.TriggerOrderWhy)
			}
			if ch.TriggerOrderWhy == "" || strings.Contains(ch.TriggerOrderWhy, "handled by the players") {
				t.Errorf("the prompt says %q; these cards are automated", ch.TriggerOrderWhy)
			}
		})
	}
}

// Every catalog row that declares a ManaTax is resolved, paid and
// declined, against a spell on the stack: it asks the player its event
// names, for exactly the declared generic mana, and does nothing beyond
// the draw or the counter it declares.
func TestDeclaredManaTaxesDoOnlyWhatTheyDeclare(t *testing.T) {
	parallelUnlessRace(t)
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	paidKinds := []game.EventKind{game.EventTapCard, game.EventManaAbilityActivated, game.EventManaAbilityResolved, game.EventManaAdded, game.EventManaSpent}
	seen, wards, drawers, treasurers := 0, 0, 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			tax := r.ManaTax
			if tax == (game.ManaTax{}) {
				continue
			}
			seen++
			if tax.Counters {
				wards++
			}
			if tax.Draws > 0 {
				drawers++
			}
			if tax.Treasures > 0 {
				treasurers++
			}
			if r.Effect == nil || r.OptionalPrompt != nil || r.Targets != nil || r.Modes != nil || (tax.Mana == "") != tax.SourcePower {
				t.Errorf("%s row %d (%s): the declaration %+v doesn't fit the row", key, i, r.Key, tax)
				continue
			}
			for _, pays := range []bool{true, false} {
				where := fmt.Sprintf("%s row %d (%s) paid=%v", key, i, r.Key, pays)
				g := effectstest.NewCatalogGame(t)
				payer, owner := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
				src := effectstest.B21Push(g, owner.ID, "Tax Source", "Creature — Probe", key, 2, 2)
				effectstest.PushLands(g, payer.ID, 12)
				spell := effectstest.CastNoncreature(t, g)
				cost := tax.Mana
				if tax.SourcePower {
					cost = "{2}"
				}
				g.PendingTriggers, g.PendingChoices = nil, nil // the cast's own triggers are not the probe
				for id, it := range g.StackMeta {
					if it != nil && it.Kind == game.StackItemTriggered {
						delete(g.StackMeta, id)
					}
				}
				hand, start := owner.Hand.Size(), len(g.Events)
				item := &game.StackItem{
					ID: uuid.New(), Kind: game.StackItemTriggered, Controller: owner.ID, Owner: owner.ID, SourceCardID: src, Label: r.Key,
					Trigger: &game.TriggerContext{Event: game.Event{Kind: r.Watches[0], Actor: payer.ID, CardID: spell, StackItemID: spell}},
				}
				var err error
				g.WithWriteLock(func() { err = r.Effect(g, item) })
				if err != nil || len(g.PendingChoices) != 1 {
					t.Errorf("%s: %d prompts, err %v", where, len(g.PendingChoices), err)
					continue
				}
				ch := g.PendingChoices[0]
				if ch.Kind != game.PendingChoicePayUnless || ch.Chooser != payer.ID || ch.PayCost != cost ||
					ch.LifeCost != 0 || ch.PayActionClause != nil || ch.PayTap != nil {
					t.Errorf("%s: asks %+v, want the caster to pay %s", where, ch, cost)
					continue
				}
				if err := g.ResolvePayUnless(ch.ID, payer.ID, pays); err != nil {
					t.Errorf("%s: %v", where, err)
					continue
				}
				allowed, draws := paidKinds, 0
				if !pays {
					allowed, draws = nil, tax.Draws
					if tax.Counters {
						allowed = append(allowed, game.EventCounterSpell, game.EventZoneMove)
					}
					if tax.Draws > 0 {
						allowed = append(allowed, game.EventDrawCard)
					}
					if tax.Treasures > 0 {
						// The Treasure a declined Smothering Tithe makes (#8736).
						allowed = append(allowed, game.EventTokenCreated, game.EventETB, game.EventZoneMove)
					}
					if tax.MayDraw {
						if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoiceConfirm || g.PendingChoices[0].Chooser != owner.ID {
							t.Errorf("%s: no \"draw a card?\" for the tax's controller", where)
							continue
						}
						if err := g.ResolveConfirm(g.PendingChoices[0].ID, owner.ID, true); err != nil {
							t.Errorf("%s: %v", where, err)
							continue
						}
					}
				}
				if len(g.PendingChoices) != 0 {
					t.Errorf("%s: a prompt is still open: %+v", where, g.PendingChoices[0])
				}
				treasures := 0
				if !pays {
					treasures = tax.Treasures
				}
				if got := treasuresOf(g, owner.ID); got != treasures {
					t.Errorf("%s: %d Treasures for the tax's controller, want %d", where, got, treasures)
				}
				if got := treasuresOf(g, payer.ID); got != 0 {
					t.Errorf("%s: %d Treasures for the payer", where, got)
				}
				if got := owner.Hand.Size() - hand; got != draws {
					t.Errorf("%s: drew %d, want %d", where, got, draws)
				}
				if onStack := g.StackItemForEffect(spell) != nil; onStack != (pays || !tax.Counters) {
					t.Errorf("%s: the spell on the stack = %v", where, onStack)
				}
				for _, ev := range g.Events[start:] {
					if !slices.Contains(allowed, ev.Kind) {
						t.Errorf("%s: emitted %s, which the order check doesn't expect", where, ev.Kind)
					}
				}
			}
		}
	}
	if wards < 50 || drawers != 3 || treasurers != 1 {
		t.Fatalf("%d declared taxes, %d wards, %d draws and %d Treasures: the probe reads the wrong registry", seen, wards, drawers, treasurers)
	}
	t.Logf("%d declared taxes: %d wards, %d that draw", seen, wards, drawers)
}

// A draw by a tax's controller changes nothing any other player's mana
// ability reads, so the payer's mana is the same before and after it. The
// skip relies on that for draws (a ward's countered spell, which goes to
// the payer's own graveyard, it checks for).
func TestNoManaAbilityReadsAnOpponentsDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	type probe struct {
		where  string
		src    uuid.UUID
		ab     game.ManaAbilityShape
		before string
	}
	read := func(p probe) (out string) {
		defer func() {
			if r := recover(); r != nil {
				out = "panic"
			}
		}()
		g.WithWriteLock(func() {
			if p.ab.Condition != nil {
				out += fmt.Sprintf("condition %v;", p.ab.Condition(g, me.ID, p.src))
			}
			if p.ab.ProducedFunc != nil {
				out += fmt.Sprintf("produced %v", p.ab.ProducedFunc(g, me.ID, p.src))
			}
		})
		return out
	}
	var probes []probe
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, ab := range d.ManaAbilities {
			if ab.Condition == nil && ab.ProducedFunc == nil {
				continue
			}
			// Off the battlefield list on purpose: a thousand permanents at
			// once would change what each of them reads.
			probes = append(probes, probe{where: fmt.Sprintf("%s mana ability %d (%s)", key, i, ab.Label), src: uuid.New(), ab: ab})
		}
	}
	if len(probes) < 100 {
		t.Fatalf("%d probes: the probe reads the wrong registry", len(probes))
	}
	for n := 0; n < 9; n++ {
		for i := range probes {
			probes[i].before = read(probes[i])
		}
		effectstest.DrawN(g, opp, 1)
		for _, p := range probes {
			if after := read(p); after != p.before {
				t.Errorf("%s: an opponent's draw changed %q to %q", p.where, p.before, after)
			}
		}
	}
	t.Logf("%d mana abilities probed", len(probes))
}
