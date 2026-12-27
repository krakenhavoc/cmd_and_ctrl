package effects

import (
	"fmt"
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// reality_fracture_helpers.go — small helpers shared by the Reality
// Fracture (FRA / FRC) cards. Append-only.

// rfCardsMilledThisTurn is the number of cards that were put into
// `owner`'s graveyard from their library this turn (Cruel
// Calculations). It reads this turn's events, which are bounded at the
// real turn boundary, and counts one per move: a card that left the
// graveyard and was milled again counts twice.
//
// A mill announces itself as an EventMill; other library-to-graveyard
// routes announce a plain EventZoneMove. A route that emitted both for
// one card would count it twice, so an event naming the same card as
// the one counted immediately before it is the same move.
//
// Caller holds g.mu.
func RfCardsMilledThisTurn(g *game.Game, owner uuid.UUID) int {
	n := 0
	var lastCounted uuid.UUID
	var lastIdx = -2
	for i, ev := range g.EventsThisTurn() {
		if ev.Kind != game.EventMill && ev.Kind != game.EventZoneMove {
			continue
		}
		if ev.OldZone != game.ZoneLibrary || ev.NewZone != game.ZoneGraveyard {
			continue
		}
		if ev.CardID == lastCounted && i-lastIdx <= 2 {
			lastIdx = i
			continue
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if ok && c.Owner == owner {
			n++
			lastCounted, lastIdx = ev.CardID, i
		}
	}
	return n
}

// AttackedThisTurn is the target predicate "creature that attacked this
// turn" (Hexhaven Dueling Arena): the per-object attack tally the turn
// keeps, so a creature that attacked and then left combat still counts
// and a creature that left and came back (a new object) does not.
func AttackedThisTurn() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		return g.TimesAttackedThisTurn(c.InstanceID) > 0
	}
}

// BecomeUnprepared is "[it] becomes unprepared" (CR 722.3b): the
// permanent loses the prepared designation and the copy of its prepare
// spell kept in exile. Not an error when nothing happens — a permanent
// that isn't prepared, or has left the battlefield, simply stays as it is.
type BecomeUnprepared struct {
	Target uuid.UUID
}

func (b BecomeUnprepared) Apply(ctx *Context) error {
	if ctx.IsNewSourceObject(b.Target) { // #1432
		return nil
	}
	return NothingIfGone(ctx.Game.UnprepareForEffect(b.Target))
}

// seedSutureResolve is Seed Suture, the prepare spell of both
// Blossom-Blessed Angel and Emergency Phytomedic: "Put a +1/+1 counter
// on target creature. You gain 1 life."
func SeedSutureResolve(_ *game.StackItem, ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if err := (AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return GainLife{Player: ctx.Controller(), Amount: 1}.Apply(ctx)
}

// soulTetherResolve is Soul Tether, the prepare spell of both Heartwood
// Crafter and Konstrari Improviser: "Create a Heartwood token."
func SoulTetherResolve(_ *game.StackItem, ctx *Context) error {
	return CreateToken{Template: HeartwoodToken(), N: 1}.Apply(ctx)
}

// castAPreparedSpell reports whether the spell the cast event named is a
// "prepared spell": the copy of a prepare spell its controller cast out
// of exile (CR 722.3c). Those are the only copies the cast path ever
// puts on the stack, so a cast spell that is a copy is a prepared spell.
func CastAPreparedSpell(g *game.Game, spellID uuid.UUID) bool {
	if c, ok := g.LookupCardForEffect(spellID); ok && c.PrepareCopy {
		return true
	}
	item := g.StackItemForEffect(spellID)
	return item != nil && item.IsCopy
}

// returnTargetGraveyardCardToHand is the body of "return target <card>
// from your graveyard to your hand": the first legal card target the
// trigger or spell announced goes to its owner's hand. Evolution
// Witness and Carnivorous Cultivator both end this way.
func ReturnTargetGraveyardCardToHand(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
		}
	}
	return nil
}

// frJaceSubtype is the planeswalker type "behold a Jace" and "Jace
// planeswalkers" name.
const FrJaceSubtype = "Jace"

