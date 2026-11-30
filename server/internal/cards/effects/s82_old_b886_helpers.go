package effects

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b886_helpers.go — Antiquities, counters and life, batch 886 (S82 OLD, #5640).

// --- Powerleech ---------------------------------------------------------------

// OldB886PowerleechWhen is Powerleech's trigger condition: an artifact an opponent
// controls became tapped, or an opponent activated an artifact's ability (a mana
// ability too, CR 605.3) whose cost has no {T} (CR 107.5). The artifact of an
// activation is read as it was on the battlefield, so a cost that sacrificed it
// still counts (CR 603.10).
func OldB886PowerleechWhen(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventTapCard:
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && g.Battlefield.Contains(ev.CardID) && c.HasCardType("artifact") &&
			c.Controller != source.Controller
	case game.EventActivateAbility, game.EventManaAbilityActivated:
		if ev.TapSymbol || ev.Actor == source.Controller {
			return false
		}
		if c, ok := g.LookupCardForEffect(ev.CardID); ok && g.Battlefield.Contains(ev.CardID) {
			return c.HasCardType("artifact")
		}
		if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
			for _, t := range info.Characteristic.Types {
				if t == "artifact" {
					return true
				}
			}
		}
	}
	return false
}

// --- Tablet of Epityr and Urza's Chalice ---------------------------------------

func oldB886GainOne(ctx *Context, r game.PayUnlessAnswer) error {
	return GainLife{Player: r.Chooser, Amount: 1}.Apply(ctx)
}

// oldB886TabletGain and oldB886ChaliceGain are the paid halves of "you may pay {1}. If you do, you
// gain 1 life". On-disk keys: never renamed, never reused.
var oldB886TabletGain = PayUnlessBranches("pay-unless/s82-old-b886-tablet-of-epityr-gain-life", oldB886GainOne, nil)
var oldB886ChaliceGain = PayUnlessBranches("pay-unless/s82-old-b886-urzas-chalice-gain-life", oldB886GainOne, nil)

// OldB886TabletOfEpityrTrigger is "Whenever an artifact you control is put into a graveyard from the
// battlefield, you may pay {1}. If you do, you gain 1 life." One trigger per artifact, the Tablet
// itself included; the artifact's controller is read as it last existed (CR 603.10a).
func OldB886TabletOfEpityrTrigger(label string) game.TriggeredAbility {
	return On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if !B23ArtifactPutIntoGraveyardFromBattlefield(ev, g) {
			return false
		}
		info, ok := g.LastKnownPermanentForEffect(ev.CardID)
		return ok && info.Controller == source.Controller
	}, label, oldB886MayPayOneGainOne("Tablet of Epityr", oldB886TabletGain))
}

// OldB886UrzasChaliceTrigger is "Whenever a player casts an artifact spell, you may pay {1}. If you
// do, you gain 1 life."
func OldB886UrzasChaliceTrigger(label string) game.TriggeredAbility {
	return On(game.EventCast, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		spell, ok := g.LookupCardForEffect(ev.CardID)
		return ok && spell.HasCardType("artifact")
	}, label, oldB886MayPayOneGainOne("Urza's Chalice", oldB886ChaliceGain))
}

func oldB886MayPayOneGainOne(name string, then game.PayUnlessElse) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return MayPay{
			Chooser:  item.Controller,
			Cost:     "{1}",
			Question: name + " — pay {1} to gain 1 life?",
			Then:     then,
		}.Apply(NewContext(g, item))
	}
}

// --- Ashnod's Transmogrant, Dwarven Weaponsmith ---------------------------------

// OldB886TransmograntResolve is "Put a +1/+1 counter on target nonartifact creature. That creature
// becomes an artifact in addition to its other types." The type change has no duration: it lasts as
// long as the creature is this object (CR 611.2a, 400.7).
func OldB886TransmograntResolve(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
		return err
	}
	if !OnBattlefield(g, id) {
		return nil
	}
	return ScopedEffectFor{
		Target:   id,
		Mods:     []game.Mod{game.AddTypesMod("Artifact")},
		Duration: g.PinnedTo(game.IndefiniteDuration(), id),
		Label:    "Ashnod's Transmogrant — becomes an artifact in addition to its other types",
	}.Apply(ctx)
}

