package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d098 (Time Spiral, #5596): Nantuko Shaman, Opal Guardian,
// Pardic Dragon, Pendelhaven Elder, Pentarch Paladin, Pentarch Ward, Phyrexian
// Totem, Plated Pegasus, Premature Burial and Primal Forcemage.

const (
	d098Shaman   = "3871cad2-e793-4c41-ac79-f84cbc2634a5"
	d098Guardian = "b7c2c174-668d-4094-9aef-8b60c504b9b4"
	d098Dragon   = "a4fa2afe-52fc-4ad0-a694-693cb9c88096"
	d098Elder    = "867379cb-a084-4c84-97ee-557fb60814cd"
	d098Paladin  = "f27f91fb-009a-4cbd-858e-15db88b65b9f"
	d098Ward     = "70d39ca3-1bbd-47ec-8723-2abe35b6dc51"
	d098Totem    = "65afedc9-9446-4417-8576-807279061342"
	d098Pegasus  = "30b99bee-c16e-4936-b688-1a256dd0c196"
	d098Burial   = "78d47e49-42bf-404d-b47b-3fbea765ca9a"
	d098Forcemag = "0daed54c-ced9-4910-b62f-693f25190607"
)

func TestD098EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d098Shaman: "Nantuko Shaman", d098Guardian: "Opal Guardian", d098Dragon: "Pardic Dragon",
		d098Elder: "Pendelhaven Elder", d098Paladin: "Pentarch Paladin", d098Ward: "Pentarch Ward",
		d098Totem: "Phyrexian Totem", d098Pegasus: "Plated Pegasus", d098Burial: "Premature Burial",
		d098Forcemag: "Primal Forcemage",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// d098CastFree casts a free spell from p's hand and lets the stack settle.
func d098CastFree(t *testing.T, g *game.Game, p *game.Player, name, typeLine string, colors []string, pw, tough int, keywords ...string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Colors: colors, Keywords: keywords,
		Power: pw, Toughness: tough, Owner: p.ID, Controller: p.ID})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestD098NantukoShamanDrawsOnlyWithNoTappedLands(t *testing.T) {
	for _, tapped := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		if tapped {
			effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true})
		} else {
			effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		effectstest.FillPool(me, 2)
		effectstest.FillPoolColored(me, "G", 1)
		id := effectstest.HandCardFull(me, "Nantuko Shaman", "Creature — Insect Shaman", "{2}{G}", d098Shaman, []string{"G"})
		before := me.Hand.Size() - 1
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		want := before
		if !tapped {
			want++
		}
		if got := me.Hand.Size(); got != want {
			t.Errorf("tapped land %v: hand %d, want %d", tapped, got, want)
		}
	}
}

func TestD098NantukoShamanHasSuspendOne(t *testing.T) {
	effectstest.S40SuspendAction(t, d098Shaman, 1, "{2}{G}{G}")
}

func TestD098OpalGuardianWakesOnAnOpponentsCreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, owner := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	perm := effectstest.ApaPush(g, owner.ID, owner.ID, effectstest.StCard("Opal Guardian", d098Guardian, "Enchantment", 0, 0))
	mine := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Opal Guardian", d098Guardian, "Enchantment", 0, 0))
	d098CastFree(t, g, me, "Test Rock", "Artifact", nil, 0, 0)
	d098CastFree(t, g, me, "Test Charm", "Enchantment", []string{"W"}, 0, 0)
	if c := effectstest.ApaLive(g, perm); c == nil || c.HasCardType("creature") {
		t.Fatal("it woke on a spell that is not a creature spell")
	}
	d098CastFree(t, g, me, "Test Bear", "Creature — Bear", []string{"G"}, 2, 2)
	c := effectstest.ApaLive(g, perm)
	if c == nil || !c.HasCardType("creature") || c.HasCardType("enchantment") || !c.HasSubtype("Gargoyle") {
		t.Fatalf("not a Gargoyle creature (and no longer an enchantment): %+v", c)
	}
	if p, th := effectstest.PtOf(t, g, perm); p != 3 || th != 4 {
		t.Errorf("it is %d/%d, want 3/4", p, th)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, perm, "flying") {
		t.Error("no flying")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, perm, game.ProtectionFromColor("R")) {
		t.Error("no protection from red")
	}
	if c := effectstest.ApaLive(g, mine); c == nil || c.HasCardType("creature") {
		t.Error("the caster's own Guardian woke on its own controller's spell")
	}
}