// frYouControlAJace reports whether `player` controls a permanent with the
// Jace subtype — a Jace planeswalker card or the Jace token. It is the
// "choose a Jace you control" half of behold. Caller holds g.mu.
func frYouControlAJace(g *game.Game, player uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.HasSubtype(FrJaceSubtype) {
			return true
		}
	}
	return false
}

// frEntersTappedUnlessYouBeholdAJace is "As this land enters, you may
// behold a Jace. If you don't, this land enters tapped." (Theorist's
// Sanctum). Behold is "choose a Jace you control or reveal a Jace card
// from your hand". Choosing a Jace you control is free and strictly
// better than the tapped alternative, so a controlled Jace makes the
// replacement not apply at all (no prompt, enters untapped); otherwise
// the reveal-from-hand prompt of the reveal-lands is asked.
func FrEntersTappedUnlessYouBeholdAJace(name string) game.ReplacementEffect {
	rep := EntersTappedUnlessYouRevealFromHand(name, "a Jace card",
		func(c game.Card) bool { return c.HasSubtype(FrJaceSubtype) })
	rep.RowLabel = "Enters tapped unless you control a Jace or reveal one from your hand."
	applies := rep.AppliesTo
	rep.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		if !applies(ev, g, src) {
			return false
		}
		return !frYouControlAJace(g, ev.Actor)
	}
	return rep
}

// frPutLoyaltyCounterOnEachPlaneswalkerYouControl is "put a loyalty
// counter on each planeswalker you control" (Way of the Mentor, Way of
// the Necromancer). The set is fixed when the trigger resolves, and the
// walkers are the trigger controller's.
func FrPutLoyaltyCounterOnEachPlaneswalkerYouControl(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsPlaneswalker() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := NothingIfGone(g.AddCounterForEffect(id, game.CounterLoyalty, 1)); err != nil {
			return err
		}
	}
	return nil
}

// frYouActivatedALoyaltyAbility is "whenever you activate a loyalty
// ability": a loyalty ability (CR 606.2), printed or granted, announced
// by the source's controller.
func FrYouActivatedALoyaltyAbility(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventActivateAbility && ev.Loyalty && ev.Actor == source.Controller
}

// frLoyaltyAbilityRemovedAtLeast reports whether the loyalty ability an
// activation event announces has a loyalty cost of −n or lower, i.e. "you
// removed n or more loyalty counters to activate it". The cost is read off
// the planeswalker's current abilities by the event's label, because the
// loyalty cost path records no counters-removed fact. A planeswalker that
// has already left reads as false (weaker than printed, never stronger).
func FrLoyaltyAbilityRemovedAtLeast(ev game.Event, g *game.Game, n int) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	// #1944: a −X cost removed the X its activation announced, which
	// the ability's stack item carries.
	x := 0
	if it := g.StackItemForEffect(ev.StackItemID); it != nil && it.XValue > 0 {
		x = it.XValue
	}
	abs, _ := game.ActivatedAbilitiesWithOrigins(c)
	for _, ab := range abs {
		if ab.Label == ev.Label && ab.Cost.Loyalty != nil && ab.Cost.LoyaltyDelta(x) <= -n {
			return true
		}
	}
	return false
}

// frLethalDamage is the damage that would be lethal to a creature or
// planeswalker as it stands: the toughness less damage already marked for a
// creature, the loyalty for a planeswalker, and the larger of the two for
// something that is both (CR 120.4a).
func FrLethalDamage(c game.Card) int {
	lethal := 0
	if c.IsCreature() {
		lethal = c.CurrentToughness() - c.DamageMarked
	}
	if c.IsPlaneswalker() && c.Counters[game.CounterLoyalty] > lethal {
		lethal = c.Counters[game.CounterLoyalty]
	}
	if lethal < 0 {
		lethal = 0
	}
	return lethal
}

// --- fra-planeswalker-a ---------------------------------------------