// OldB886PutPlusOneCounterOnTarget is "Put a +1/+1 counter on target creature."
func OldB886PutPlusOneCounterOnTarget(g *game.Game, item *game.StackItem) error {
	return PutPlusOneCounterOnTheTarget(NewContext(g, item))
}

// --- Bronze Tablet -------------------------------------------------------------

// OldB886NontokenPermanentAnOpponentOwns is the target clause of Bronze Tablet: a nontoken permanent
// whose owner is not the player activating the ability (CR 108.3).
func OldB886NontokenPermanentAnOpponentOwns() CardPredicate {
	return func(_ *game.Game, caster uuid.UUID, c game.Card) bool {
		return !c.IsToken() && c.Owner != caster
	}
}

// oldB886BronzeTabletExile is "Exile this artifact and target nontoken permanent an opponent owns.
// That player may pay 10 life. If they do, put this card into its owner's graveyard. Otherwise, that
// player owns this card and you own the other exiled card." The two leave together; the question is
// asked of the target's owner as it was on the battlefield, once the exile has settled.
func OldB886BronzeTabletExile(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	target, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	victim, found := g.LookupCardForEffect(target)
	if !found {
		return nil
	}
	ids := []uuid.UUID{target}
	if OnBattlefield(g, item.SourceCardID) && !SourceIsNewObject(g, item) {
		ids = []uuid.UUID{item.SourceCardID, target}
	}
	tail := ctx.ItemTail(oldB886BronzeTabletAsk)
	tail.Carry = []uuid.UUID{item.SourceCardID, target, victim.Owner}
	return g.ExileCardsKeyedForEffect(ids, tail)
}

// oldB886BronzeTabletAsk asks the target's owner the 10 life question once the exile has settled; the
// tail's Carry is the Tablet, the target and that owner. With the target not in exile there is no
// "other exiled card" and no question.
var oldB886BronzeTabletAsk = CardTail("s82-old-b886/bronze-tablet-ask", func(ctx *Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) < 3 {
		return nil
	}
	target, owner := o.Tail.Carry[1], o.Tail.Carry[2]
	reached := false
	for _, id := range o.IDs {
		if id == target {
			reached = true
		}
	}
	if !reached || ctx.Game.PlayerByIDForEffect(owner) == nil {
		return nil
	}
	return B23PayLifeUnless{
		Chooser:  owner,
		Life:     10,
		Question: "Bronze Tablet — pay 10 life? (Otherwise you own the Tablet and its controller owns your card)",
		Else:     oldB886BronzeTabletOutcome,
		Carry:    []uuid.UUID{o.Tail.Carry[0], target},
	}.Apply(ctx)
})

// oldB886BronzeTabletOutcome holds both halves of the question. A payment puts the Tablet into its
// owner's graveyard; a refusal (or an owner who can't pay) swaps the owners: that player now owns the
// Tablet and the ability's controller owns the other exiled card. A card no longer in exile is left
// alone. The Carry is the Tablet and the other card; the ability's controller is the context's. An
// on-disk key: never renamed, never reused.
var oldB886BronzeTabletOutcome = PayUnlessBranches("pay-unless/s82-old-b886-bronze-tablet-outcome",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) < 2 || !oldB886InExile(ctx.Game, r.Carry[0]) {
			return nil
		}
		return ctx.Game.PutIntoGraveyardForEffect(r.Carry[0])
	},
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) < 2 {
			return nil
		}
		controller, tablet, other := ctx.Controller(), r.Carry[0], r.Carry[1]
		if oldB886InExile(ctx.Game, tablet) {
			ctx.Game.SetExiledCardOwnerForEffect(tablet, r.Chooser)
		}
		if oldB886InExile(ctx.Game, other) {
			ctx.Game.SetExiledCardOwnerForEffect(other, controller)
		}
		return nil
	})

