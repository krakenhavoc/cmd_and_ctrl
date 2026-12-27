package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// energy_resolution.go — ADR 0129 §3: the shared lines of the cards that
// pay energy as an ability resolves. Append-only: add a builder, never
// change what one means. The primitives are in energy_payment.go.

// energyPaid registers the paid half of a "you may pay N {E}. If you do,
// <then>" under `key` (#4289): `then` runs against a copy of the asking
// item rebuilt from data the prompt carries, once the energy has really
// been paid. Call it once, from a package-level var, and hand the handle to
// whenThisAttacksMayPayEnergy / mayPayEnergyThen / MayPayEnergy.Then.
// Cards whose paid half is the same sentence share one key (the Thriving
// cycle's counter, the Aether Chasers' Servo), the way mayPayDrawACard
// does. The key is an on-disk identity: never renamed, never reused.
func EnergyPaid(key string, then Effect) game.PayUnlessElse {
	return PayUnlessBranches(key, func(ctx *Context, _ game.PayUnlessAnswer) error {
		return then(ctx.Game, ctx.Item)
	}, nil)
}

// energyPaidSteps is what each EnergyPaidSteps branch does, by its key, for
// MayPayEnergy's footprint. Written only as package-level vars initialise.
var energyPaidSteps = map[string][]Applier{}

// EnergyPaidSteps is EnergyPaid for a "<then>" written as primitives: the
// branch runs them in order, and MayPayEnergy declares their footprints to
// the trigger-order check (#8489). `key` is EnergyPaid's: an on-disk
// identity, so moving a branch from one to the other keeps it.
func EnergyPaidSteps(key string, steps ...Applier) game.PayUnlessElse {
	h := EnergyPaid(key, Do(steps...))
	energyPaidSteps[key] = steps
	return h
}

// Footprint: the payment, and what its paid half does when that half was
// written with EnergyPaidSteps and each step declares itself. A payment by
// anyone but the item's controller, or one that carries data, is
// undescribed.
func (p MayPayEnergy) Footprint() (game.FootprintStep, bool) {
	steps, ok := energyPaidSteps[p.Then.Key()]
	if !ok || p.Chooser != uuid.Nil || len(p.Carry) > 0 || p.N <= 0 {
		return game.FootprintStep{}, false
	}
	out := game.FootprintStep{Kind: game.FootprintPayEnergy, N: p.N}
	for _, s := range steps {
		more, ok := StepFootprints(s)
		if !ok {
			return game.FootprintStep{}, false
		}
		out.Paid = append(out.Paid, more...)
	}
	return out, true
}

// TapChosenTarget is "tap [up to one] target <permanent>": the item's
// first card target, if it was given one and it is still on the
// battlefield. The row needs a declared target clause to choose it from.
type TapChosenTarget struct{}

func (TapChosenTarget) Apply(ctx *Context) error {
	if ctx.Item == nil || len(ctx.Item.Targets) == 0 || ctx.Item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return TapTarget{Target: ctx.Item.Targets[0].ID}.Apply(ctx)
}

func (TapChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapTargets}, true
}

// energyDeclined is energyPaid's mirror, for "<then> unless you pay N
// {E}": `then` runs when the energy was not paid.
func EnergyDeclined(key string, then Effect) game.PayUnlessElse {
	return PayUnlessBranches(key, nil, func(ctx *Context, _ game.PayUnlessAnswer) error {
		return then(ctx.Game, ctx.Item)
	})
}

// The paid halves several cards share (#4289), one key each.
var (
	// energyPlusOneCounterOnThis is the Thriving cycle's and Scrapper
	// Champion's "put a +1/+1 counter on it".
	EnergyPlusOneCounterOnThis = EnergyPaidSteps("pay-unless/energy-plus-one-counter-on-this", CounterOnThis{Kind: game.CounterPlusOne, N: 1})
	// energyCreateServo is the Aether Chaser cycle's "create a 1/1
	// colorless Servo artifact creature token".
	EnergyCreateServo = EnergyPaidSteps("pay-unless/energy-create-servo", CreateToken{Template: TokenCard("1/1 colorless Servo artifact"), N: 1})
)