// youControlAPlaneswalker is the Reality Fracture land condition —
// "unless you control a planeswalker". Read once as the land enters
// (CR 614.12), against effective types so a planeswalker that is also
// something else still counts.
func YouControlAPlaneswalker(g *game.Game, controller uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.IsPlaneswalker() {
			return true
		}
	}
	return false
}

// AjanisPridemateToken is Ajani Resolute's −4 token: a 2/2 white Cat
// Soldier named Ajani's Pridemate with "Whenever you gain life, put a
// +1/+1 counter on this token."
func AjanisPridemateToken() game.Card { return TokenFromCatalog(printedAjanisPridemateToken) }

// printedAjanisPridemateToken is that token as PRINTED, ability included.
func printedAjanisPridemateToken() TokenTemplate {
	return TokenTemplate{
		Slug: "ajanis-pridemate",
		Card: game.Card{
			Name:      "Ajani's Pridemate",
			TypeLine:  "Token Creature — Cat Soldier",
			Power:     2,
			Toughness: 2,
			Colors:    []string{"W"},
		},
		Triggered: []game.TriggeredAbility{
			WheneverYouGainLife("Ajani's Pridemate — put a +1/+1 counter on it", Do(CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Text: "Whenever you gain life, put a +1/+1 counter on this token.",
	}
}

// surveilKeepNoncreatureNonland is Chandra, Chill of Compliance's first
// +1: "Surveil 1. If you put a noncreature, nonland card into your
// graveyard this way, put that card into your hand."
//
// Surveil.Then is told which cards were put away only by what changed,
// so the graveyard is read before the prompt opens and again when the
// player has answered: every card that is new in it was put there by the
// surveil (nothing else moves a card into this graveyard while the
// prompt is open), and each noncreature, nonland one is returned to hand.
func SurveilKeepNoncreatureNonland(g *game.Game, item *game.StackItem) error {
	me := item.Controller
	p := g.PlayerByIDForEffect(me)
	if p == nil {
		return nil
	}
	// The cards already in the graveyard ride the tail (#4253 slice 4).
	tail := NewContext(g, item).ItemTail(surveilKeepNoncreatureNonlandTail)
	for _, c := range p.Graveyard.Cards {
		tail.Carry = append(tail.Carry, c.InstanceID)
	}
	g.SurveilKeyedForEffect(me, item.SourceCardID, 1, tail)
	return nil
}

// surveilKeepNoncreatureNonlandTail returns each noncreature, nonland card
// the surveil put into the graveyard (those not in Tail.Carry) to its
// owner's hand. An on-disk key.
var surveilKeepNoncreatureNonlandTail = CardTail("reality-fracture/surveil-keep-noncreature-nonland", func(ctx *Context, o game.TailOutcome) error {
	q := ctx.Game.PlayerByIDForEffect(o.Tail.Player)
	if q == nil {
		return nil
	}
	before := make(map[uuid.UUID]bool, len(o.Tail.Carry))
	for _, id := range o.Tail.Carry {
		before[id] = true
	}
	var back []uuid.UUID
	for _, c := range q.Graveyard.Cards {
		if !before[c.InstanceID] && !c.IsCreature() && !c.IsLand() {
			back = append(back, c.InstanceID)
		}
	}
	for _, id := range back {
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// --- fra-prepare-b -------------------------------------------------

// fraThresholdMet is threshold (ability word): seven or more cards in
// the controller's graveyard.
func FraThresholdMet(g *game.Game, controller uuid.UUID) bool {
	return B31GraveyardSize(g, controller) >= 7
}

// fraThresholdSelfPT is "Threshold — This creature gets +P/+T as long
// as there are seven or more cards in your graveyard": a layer 7c
// self-modifier read live on every recompute.
func FraThresholdSelfPT(power, toughness int) game.StaticAbility {
	return game.StaticAbility{
		Label:    "Gets " + SignedPT(power, toughness) + " while there are seven or more cards in your graveyard.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// fraThresholdSelfKeywords is "Threshold — This creature has <keywords>
// as long as there are seven or more cards in your graveyard".
func FraThresholdSelfKeywords(keywords ...string) game.StaticAbility {
	s := B16GrantKeywords(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
	}, keywords...)
	s.Label = "Has " + joinWords(keywords) + " while there are seven or more cards in your graveyard."
	return s
}

// fraBecomesPreparedAtUpkeep is "At the beginning of your upkeep, if
// this creature isn't prepared, it becomes prepared." The condition is
// an intervening if (CR 603.4): checked when the upkeep begins, so a
// creature that is already prepared never puts the ability on the
// stack, and BecomePrepared re-checks as it resolves.
func FraBecomesPreparedAtUpkeep(name string) game.TriggeredAbility {
	return On(game.EventBeginUpkeep,
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			return ByYou(ev, source, lki, g) && !g.IsPreparedForEffect(source.InstanceID)
		},
		name+" — becomes prepared",
		func(g *game.Game, item *game.StackItem) error {
			return BecomePrepared{Target: item.SourceCardID}.Apply(NewContext(g, item))
		})
}

// omitVariablesResolve is Omit Variables, the prepare spell of Paradox
// Shaper, Theorix Metamage and Void Extrapolator: "Mill three cards."
func OmitVariablesResolve(_ *game.StackItem, ctx *Context) error {
	return MillCards{N: 3}.Apply(ctx)
}

// peerReviewResolve is Peer Review, the prepare spell of Prudent
// Fateseer and Semester Foreseer: "Create a 2/2 colorless Wizard Soldier
// creature token named Cadet. Surveil 1." The surveil runs after the
// token is made, in printed order.
func PeerReviewResolve(_ *game.StackItem, ctx *Context) error {
	if err := (CreateToken{Template: TokenCard("2/2 colorless Wizard Soldier named Cadet"), N: 1}).Apply(ctx); err != nil {
		return err
	}
	return Surveil{Player: ctx.Controller(), N: 1}.Apply(ctx)
}

// viciousVerseResolve is Vicious Verse, the prepare spell of Stingerquill
// Voxmancer and Whiplash Wordsmith: "Vicious Verse deals 1 damage to
// target opponent."
func ViciousVerseResolve(item *game.StackItem, ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: 1}.Apply(ctx)
		}
	}
	return nil
}

// rfExileTargetThenRevealCreatureOrPlaneswalker is the shared body of
// Jace, Multiverse Architect's −3 and Identity Echo's ability:
//
//	"Exile [another] target creature or planeswalker you control. Reveal
//	 cards from the top of your library until you reveal a creature or
//	 planeswalker card. Put that card onto the battlefield and the rest
//	 on the bottom of your library in a random order."
//
// The reveal is the exile's continuation, not the next line: the exile
// opens the CR 614 window, and a commander's owner may be asked about
// the command zone first (CR 903.9). The reveal is not an "if you do" —
// it happens even if the exile was replaced.
func RfExileTargetThenRevealCreatureOrPlaneswalker(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return ExileTarget{
		Target:   id,
		ThenTail: ctx.ItemTail(realityFractureHelpersExiled),
	}.Apply(ctx)
}

// rfPutCardFromHandOnBottom is "put a card from your hand on the bottom
// of your library": the controller picks one card (the whole hand is the
// pick when it holds one card; an empty hand is not asked), and it is
// tucked on the bottom.
func RfPutCardFromHandOnBottom(ctx *Context, question string) error {
	player := ctx.Controller()
	hand := AllHandCardIDs(ctx.Game, player)
	if len(hand) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   ctx.Source(),
		Question: question,
		Cards:    hand,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneHand,
		ThenKey:  rfHandCardOnBottom,
	})
	return nil
}

// rfHandCardOnBottom is the card chosen from the hand tucked on the bottom
// of the library, keyed (#4253).
var rfHandCardOnBottom = game.RegisterChooseCardsThen("choose-cards/reality-fracture-hand-card-on-bottom", func(g *game.Game, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{ToBottom: true}, game.KeyedTail{}); err != nil {
			return err
		}
	}
	return nil
})

