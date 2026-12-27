package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch28_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 28 (#390, `edhrec_rank` 2940–3040). Own file per
// the #231 convention; every package-level name carries the b28
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "whenever you gain
// life" is b10YouGainedLife, the once-per-turn trigger tally is
// b11TriggeredThisTurn, "whenever you attack with N or more
// creatures" is b16PlayerAttackedWithAtLeast, "if you cast it" is
// b16EnteredFromStack, the fight is b10Fight, "another creature you
// control enters" is b13AnotherCreatureYouControlEntered, "whenever
// you cast a noncreature spell" is b10NoncreatureSpellCastByYou, the
// dies-trigger power read is b13LastKnownPower, devotion is
// devotionTo, the lord builders are TribalAnthem /
// TribalKeywordGrant, "each opponent loses N and you gain N" is
// eachOpponentLosesLife + GainLife, the graveyard probe for the
// Hazel's Brewmaster split is b24GraveyardHasCreatureCard's shape,
// and the Soldier with lifelink is b22WhiteSoldierLifelinkToken.

// --- tokens ------------------------------------------------------

// b28WhiteSpiritFlyingToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B28WhiteSpiritFlyingToken() game.Card { return TokenCard("1/1 white Spirit with flying") }

// b28EldraziScionToken is Spawnbed Protector's 1/1 colorless Eldrazi
// Scion with "Sacrifice this token: Add {C}" — the Spawn's mana
// ability on a 1/1 body.
func B28EldraziScionToken() game.Card { return TokenFromCatalog(printedB28EldraziScionToken) }

// printedB28EldraziScionToken is the Eldrazi Scion as PRINTED —
// the ability included. It is the catalog's entry for this token
// (token_catalog.go, #521): the ability is registered from here at
// boot, and the template that reaches the battlefield carries the
// key that finds it rather than the closure itself.
func printedB28EldraziScionToken() TokenTemplate {
	return TokenTemplate{
		Slug: "eldrazi-scion",
		Card: game.Card{
			Name:      "Eldrazi Scion",
			TypeLine:  "Token Creature — Eldrazi Scion",
			Power:     1,
			Toughness: 1,
		},
		Mana: []game.ManaAbilityShape{{
			SacrificeCost: true,
			Produced:      "{C}",
			Label:         "Sacrifice this creature: Add {C}",
		}},
		Text: "Sacrifice this token: Add {C}.",
	}
}

// --- trigger conditions ------------------------------------------

// b28DoneThisTurn reports whether `source` has already carried out the
// instruction its "Do this only once each turn" limits, as recorded
// under doneLabel by b28NoteDoneThisTurn. The limit is on the DOING,
// not the trigger: an optional trigger still goes on the stack and asks
// its "you may" as it resolves (CR 603.5, #2494), and declining does
// not use up the turn. A label of its own, never the stack label: every
// resolution is tallied under that, declined or not. Per object, like
// the tally.
func B28DoneThisTurn(g *game.Game, source uuid.UUID, doneLabel string) bool {
	return g.ResolvedThisTurn(source, doneLabel) > 0
}

// b28NoteDoneThisTurn records that `source` has carried out its
// once-each-turn instruction (b28DoneThisTurn).
func B28NoteDoneThisTurn(g *game.Game, source uuid.UUID, doneLabel string) {
	g.NoteDoneThisTurn(source, doneLabel)
}

// b28CreatureWasDealtDamage is Repercussion's condition: a creature
// on the battlefield was dealt damage, by anything. The creature is
// still there when the event fires (state-based actions run after),
// so its controller is read live and handed back for the trigger to
// aim at.
func B28CreatureWasDealtDamage(ev game.Event, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Target == uuid.Nil {
		return game.Card{}, false
	}
	if z := g.FindCardZoneForEffect(ev.Target); z == nil || z.Kind != game.ZoneBattlefield {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.Target)
	if !ok || !c.IsCreature() {
		return game.Card{}, false
	}
	return c, true
}

// b28DragonYouControlTargetedByOpponent is Thunderbreak Regent's
// condition: a Dragon the source's controller controls became the
// target of a spell or ability whose controller is an opponent.
// EventBecomesTarget fires once per target slot (CR 115.3) at
// announce, with the targeting player in Actor and the targeted card
// in CardID (uuid.Nil for a player target, which is what keeps a
// player-targeting spell from matching). The Regent is a Dragon and
// counts for its own trigger.
func B28DragonYouControlTargetedByOpponent(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventBecomesTarget || ev.CardID == uuid.Nil {
		return false
	}
	if !ActorIsAnOpponent(ev, source, g) {
		return false
	}
	if !OnBattlefield(g, ev.CardID) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.HasSubtype(source.TextSubtype("Dragon"))
}

// b28YouSacrificedArtifactOrCreature is Ravenous Squirrel's condition
// — b12YouSacrificedAnArtifact widened to "an artifact or creature".
// The sacrifice event fires before the zone move, so the permanent is
// still on the battlefield to be read.
func B28YouSacrificedArtifactOrCreature(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventSacrifice || ev.Actor != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (c.IsArtifact() || c.IsCreature())
}

// b28SelfBlocked is "whenever this creature blocks a creature" —
// Brimaz's second trigger. EventBlock names the blocker in CardID and
// the attacker in Target, and is emitted once per pair of the FINAL
// block declaration (#830): a blocker re-pointed before the lock-in
// blocks once, against the attacker it ends on.
func B28SelfBlocked(ev game.Event, source *game.Card) bool {
	return ev.Kind == game.EventBlock && ev.CardID == source.InstanceID && ev.Target != uuid.Nil
}

// WheneverThisBlocksItDoesntUntap is "Whenever this creature blocks a
// creature, that creature doesn't untap during its controller's next
// untap step" (Labyrinth Minotaur, Cleric of Chill Depths). One trigger
// per attacker blocked (CR 509.3b, b28SelfBlocked). The trigger stamps
// the attacker's object (Params.Object, CR 400.7), so one that left and
// came back before it resolved is a new object and is not marked. The
// mark is ADR 0058's controller-keyed one-shot, which follows the
// creature through a change of control.
func WheneverThisBlocksItDoesntUntap(label string) game.TriggeredAbility {
	t := On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return B28SelfBlocked(ev, source)
	}, label, func(g *game.Game, item *game.StackItem) error {
		attacker := item.Params.Object
		if attacker.ID == uuid.Nil || !OnBattlefield(g, attacker.ID) || g.ObjectEpochForEffect(attacker.ID) != attacker.Epoch {
			return nil
		}
		return DoesntUntapNextUntapStep{Targets: []uuid.UUID{attacker.ID}, Label: label}.Apply(NewContext(g, item))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.Target, Epoch: g.ObjectEpochForEffect(ev.Target)}
		return item
	}
	return t
}