func TestD098PardicDragonSuspendFireAndTheOpponentsCounter(t *testing.T) {
	effectstest.S40SuspendAction(t, d098Dragon, 2, "{R}{R}")
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		id := effectstest.HandCardForTest(me, "Pardic Dragon", "Creature — Dragon", d098Dragon)
		effectstest.FillPoolColored(me, "R", 2)
		if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
			t.Fatalf("suspend: %v", err)
		}
		// Its own controller's spell does not trigger it.
		effectstest.CastCatalogSpell(t, g, "My Instant", "Instant", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 2 {
			t.Fatalf("%d time counters after my own spell, want 2", got)
		}
		spell := uuid.New()
		g.WithWriteLock(func() {
			opp.Hand.PushTop(game.Card{InstanceID: spell, Name: "Their Instant", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
		})
		if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
			t.Fatalf("opponent casts: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		want := 2
		if yes {
			want = 3
		}
		if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != want {
			t.Errorf("opponent answered %v: %d time counters, want %d", yes, got, want)
		}
	}
}

func TestD098PardicDragonFirebreathing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Pardic Dragon", d098Dragon, "Creature — Dragon", 4, 4))
	effectstest.FillPoolColored(me, "R", 2)
	for i := 0; i < 2; i++ {
		if err := effectstest.InvB1Activate(g, me.ID, id, 0); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, _ := effectstest.PtOf(t, g, id); p != 6 {
		t.Errorf("power %d, want 6", p)
	}
}

func TestD098PendelhavenElderPumpsOnlyYour1x1s(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	elder := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Pendelhaven Elder", d098Elder, "Creature — Elf Shaman", 1, 1))
	small := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Small", "", "Creature — Elf", 1, 1))
	big := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Big", "", "Creature — Elf", 2, 2))
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Theirs", "", "Creature — Elf", 1, 1))
	if err := effectstest.InvB1Activate(g, me.ID, elder, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID][2]int{elder: {2, 3}, small: {2, 3}, big: {2, 2}, theirs: {1, 1}} {
		if p, th := effectstest.PtOf(t, g, id); p != want[0] || th != want[1] {
			t.Errorf("%v is %d/%d, want %d/%d", id, p, th, want[0], want[1])
		}
	}
}

func TestD098PentarchPaladinDestroysOnlyThePermanentsOfTheChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	pal := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Pentarch Paladin", OracleID: d098Paladin,
		TypeLine: "Creature — Human Knight", Colors: []string{"W"}, Power: 3, Toughness: 3, ChosenColor: "R"})
	red := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Red Thing", TypeLine: "Creature — Goblin", Colors: []string{"R"}, Power: 1, Toughness: 1})
	green := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Green Thing", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1})
	rock := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	effectstest.FillPoolColored(me, "W", 2)
	for _, bad := range []uuid.UUID{green, rock} {
		if err := effectstest.InvB1Activate(g, me.ID, pal, 0, game.TargetRef{Kind: game.TargetCard, ID: bad}); err == nil {
			t.Error("targeted a permanent that is not the chosen color")
		}
	}
	if err := effectstest.InvB1Activate(g, me.ID, pal, 0, game.TargetRef{Kind: game.TargetCard, ID: red}); err != nil {
		t.Fatalf("activate on a red permanent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(red) || !g.Battlefield.Contains(green) || !g.Battlefield.Contains(rock) {
		t.Error("only the red permanent should be destroyed")
	}
}