// rfRemoveUpToCounters is "remove up to N counters from <permanent>":
// the chooser removes them one at a time, naming the kind each time,
// and may stop early. One option-pick per counter, so a permanent with
// several kinds (a planeswalker with a stun counter) is the chooser's
// call, as the rules make it. A permanent that has left the battlefield,
// or has no counters left, ends the run.
func RfRemoveUpToCounters(g *game.Game, chooser, source, target uuid.UUID, n int, question string) error {
	if n <= 0 {
		return nil
	}
	if _, ok := g.PermanentRefForEffect(target); !ok {
		return nil
	}
	c, ok := g.LookupCardForEffect(target)
	if !ok {
		return nil
	}
	var kinds []string
	for kind, count := range c.Counters {
		if count > 0 {
			kinds = append(kinds, kind)
		}
	}
	if len(kinds) == 0 {
		return nil
	}
	sort.Strings(kinds)
	options := []game.ChoiceOption{{Label: "Stop removing counters"}}
	for _, kind := range kinds {
		options = append(options, game.ChoiceOption{Label: fmt.Sprintf("Remove a %s counter", kind)})
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Options:  options,
		ThenKey:  rfRemovedCounter,
		Carry:    []uuid.UUID{target},
		// The question, then the kinds offered after the first option, in
		// the order they were listed; how many more may be removed.
		Words: append([]string{question}, kinds...),
		Nums:  []int{n},
	})
	return nil
}