// selfBlocksOnce is "whenever this creature blocks" with no object —
// CR 509.3a, which triggers ONCE however many attackers the creature
// blocks (#1706: High Ground, Palace Guard). The lock-in emits one
// EventBlock per attacker and numbers them in Amount, so only the
// first (Amount 1; 0 on a hand-built event) counts. "Whenever this
// blocks A creature" (CR 509.3b, Brimaz) is b28SelfBlocked, per pair.
func SelfBlocksOnce(ev game.Event, source *game.Card) bool {
	return B28SelfBlocked(ev, source) && ev.Amount <= 1
}

// b28GraveyardHasCreatureCardOfSubtype reports whether `player`'s
// graveyard holds a creature card with the given subtype — the
// question Spawnbed Protector's targeted declaration asks before it
// fires (the Hazel's Brewmaster split).
func B28GraveyardHasCreatureCardOfSubtype(g *game.Game, player uuid.UUID, subtype string) bool {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Graveyard == nil {
		return false
	}
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() && c.HasSubtype(subtype) {
			return true
		}
	}
	return false
}

// --- replacements ------------------------------------------------

// b28PermanentsYouControlEnterWithACounter is "each <match> you
// control enters with an additional +1/+1 counter on it" — Dragonstorm
// Globe's Dragons — as a
// CR 614 replacement on the entry of a permanent under the source's
// controller's control. Renata's shape (b27OtherCreaturesYouControlEnterWithACounter)
// with the "what enters" test as a parameter; `match` receives the
// entering card, still in its old zone, lent the source's text so a
// word it names follows a text change (HasSubtypeWord, CR 612.2, #3984).
func B28PermanentsYouControlEnterWithACounter(label string, match func(game.Card) bool) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil || ev.CardID == src.InstanceID {
				return false
			}
			entering, ok := g.LookupCardForEffect(ev.CardID)
			return ok && entering.Controller == src.Controller && match(game.ThroughTextOf(src, entering))
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.AddCounterAtETB("+1/+1", 1)
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// b28OtherCreaturesYouControlGetAnExtraCounter is Benevolent Hydra's
// "if one or more +1/+1 counters would be put on another creature
// you control, that many plus one are put on it instead" — Conclave
// Mentor's replacement with the Hydra itself excluded.
func B28OtherCreaturesYouControlGetAnExtraCounter(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventCounterPlaced},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventCounter || ev.CounterName != "+1/+1" || ev.CounterDelta <= 0 {
				return false
			}
			if src == nil || ev.CounterTarget == src.InstanceID {
				return false
			}
			target, ok := g.LookupCardForEffect(ev.CounterTarget)
			return ok && target.IsCreature() && target.Controller == src.Controller
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.CounterDelta++
			return nil
		},
		Modification: game.ModifyAdd(1),
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// b28DamageSourceControlledBy resolves the card a damage replacement
// event names as its source and reports whether `controller`
// controls it — a permanent on the battlefield, or a spell on the
// stack whose Controller is its caster. The "controls it" test reads
// damageSourceCharacteristics (#1430), so a source that has already
// left the battlefield is judged by the controller it had there (CR
// 608.2h), not by whoever the card in its new zone belongs to now.
// The Card itself is still the current-zone lookup, for callers that
// need live-only fields (instance ID, counters); those are only ever
// read after also confirming the source is presently on the
// battlefield, so a departed source never reaches them under the
// wrong identity. A source that cannot be found (it left every
// tracked zone) is nobody's, which errs weaker.
func b28DamageSourceControlledBy(ev *game.ReplacementEvent, g *game.Game, controller uuid.UUID) (game.Card, bool) {
	if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageSource == uuid.Nil {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.DamageSource)
	if !ok {
		return game.Card{}, false
	}
	ch, chOk := DamageSourceCharacteristics(ev, g)
	if !chOk || ch.Controller != controller {
		return game.Card{}, false
	}
	return c, true
}