// whenThisAttacksMayPayEnergy is "Whenever this creature attacks, you
// may pay N {E}. If you do, <then>." — the Thriving cycle, the Aether
// Chaser cycle, Riparian Tiger. `what` finishes the question: "pay {E}{E}
// to <what>?". The prompt holds the declare attackers step, so what is
// bought lands before blockers and damage. `then` is registered
// (energyPaid), so the prompt is a restore point.
func WhenThisAttacksMayPayEnergy(name string, n int, what string, then game.PayUnlessElse) game.TriggeredAbility {
	return WheneverThisAttacks(name+" — you may pay "+EnergySymbols(n), MayPayEnergyThen(name, n, what, then))
}

// mayPayEnergyThen is the body of "you may pay N {E}. If you do, <then>"
// as a trigger's effect, for any trigger condition. It is a Do, so the row
// declares its footprint when `then` was written with EnergyPaidSteps.
func MayPayEnergyThen(name string, n int, what string, then game.PayUnlessElse) Effect {
	return Do(MayPayEnergy{
		N:        n,
		Question: name + " — pay " + EnergySymbols(n) + " to " + what + "?",
		Then:     then,
	})
}

// thisStillHere runs `then` only while the source is the same permanent
// that triggered (CR 400.7): "put a +1/+1 counter on it" means the
// creature that attacked, not a new object with its name.
func ThisStillHere(then Effect) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		return then(g, item)
	}
}

// energySacrificeThis is the decline of "sacrifice this permanent unless
// you pay N {E}", shared by Lathnu Hellion, Liberty Prime and Static Prison
// (#4289): the permanent that triggered, not a new object (CR 400.7).
var EnergySacrificeThis = PayUnlessBranches("pay-unless/energy-sacrifice-this", nil,
	func(ctx *Context, _ game.PayUnlessAnswer) error { return SacrificeThisIfStillHere(ctx) })

// sacrificeThisUnlessYouPayEnergy is "sacrifice this permanent unless
// you pay N {E}" (CR 118.12a) as a trigger's effect. Declining, or being
// short, sacrifices it — the permanent that triggered, not a new object
// (CR 400.7).
func SacrificeThisUnlessYouPayEnergy(name, permanent string, n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return PayEnergyUnless{
			N:        n,
			Question: name + " — pay " + EnergySymbols(n) + ", or sacrifice " + permanent + "?",
			Else:     EnergySacrificeThis,
		}.Apply(NewContext(g, item))
	}
}

// lethalDamageGoal is a PayEnergyAmount.Goal for "deals that much damage
// to that permanent": the damage that destroys the spell's first target —
// a creature's toughness less the damage already marked on it, a
// planeswalker's loyalty (CR 120.3c). Zero names no goal.
func LethalDamageGoal(ctx *Context) int {
	if ctx.Item == nil || len(ctx.Item.Targets) == 0 {
		return 0
	}
	c, ok := ctx.Game.LookupCardForEffect(ctx.Item.Targets[0].ID)
	if !ok {
		return 0
	}
	if !c.IsCreature() {
		return c.Counters[game.CounterLoyalty]
	}
	lethal := c.CurrentToughness() - c.DamageMarked
	if lethal < 0 {
		return 0
	}
	return lethal
}

// getEnergyThenPayAnyAmountToDamageTarget is Harnessed Lightning's and
// Galvanic Discharge's sentence: "Choose target <permanent>. You get N
// {E}, then you may pay any amount of {E}. <This> deals that much damage
// to that <permanent>."
func GetEnergyThenPayAnyAmountToDamageTarget(name string, n int) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		if len(item.Targets) == 0 {
			return nil
		}
		if err := (GetEnergy{N: n}).Apply(ctx); err != nil {
			return err
		}
		return PayEnergyAmount{
			Question: name + " — pay any amount of {E} for that much damage",
			Unit:     game.PayAmountDamage,
			Goal:     LethalDamageGoal,
			Then:     DealThatMuchDamageToTheTarget,
		}.Apply(ctx)
	}
}