// rfRemovedCounter is the answer to "remove a counter (up to N)", keyed
// (#4253): the permanent is the prompt's carry, the question and the kinds
// offered its words, and how many may still be removed its number. An
// on-disk key: never renamed, never reused. Registered in init because the
// walk asks again from inside it.
var rfRemovedCounter game.OptionPickThen

func init() {
	rfRemovedCounter = game.RegisterOptionPickThen("option-pick/reality-fracture-remove-up-to-counters", func(g *game.Game, r game.OptionPicked) error {
		if len(r.Carry) == 0 || len(r.Nums) == 0 || len(r.Words) == 0 {
			return nil
		}
		target, n, question, kinds := r.Carry[0], r.Nums[0], r.Words[0], r.Words[1:]
		if r.Index <= 0 || r.Index > len(kinds) {
			return nil
		}
		if err := g.AddCounterForEffect(target, kinds[r.Index-1], -1); err != nil {
			return err
		}
		return RfRemoveUpToCounters(g, r.Chooser, r.Source, target, n-1, question)
	})
}

// rfOpponentCreatureWouldDie is the AppliesTo of "if a creature an
// opponent controls would die": a battlefield-to-graveyard move of a
// creature whose controller is not the source's controller.
func RfOpponentCreatureWouldDie(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if ev.Kind != game.RepEventMove || ev.OldZone != game.ZoneBattlefield || ev.NewZone != game.ZoneGraveyard {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && g.IsOpponent(src.Controller, c.Controller)
}

// opponentNontokenCreatureWouldDie is rfOpponentCreatureWouldDie narrowed
// to nontoken creatures: "if a nontoken creature an opponent controls
// would die" (The Darkness Crystal, Kalitas, Traitor of Ghet).
func OpponentNontokenCreatureWouldDie(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if !RfOpponentCreatureWouldDie(ev, g, src) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && !c.IsToken()
}

// rfDamageFirstLegalTarget is "it deals N damage to target …" as an
// activated ability's whole body: the still-legal first target takes the
// damage from the ability's source, and a target that left in response
// takes nothing.
func RfDamageFirstLegalTarget(amount int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		legal := ctx.LegalTargets()
		if len(legal) == 0 {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: legal[0].ID, Amount: amount}.Apply(ctx)
	}
}

// realityFractureHelpersExiled is the clause after the exile (#4253 slice 9).
var realityFractureHelpersExiled = CardTail("reality-fracture-helpers/after-exile", func(ctx *Context, o game.TailOutcome) error {
	next := ctx

	return RevealUntilThenPutOntoBattlefield{
		Match:  func(c game.Card) bool { return c.IsCreature() || c.IsPlaneswalker() },
		Reason: "revealed until a creature or planeswalker card",
	}.Apply(next)
})