// b28DamageTargetIsOpponentOrTheirPermanent reports whether a damage
// replacement event's target is an opponent of `controller` or a
// permanent an opponent controls — Fated Firepower's recipient
// clause.
func b28DamageTargetIsOpponentOrTheirPermanent(ev *game.ReplacementEvent, g *game.Game, controller uuid.UUID) bool {
	if ev.DamageTarget == uuid.Nil {
		return false
	}
	if p := g.PlayerByIDForEffect(ev.DamageTarget); p != nil {
		return PlayerIsAnOpponent(g, controller, p.ID)
	}
	if !OnBattlefield(g, ev.DamageTarget) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.DamageTarget)
	return ok && PlayerIsAnOpponent(g, controller, c.Controller)
}

// b28DoubleDamageFromCounteredCreaturesYouControl is Uncivil Unrest's
// second ability: damage dealt by a creature the source's controller
// controls that has a +1/+1 counter on it is doubled, whatever it is
// dealt to — combat and noncombat alike (Gratuitous Violence's
// shape, gated on the counter).
func B28DoubleDamageFromCounteredCreaturesYouControl(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil {
				return false
			}
			c, ok := b28DamageSourceControlledBy(ev, g, src.Controller)
			return ok && c.IsCreature() && OnBattlefield(g, c.InstanceID) && c.Counters["+1/+1"] > 0
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount *= 2
			return nil
		},
		Modification: game.ModifyMultiply(2),
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// b28AddCountersToDamageAtOpponents is Fated Firepower's replacement:
// damage a source the controller controls would deal to an opponent
// or to a permanent an opponent controls is increased by the number
// of `kind` counters on the source enchantment, read as the damage
// is dealt.
func B28AddCountersToDamageAtOpponents(label, kind string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || src.Counters[kind] <= 0 {
				return false
			}
			if _, ok := b28DamageSourceControlledBy(ev, g, src.Controller); !ok {
				return false
			}
			return b28DamageTargetIsOpponentOrTheirPermanent(ev, g, src.Controller)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) error {
			ev.DamageAmount += src.Counters[kind]
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// --- mana ---------------------------------------------------------

// b28ProducedDevotion is "Add an amount of {COLOR} equal to your
// devotion to <color>" — Karametra's Acolyte. Devotion is read at
// activation (devotionTo, CR 700.5: hybrid symbols count for every
// colour they offer); zero devotion adds nothing and still taps.
func B28ProducedDevotion(color string) func(*game.Game, uuid.UUID, uuid.UUID) game.ManaAmount {
	opts := []string{strings.ToUpper(color)}
	return func(g *game.Game, controller, _ uuid.UUID) game.ManaAmount {
		return game.ManaAmount{Options: opts, N: DevotionTo(g, controller, color)}
	}
}

// --- effect bodies -----------------------------------------------

// b28CopyEachLegalTargetXTimes is Doppelgang: for each announced
// target that is still legal, X tokens that are copies of it. Every
// target is snapshotted before any token lands, so a copy of one
// target is never itself copied.
func B28CopyEachLegalTargetXTimes(ctx *Context) error {
	x := ctx.X()
	if x <= 0 {
		return nil
	}
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			ids = append(ids, t.ID)
		}
	}
	// One creation (#4594): every copy is created, and enters, together.
	return CreateTokenCopiesTogether{Controller: ctx.Controller(), Copies: ids, N: x}.Apply(ctx)
}