// dealThatMuchDamageToTheTarget is "<this> deals that much damage to that
// <permanent>" (#4294): the amount paid, dealt to the first target of the
// item that asked. One key for every card that says it.
var DealThatMuchDamageToTheTarget = NumberThen("number/deal-that-much-damage-to-the-target",
	func(ctx *Context, r game.NumberAnswer) error {
		if r.Number <= 0 || ctx.Item == nil || len(ctx.Item.Targets) == 0 {
			return nil
		}
		return DealDamage{Source: ctx.Source(), Target: ctx.Item.Targets[0].ID, Amount: r.Number}.Apply(ctx)
	})

// voltaicBrawlerPump is Voltaic Brawler's "it gets +1/+1 and gains
// trample until end of turn": two until-end-of-turn effects on the same
// creature, each refusing a new object (CR 400.7).
func VoltaicBrawlerPump(g *game.Game, item *game.StackItem) error {
	if err := ThisGetsUntilEndOfTurn(1, 1, "Voltaic Brawler — +1/+1 until end of turn")(g, item); err != nil {
		return err
	}
	return ThisGainsKeywordUntilEndOfTurn("trample", "Voltaic Brawler — trample until end of turn")(g, item)
}

// anotherAttackerMayPayEnergy is "Whenever this creature attacks, you
// may pay {E}. If you do, another target attacking creature <then>"
// (Consul's Shieldguard, Eddytrail Hawk, Smelted Chargebug). The target
// is chosen as the trigger goes on the stack (CR 603.3d); the payment is
// made as it resolves.
func AnotherAttackerMayPayEnergy(name, what string, then game.PayUnlessElse) game.TriggeredAbility {
	t := WhenThisAttacksMayPayEnergy(name, 1, what, then)
	t.Targets = Another(TargetCreature("another target attacking creature", AttackingCreature()))
	return t
}

// firstTargetGainsUntilEndOfTurn is "<the target> gets +p/+0 and gains
// <keywords> until end of turn", pinned to the trigger's first target.
// Either half may be empty.
func FirstTargetGainsUntilEndOfTurn(power int, label string, keywords ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
			return nil
		}
		ctx := NewContext(g, item)
		target := item.Targets[0].ID
		if err := (BoostUntilEOT{Target: target, Power: power, Label: label}).Apply(ctx); err != nil {
			return err
		}
		return GrantKeywordUntilEOT{Target: target, Keywords: keywords, Label: label}.Apply(ctx)
	}
}

// firstTargetManaValue is the mana value of the resolving item's first
// target, wherever it is, for "an amount of {E} equal to that
// permanent's mana value". A target gone or unreadable is 0.
func FirstTargetManaValue(g *game.Game, item *game.StackItem) int {
	if item == nil || len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return 0
	}
	c, ok := g.LookupCardForEffect(item.Targets[0].ID)
	if !ok {
		return 0
	}
	mv, ok := g.ManaValueForEffect(c)
	if !ok {
		return 0
	}
	return mv
}

// powerThatSavesMostOfYours is Localized Destruction's Goal: the power,
// 1 or more and within the controller's energy, shared by the most
// creatures they control (the greater power on a tie). Zero when none.
func PowerThatSavesMostOfYours(ctx *Context) int {
	energy := game.PlayerEnergy(ctx.Game.PlayerByIDForEffect(ctx.Controller()))
	counts := map[int]int{}
	for _, c := range ctx.Game.Battlefield.Cards {
		if c.Controller == ctx.Controller() && c.IsCreature() {
			if p := c.CurrentPower(); p >= 1 && p <= energy {
				counts[p]++
			}
		}
	}
	best, bestN := 0, 0
	for p, n := range counts {
		if n > bestN || (n == bestN && p > best) {
			best, bestN = p, n
		}
	}
	return best
}

