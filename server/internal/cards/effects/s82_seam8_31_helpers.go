package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_31_helpers.go — shared pieces of the S8-31 one-offs (costs and
// special actions, #6479).

// Seam831CounterOnCreatureThatDealtYouDamage is "Whenever a creature deals
// damage to you, put a <kind> counter on it." (Snow Mercy's globe counter),
// pinned to the object that dealt the damage (CR 400.7): a creature that has
// since left or come back gets no counter.
func Seam831CounterOnCreatureThatDealtYouDamage(label, kind string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventDealDamage},
		AppliesTo: OldD039CreatureDealtDamageToYou,
		Key:       label,
		Build:     BuildPinnedToEventSource(label),
		Effect: func(g *game.Game, item *game.StackItem) error {
			ref := item.Params.Object
			if ref.ID == uuid.Nil {
				return nil
			}
			c, ok := BattlefieldCardForEffect(g, ref.ID)
			if !ok || c.ObjectEpoch != ref.Epoch {
				return nil
			}
			return AddCounter{Target: ref.ID, Kind: kind, N: 1}.Apply(NewContext(g, item))
		},
	}
}

// Seam831TapAllCreaturesWithCounter taps every creature with a counter of
// the given kind on it, any controller's.
func Seam831TapAllCreaturesWithCounter(kind string) func(*game.Game, *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var ids []uuid.UUID
		for _, c := range MatchingBattlefield(ctx, Creature()) {
			if c.Counters[kind] > 0 {
				ids = append(ids, c.InstanceID)
			}
		}
		return TapEach(ctx, ids)
	}
}

// Seam831HasAffinity is "with affinity": the card has an affinity ability
// (CR 702.41a), which the catalog declares as a self cost modifier built by
// AffinityFor, so its label is the printed "Affinity for …" line. A
// perpetual grant of one counts (SelfCostModifiersFor reads both), and a
// permanent that has lost all its abilities, or a face-down one (no
// catalog key, CR 708.2a), has none. Sojourner's Enforcermite's "Affinity
// for Affinity" and its affinitycycling search read it.
func Seam831HasAffinity(c game.Card) bool {
	if c.HasLostAllAbilities() {
		return false
	}
	for _, m := range game.SelfCostModifiersFor(c) {
		if strings.HasPrefix(m.Label, "Affinity for ") {
			return true
		}
	}
	return false
}

// Seam831WithAffinity is Seam831HasAffinity as a CardPredicate.
func Seam831WithAffinity() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return Seam831HasAffinity(c) }
}

// Seam831Motivate is "Motivate <cost> (This creature can't attack or
// block unless you have paid its motivate cost once. Motivate only as a
// sorcery.)" (Lazier Goblin, S8-31, #6479). Motivate is a keyword with a
// cost and "only as a sorcery", so, like equip and level up, it is an
// activated ability (CR 602.1) that does nothing as it resolves: what
// counts is that its cost was paid, which the activation record
// (ActivationTally.ByActivator) keeps for this object and this player from
// the moment the cost is paid, whether or not the ability then resolves.
// The restriction is the activating player's: a new controller has not
// paid. It returns the ability, the attack restriction and the block rule.
func Seam831Motivate(cost string) (ActivatedAbility, game.StaticAbility, game.BlockRule) {
	label := "Motivate " + cost
	ab := ActivatedAbility{
		Label:        label,
		Cost:         ManaCost(cost),
		SorcerySpeed: true,
		Effect:       func(*game.Game, *game.StackItem) error { return nil },
	}
	attack := selfAttackTargetRestriction(game.AttackTargetRestriction{ControllerMustHaveActivated: label})
	self := OnSelf()
	block := game.BlockRule{
		Reason: game.BlockReasonCantBlockAttacker,
		Label:  "it can't block unless you have paid its motivate cost once",
		Pair: func(g *game.Game, _, blocker, source *game.Card) bool {
			return self(g, blocker, source) && !g.PlayerActivatedThisGame(blocker.Controller, blocker.InstanceID, label)
		},
	}
	return ab, attack, block
}