// b28PutCountersOnEachCreatureYouControl puts n +1/+1 counters on
// every creature the item's controller controls — Nykthos Paragon's
// "that many +1/+1 counters on each creature you control". The set
// is snapshotted first so a counter payoff that makes a creature
// mid-loop is not counted.
func B28PutCountersOnEachCreatureYouControl(g *game.Game, item *game.StackItem, n int) error {
	if n <= 0 {
		return nil
	}
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (AddCounter{Target: id, Kind: "+1/+1", N: n}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// b28ReturnSelfToOwnersHand bounces the item's source if it is still
// on the battlefield — Arcanis the Omnipotent's "{2}{U}{U}: Return
// Arcanis to its owner's hand".
func B28ReturnSelfToOwnersHand(g *game.Game, item *game.StackItem) error {
	if !B09SourceStillOnBattlefield(g, item) {
		return nil
	}
	return BounceToHand{Target: item.SourceCardID}.Apply(NewContext(g, item))
}

// b28SearchDragonsNotNamed is Tiamat's search: up to five Dragon cards
// not named `except` with different names, revealed, to hand, then
// shuffle. Effective subtypes are not readable in a library, so the
// printed type line is what "Dragon card" means here, as it does for
// every other library search.
func B28SearchDragonsNotNamed(g *game.Game, item *game.StackItem, except string, reason string) error {
	return SearchLibrary{
		Player: item.Controller,
		Predicate: func(c game.Card) bool {
			// SearchLibrary lends the source's text (CR 612.2, #3984).
			return c.HasSubtypeWord("Dragon") && c.Name != except
		},
		Dest:    game.ZoneHand,
		Limit:   5,
		Reveal:  true,
		Shuffle: true,
		Rule:    SearchRuleDifferentNames,
		Reason:  reason,
	}.Apply(NewContext(g, item))
}

// b28GainLifeAndDraw is Lifeblood Hydra's death payout: n life and n
// cards, in printed order.
func b28GainLifeAndDraw(g *game.Game, item *game.StackItem, n int) error {
	if n <= 0 {
		return nil
	}
	ctx := NewContext(g, item)
	if err := (GainLife{Player: item.Controller, Amount: n}).Apply(ctx); err != nil {
		return err
	}
	return DrawCards{Player: item.Controller, N: n}.Apply(ctx)
}

// b28LifebloodHydraPayout is Lifeblood Hydra's declared Effect: it
// gains life and draws cards equal to its last-known power (CR
// 608.2h), read through ctx.TriggeringPermanent() (#1379) — the same
// layers-applied power plus counters b13LastKnownPower would give,
// stamped from the same live card in the same beat
// (battlefieldExitLocked), clamped at zero since a negative power
// pays out nothing.
func B28LifebloodHydraPayout(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, _ := ctx.TriggeringPermanent()
	power := info.Power
	if power < 0 {
		power = 0
	}
	return b28GainLifeAndDraw(g, item, power)
}

// b28ReturnChosenGraveyardCardToHandThenScions is Spawnbed
// Protector's end-step body: the chosen graveyard card, if one was
// chosen and it is still there, goes to hand, then two Eldrazi
// Scions either way.
func B28ReturnChosenGraveyardCardToHandThenScions(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := g.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if err := (ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return CreateToken{Controller: item.Controller, Template: B28EldraziScionToken(), N: 2}.Apply(ctx)
}