// largestOpposingManaValue is Wrath of the Skies' Goal: the largest mana
// value among the artifacts, creatures and enchantments the controller's
// opponents control, capped by the controller's energy. Zero when none.
func LargestOpposingManaValue(ctx *Context) int {
	energy := game.PlayerEnergy(ctx.Game.PlayerByIDForEffect(ctx.Controller()))
	best := 0
	for _, c := range ctx.Game.Battlefield.Cards {
		if !ctx.Game.IsOpponent(ctx.Controller(), c.Controller) || !(c.IsArtifact() || c.IsCreature() || c.IsEnchantment()) {
			continue
		}
		if mv, ok := ctx.Game.ManaValueForEffect(c); ok && mv > best && mv <= energy {
			best = mv
		}
	}
	return best
}

// putChosenCounterOn is "put your choice of a <kind>, <kind> or <kind>
// counter on <permanent>": an option pick, then one counter of the
// chosen kind, placed by `by`, on `target` if it is still on the
// battlefield. The answer is a registered continuation (#4253), so the
// pick is a restore point: the permanent and the placer ride the prompt
// as its carry, and the kind is read off the option that was chosen.
func PutChosenCounterOn(ctx *Context, by, target uuid.UUID, question string, kinds []string) error {
	// #8336: when every kind is a keyword counter (CR 122.1b), each
	// option says which keyword it puts on the permanent, as The Night of
	// the Doctor's do (#7834), so a bot can price it. A mix with a
	// +1/+1 counter says nothing, since only the keywords would be priced.
	keywords := len(kinds) > 0
	for _, kind := range kinds {
		keywords = keywords && game.IsKeywordCounter(kind)
	}
	options := make([]game.ChoiceOption, len(kinds))
	for i, kind := range kinds {
		options[i] = game.ChoiceOption{Label: CounterOptionLabel(kind)}
		if keywords {
			options[i].Grants, options[i].GrantsTo, options[i].GrantsStays = kind, []uuid.UUID{target}, true
		}
	}
	return PickOption{
		Question: question,
		Options:  options,
		ThenKey:  EnergyChosenCounter,
		Carry:    []uuid.UUID{target, by},
	}.Apply(ctx)
}

// energyChosenCounter is the chosen counter placed, shared by every card
// that says "your choice of a <kind>, <kind> or <kind> counter" (#4253).
// Carry is the permanent, then the player who places the counter.
var EnergyChosenCounter = OptionPickThen("option-pick/energy-chosen-counter", func(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) < 2 {
		return nil
	}
	target, by := r.Carry[0], r.Carry[1]
	kind := CounterKindOfOptionLabel(r.Option.Label)
	if kind == "" || !OnBattlefield(ctx.Game, target) {
		return nil
	}
	return ctx.Game.AddCounterByForEffect(by, target, kind, 1)
})

// counterOptionLabel is the option that offers a counter of `kind`;
// counterKindOfOptionLabel reads the kind back off the chosen option.
func CounterOptionLabel(kind string) string { return "A " + kind + " counter" }

func CounterKindOfOptionLabel(label string) string {
	return strings.TrimSuffix(strings.TrimPrefix(label, "A "), " counter")
}

// destroyPayloadPermanents destroys each permanent a reflexive trigger
// carries in its payload — "when you do, destroy that permanent" — that
// is still on the battlefield.
func destroyPayloadPermanents(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, id := range ctx.PayloadCards() {
		if !OnBattlefield(g, id) {
			continue
		}
		if err := (DestroyTarget{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// upToOne turns a per-trigger target clause into its "up to one" form:
// choosing no target is legal.
func UpToOne(clause func(game.TriggerContext, *game.Card, *game.Game) *game.TargetSpec) func(game.TriggerContext, *game.Card, *game.Game) *game.TargetSpec {
	return func(tc game.TriggerContext, source *game.Card, g *game.Game) *game.TargetSpec {
		spec := clause(tc, source, g)
		if spec != nil {
			spec.Min = 0
			spec.Label = "up to one " + spec.Label
		}
		return spec
	}
}