func TestD098PentarchPaladinChoosesAColorAsItEntersAndHasFlanking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "W", 3)
	id := effectstest.HandCardFull(me, "Pentarch Paladin", "Creature — Human Knight", "{2}{W}{W}{W}", d098Paladin, []string{"W"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "U")
	if c := effectstest.FindTestCard(g, id); c == nil || c.ChosenColor != "U" {
		t.Errorf("chosen color %+v, want U", c)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, game.KeywordFlanking) {
		t.Error("no flanking")
	}
}

func TestD098PentarchWardDrawsAndGivesProtectionFromTheChosenColor(t *testing.T) {
	for _, color := range []string{"R", "W"} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		host := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Host", "", "Creature — Elf", 2, 2))
		effectstest.FillPool(me, 2)
		effectstest.FillPoolColored(me, "W", 1)
		id := effectstest.HandCardFull(me, "Pentarch Ward", "Enchantment — Aura", "{2}{W}", d098Ward, []string{"W"})
		hand := me.Hand.Size() - 1
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerColor(t, g, me.ID, color)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size(); got != hand+1 {
			t.Errorf("%s: hand %d, want %d (the Ward draws a card)", color, got, hand+1)
		}
		want := map[string]string{"R": "red", "W": "white"}[color]
		if got := effectstest.ProtectionsOn(t, g, host); !effectstest.HasString(got, want) {
			t.Errorf("the host's protections = %q, want %s", got, want)
		}
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s: the Ward fell off its own creature", color)
		}
	}
}

func d098TotemTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Phyrexian Totem", d098Totem, "Artifact", 0, 0))
	return g, me, id
}

func TestD098PhyrexianTotemMakesBlackMana(t *testing.T) {
	g, me, id := d098TotemTable(t)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("mana: %v", err)
	}
	if got := effectstest.Batch01PoolColors(me); len(got) != 1 || got[0] != "B" {
		t.Errorf("pool %v, want one B", got)
	}
}

func TestD098PhyrexianTotemAnimatesUntilEndOfTurn(t *testing.T) {
	g, me, id := d098TotemTable(t)
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "B", 1)
	if err := effectstest.InvB1Activate(g, me.ID, id, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ApaLive(g, id)
	if c == nil || !c.HasCardType("creature") || !c.HasCardType("artifact") || !c.HasSubtype("Horror") || !c.HasSubtype("Phyrexian") {
		t.Fatalf("not a Phyrexian Horror artifact creature: %+v", c)
	}
	if p, th := effectstest.PtOf(t, g, id); p != 5 || th != 5 {
		t.Errorf("it is %d/%d, want 5/5", p, th)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "trample") {
		t.Error("no trample")
	}
	if cols := c.EffectiveColors(); len(cols) != 1 || cols[0] != "B" {
		t.Errorf("colors %v, want black", cols)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.AdvanceToUpkeepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	if c := effectstest.ApaLive(g, id); c == nil || c.HasCardType("creature") {
		t.Error("it is still a creature after the turn ended")
	}
}

func TestD098PhyrexianTotemSacrificesThatManyOnlyWhileACreature(t *testing.T) {
	for _, animated := range []bool{true, false} {
		g, me, id := d098TotemTable(t)
		a := effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
		b := effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
		src := effectstest.ApaPush(g, g.Seats[1].ID, g.Seats[1].ID, effectstest.StCard("Pinger", "", "Creature — Elf", 1, 1))
		if animated {
			effectstest.FillPool(me, 2)
			effectstest.FillPoolColored(me, "B", 1)
			if err := effectstest.InvB1Activate(g, me.ID, id, 0); err != nil {
				t.Fatalf("activate: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		effectstest.DamageAndSettle(t, g, src, id, 2)
		effectstest.PassPriorityAroundTable(t, g)
		prompts := 0
		for _, ch := range g.PendingChoices {
			if ch != nil && ch.Kind == game.PendingChoiceSacrifice && ch.Chooser == me.ID {
				prompts++
			}
		}
		if animated {
			if prompts != 2 {
				t.Fatalf("animated: %d sacrifice prompts, want 2", prompts)
			}
			effectstest.AnswerSacrifice(t, g, me.ID, a)
			effectstest.AnswerSacrifice(t, g, me.ID, b)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
				t.Error("the chosen permanents were not sacrificed")
			}
		} else if prompts != 0 {
			t.Errorf("not a creature: %d sacrifice prompts, want none", prompts)
		}
	}
}

func TestD098PlatedPegasusPreventsOneOfASpellsDamageOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Plated Pegasus", d098Pegasus, "Creature — Pegasus", 1, 2))
	life := opp.Life
	effectstest.Batch01OpponentCasts(t, g, me, "Lightning Bolt", effectstest.LightningBoltOracle, "", effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("a Bolt did %d damage to a player, want 2 (3 less 1)", life-opp.Life)
	}
	// A creature's damage is not a spell's: nothing is prevented.
	src := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Pinger", "", "Creature — Elf", 1, 1))
	life = opp.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, opp.ID, 3); err != nil {
			t.Fatal(err)
		}
	})
	if opp.Life != life-3 {
		t.Errorf("a creature did %d damage, want all 3", life-opp.Life)
	}
}