func oldB886InExile(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneExile
}

// --- Reverse Polarity ----------------------------------------------------------

// OldB886ReversePolarity is "You gain X life, where X is twice the damage dealt to you so far this
// turn by artifacts."
func OldB886ReversePolarity(_ *game.StackItem, ctx *Context) error {
	n := ctx.Game.DamageDealtToPlayerThisTurnByArtifactsForEffect(ctx.Controller())
	return GainLife{Player: ctx.Controller(), Amount: 2 * n}.Apply(ctx)
}

// --- Tawnos's Coffin -----------------------------------------------------------

const oldB886CoffinNotePrefix = "coffin:"

// oldB886CoffinNote words "note the number and kind of counters that were on that creature" for the
// creature `id`: the Coffin's note, which a leaves-the-battlefield trigger reads back as it last
// existed (CR 608.2h).
func oldB886CoffinNote(id uuid.UUID, counters map[string]int) string {
	b, _ := json.Marshal(counters)
	return oldB886CoffinNotePrefix + id.String() + ":" + string(b)
}

func oldB886ParseCoffinNote(note string) (uuid.UUID, map[string]int, bool) {
	rest, ok := strings.CutPrefix(note, oldB886CoffinNotePrefix)
	if !ok {
		return uuid.Nil, nil, false
	}
	idText, countersText, ok := strings.Cut(rest, ":")
	if !ok {
		return uuid.Nil, nil, false
	}
	id, err := uuid.Parse(idText)
	if err != nil {
		return uuid.Nil, nil, false
	}
	var counters map[string]int
	if err := json.Unmarshal([]byte(countersText), &counters); err != nil {
		return uuid.Nil, nil, false
	}
	return id, counters, true
}

// OldB886TawnossCoffinExile is "{3}, {T}: Exile target creature and all Auras attached to it. Note the
// number and kind of counters that were on that creature." The creature and its Auras leave as one
// event, creature first, each linked to the Coffin (CR 607.2a); the counters are noted on the Coffin.
func OldB886TawnossCoffinExile(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	counters := map[string]int{}
	for k, v := range c.Counters {
		if v > 0 {
			counters[k] = v
		}
	}
	link, ok := g.PermanentRefForEffect(item.SourceCardID)
	if !ok {
		link = game.ObjectRef{}
	}
	g.AddNoteForEffect(item.SourceCardID, oldB886CoffinNote(id, counters))
	return g.ExileLinkedKeyedForEffect(link, S82OldB366WithAttachedAuras(ctx, []uuid.UUID{id}), game.KeyedTail{})
}

// OldB886TawnossCoffinReturn is "When this artifact leaves the battlefield or becomes untapped, return
// that exiled card to the battlefield under its owner's control tapped with the noted number and kind
// of counters on it. If you do, return the other exiled cards to the battlefield under their owners'
// control attached to that permanent." The exiled card is the creature the Coffin's latest note
// names, if it is still in exile; the other cards are the Coffin's other exiled cards.
func OldB886TawnossCoffinReturn(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	link, ok := g.PermanentRefForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	linked := map[uuid.UUID]bool{}
	var order []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(link)) {
		linked[c.InstanceID] = true
		order = append(order, c.InstanceID)
	}
	if len(order) == 0 {
		return nil
	}
	notes := g.NotesForEffect(item.SourceCardID)
	for i := len(notes) - 1; i >= 0; i-- {
		creature, counters, ok := oldB886ParseCoffinNote(notes[i])
		if !ok || !linked[creature] {
			continue
		}
		var others []uuid.UUID
		for _, id := range order {
			if id != creature {
				others = append(others, id)
			}
		}
		tail := ctx.ItemTail(oldB383FlickerformReattach)
		tail.Carry = others
		return ReturnFromExile{Target: creature, Tapped: true, Counters: counters, ThenTail: tail}.Apply(ctx)
	}
	return nil
}