func TestD098PlatedPegasusHasFlashAndFlying(t *testing.T) {
	spec, _ := effects.Lookup(d098Pegasus)
	have := map[string]bool{}
	for _, k := range spec.PrintedKeywords {
		have[k] = true
	}
	if !have["flash"] || !have["flying"] {
		t.Errorf("keywords %v", spec.PrintedKeywords)
	}
}

func TestD098PrematureBurialNeedsACreatureThatEnteredSinceYourLastTurnEnded(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	enter := func(c game.Card) uuid.UUID {
		id := effectstest.ApaPush(g, opp.ID, opp.ID, c)
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id}) })
		return id
	}
	bear := game.Card{Name: "Old Bear", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2}
	// On my first turn nothing of mine has ended: a creature that entered counts.
	first := enter(bear)
	cast := func(target uuid.UUID) error {
		effectstest.FillPoolColored(me, "B", 2)
		id := effectstest.HandCardFull(me, "Premature Burial", "Sorcery", "{1}{B}", d098Burial, []string{"B"})
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
	}
	if err := cast(first); err != nil {
		t.Fatalf("a creature that entered this turn was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(first) {
		t.Fatal("the creature survived")
	}
	// A creature that entered during my turn is old once my turn has ended.
	old := enter(bear)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	fresh := enter(game.Card{Name: "New Bear", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2})
	black := enter(game.Card{Name: "New Zombie", TypeLine: "Creature — Zombie", Colors: []string{"B"}, Power: 2, Toughness: 2})
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.AdvanceToMain(t, g)
	if err := cast(old); err == nil {
		t.Error("a creature that entered before my last turn ended was a legal target")
	}
	if err := cast(black); err == nil {
		t.Error("a black creature was a legal target")
	}
	if err := cast(fresh); err != nil {
		t.Fatalf("a creature that entered since my last turn ended was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fresh) || !g.Battlefield.Contains(old) {
		t.Error("only the fresh creature should be destroyed")
	}
}

func TestD098PrimalForcemagePumpsOtherCreaturesYouControlOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mage := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Primal Forcemage", d098Forcemag, "Creature — Elf Shaman", 2, 2))
	mine := d098CastFree(t, g, me, "Test Bear", "Creature — Bear", []string{"G"}, 2, 2)
	theirs := d098CastFree(t, g, opp, "Their Bear", "Creature — Bear", []string{"G"}, 2, 2, "flash")
	if p, th := effectstest.PtOf(t, g, mine); p != 5 || th != 5 {
		t.Errorf("my creature is %d/%d, want 5/5", p, th)
	}
	if p, th := effectstest.PtOf(t, g, theirs); p != 2 || th != 2 {
		t.Errorf("their creature is %d/%d, want 2/2", p, th)
	}
	if p, th := effectstest.PtOf(t, g, mage); p != 2 || th != 2 {
		t.Errorf("the Forcemage is %d/%d, want 2/2", p, th)
	}
}
