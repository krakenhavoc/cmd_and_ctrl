package game

import (
	"github.com/google/uuid"
)

// rule_statics_footprint.go — "players can't gain life" and "you have
// hexproof", read past by the trigger-order check (#8440).
//
// Both are rules other items resolve under, so a permanent with one made the
// whole board opaque. But a rule that holds for the whole batch does the same
// to every item wherever it sits: a gain that can't happen happens in no
// order, and a player who can't be targeted is an illegal target in every
// order. The order can show only if the rule starts or stops partway through.
// So the board check reads past the two slots (readsPastRuleStatics), and
// ruleStaticConflictLocked asks when something in the batch could change that.
//
// Nothing a described step puts onto the battlefield can bring a new such
// rule: tokens, token copies, returned cards and lands from a hand are each
// refused if their definition bears a rule, and a manifested card is face
// down. Every other slot of the permanent is still held to defBearsRules, and
// so is a stored "can't gain life this turn" record.

// readsPastRuleStatics is d without the slots this file reads: CantGainLife,
// and a PlayerKeywords that is hexproof and nothing else. A player's shroud or
// protection, and a hexproof with a condition (PlayerKeywordsIf), stay. The
// two rules are read off different places: hexproof off a permanent or a
// face-up scheme (playerAbilityTokensLocked), "can't gain life" off a
// permanent alone. An ongoing scheme stays until it is abandoned, which no
// described step does; another goes at a state-based check (CR 704.6e).
func readsPastRuleStatics(d *CardDef, c *Card, z *Zone) *CardDef {
	battlefield := z != nil && z.Kind == ZoneBattlefield
	gain := battlefield && len(d.CantGainLife) > 0
	hexproof := onlyHexproof(d.PlayerKeywords) && (battlefield || IsOngoingScheme(*c))
	if !gain && !hexproof {
		return d
	}
	rest := *d
	if gain {
		rest.CantGainLife = nil
	}
	if hexproof {
		rest.PlayerKeywords = nil
	}
	return &rest
}

func onlyHexproof(tokens []string) bool {
	for _, k := range tokens {
		if k != KeywordHexproof {
			return false
		}
	}
	return len(tokens) > 0
}

// ruleStaticConflictLocked names a permanent or scheme whose "can't gain
// life" or player hexproof could start or stop partway through the batch.
//
// An item that changes the permanent itself always asks. The ways a rule can
// change with no item naming its source matter only while an item in the batch
// reads the rule: one that gains life, or one that targets a player.
//
// accs are the items of the batch and those it would cause. Caller must hold
// g.mu in write mode.
func (g *Game) ruleStaticConflictLocked(accs []triggerAccess, eliminable map[uuid.UUID]bool) (card string, may bool) {
	gains, targets := false, false
	for i := range accs {
		for _, dir := range accs[i].life {
			gains = gains || dir&lifeUp != 0
		}
		targets = targets || len(accs[i].playerReads) > 0
	}
	var statics []sourcedStatic
	gathered := false
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			// By its own text, not only by what it has now: a source that has
			// lost its abilities can get them back.
			gain, hexproof := ruleStaticsOf(c)
			if !gain && !hexproof {
				continue
			}
			for j := range accs {
				if accs[j].writes[c.InstanceID] {
					return whyCardName(*c), true
				}
			}
			if !(gain && gains) && !(hexproof && targets) {
				continue
			}
			if !gathered {
				statics, gathered = g.staticsForRuleSourcesLocked(), true
			}
			if g.ruleSourceMayChangeLocked(c, accs, eliminable, statics) {
				return whyCardName(*c), true
			}
		}
	}
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil || !targets || !eliminable[p.ID] {
			continue
		}
		// A scheme leaves only with its player.
		for i := range p.Emblems.Cards {
			c := &p.Emblems.Cards[i]
			if _, hexproof := ruleStaticsOf(c); hexproof {
				return whyCardName(*c), true
			}
		}
	}
	return "", false
}

// ruleStaticsOf reports which of the two rules c has, now or by its own text.
func ruleStaticsOf(c *Card) (gain, hexproof bool) {
	for _, key := range []string{catalogAbilityKeyOf(c), catalogKeyOf(c)} {
		if d := catalogDef(key); d != nil {
			gain = gain || len(d.CantGainLife) > 0
			hexproof = hexproof || len(d.PlayerKeywords) > 0
		}
	}
	return gain, hexproof
}

// sourcedStatic is a static ability in play and the object it is on.
type sourcedStatic struct {
	StaticAbility
	source uuid.UUID
}

// staticsForRuleSourcesLocked is every static ability in play, from every
// zone the layer pass gathers from, without the stored continuing effects of
// resolved spells and abilities. Those are fixed (CR 611.2c), and one that
// can end by itself is durationMayEndLocked's.
//
// Caller must hold g.mu in write mode.
func (g *Game) staticsForRuleSourcesLocked() []sourcedStatic {
	var out []sourcedStatic
	for _, e := range g.activeStaticAbilitiesLocked()[len(g.scopedContinuousEffectsLocked()):] {
		switch se := e.(type) {
		case staticContinuousEffect:
			st := sourcedStatic{StaticAbility: se.ability}
			if se.source != nil {
				st.source = se.source.InstanceID
			}
			out = append(out, st)
		case sharedBonusEffect:
			// An Equipment's bonus lent past its host: undeclared.
			out = append(out, sourcedStatic{StaticAbility: StaticAbility{Layer: Layer7PT}})
		}
		// The rest are a permanent's own counters, stickers and
		// designations, which change only when it is written.
	}
	return out
}

// ruleSourceMayChangeLocked reports whether the batch could take permanent c
// off the battlefield, change who controls it, or take or give back its
// abilities, by a way no item names as a write of c:
//
//   - its owner or controller leaves the game, or the player it enchants;
//   - a static that sets control, copiable values, text or types, or takes
//     abilities away, starts or stops reaching it;
//   - a static that sets power or toughness changes and it dies (CR 704.5f,
//     704.5g), or one that keeps it alive with lethal damage marked goes;
//   - something is attached to it, or it is attached to a permanent;
//   - an effect on it lasts "for as long as" something;
//   - a newer world permanent enters (CR 704.5k).
//
// The legend rule needs no line. Another of its name would have its text, and
// no step puts one onto the battlefield.
//
// Which statics reach c now is not asked: an item could change that too.
// Caller must hold g.mu in write mode.
func (g *Game) ruleSourceMayChangeLocked(c *Card, accs []triggerAccess, eliminable map[uuid.UUID]bool, statics []sourcedStatic) bool {
	if eliminable[c.Owner] || eliminable[c.Controller] || eliminable[c.AttachedTo.ID] {
		return true
	}
	// What the batch changes that a static may read. A player who leaves
	// takes their permanents along, which changes the board.
	board, life, cards := len(eliminable) > 0, false, false
	emits := map[EventKind]bool{}
	for i := range accs {
		a := &accs[i]
		if a.emits[EventETB] && (len(a.entries) == 0 || c.HasSupertype("world")) {
			return true
		}
		board = board || a.rules || a.pumpRules || (a.writesAnything() && !a.writesOnlyLifeAndDraws())
		life = life || len(a.life) > 0
		cards = cards || len(a.cards) > 0
		for k := range a.emits {
			emits[k] = true
		}
	}
	if board {
		if c.AttachedTo.ID != uuid.Nil && c.AttachedTo.Kind != TargetPlayer {
			return true
		}
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].AttachedTo.ID == c.InstanceID {
				return true
			}
		}
		if g.durationMayEndLocked(c.InstanceID) {
			return true
		}
	}
	// It dies only while it is a creature. A static that could make it one
	// is caught by its layer.
	creature := c.IsCreature() || typeLineHas(c.TypeLine, "creature")
	// The least toughness the declared anthems could leave it with.
	floor := c.CurrentToughness()
	for i := range statics {
		if am := statics[i].Anthem; am != nil {
			floor -= max(am.Toughness, 0)
		}
	}
	sturdy := c.ToughnessIsKnown() && floor > c.DamageMarked
	if creature && board && (!c.ToughnessIsKnown() || c.CurrentToughness() <= c.DamageMarked) {
		return true
	}
	for i := range statics {
		st := &statics[i]
		if !staticReachesRuleSource(st, c.InstanceID, creature, sturdy) {
			continue
		}
		if board || (life && st.DependsOnLifeTotal) || st.DependsOnManaPool ||
			(cards && (st.DependsOnHandSize || st.DependsOnLibraryTop || st.DependsOnLibrarySize)) {
			return true
		}
		for _, k := range st.DependsOnEvents {
			if emits[k] {
				return true
			}
		}
	}
	return false
}

// staticReachesRuleSource reports whether a static ability on the board could
// end or restore the rule of permanent id by what it does: creature is whether
// that permanent can be one, and sturdy whether losing every declared anthem
// would leave it alive. One that says it applies to nothing but its own source
// reaches no other permanent.
func staticReachesRuleSource(st *sourcedStatic, id uuid.UUID, creature, sturdy bool) bool {
	if (st.SelfOnly || st.GraveyardCDA || st.GrowsWithGraveyards || st.WhileOwnCounter != "") && st.source != id {
		return false
	}
	if st.RemovesAbilities {
		return true
	}
	switch st.Layer {
	case Layer1Copy, Layer2Control, Layer3Text:
		return true
	case Layer4Type:
		return !st.SubtypesOnly && !st.SelfOnly
	case Layer7PT:
		// FixedPT reaches only what its source is attached to, which the
		// caller asks about.
		return creature && !st.FixedPT && !(sturdy && st.Anthem != nil && st.Anthem.Toughness >= 0)
	}
	return false
}

// durationMayEndLocked reports a stored continuing effect on the permanent id
// that ends when something stops being true ("for as long as you control
// Sower of Temptation", CR 611.2b) rather than with a turn or never.
//
// Caller must hold g.mu.
func (g *Game) durationMayEndLocked(id uuid.UUID) bool {
	for i := range g.ScopedEffects {
		se := &g.ScopedEffects[i]
		switch se.Duration.Kind {
		case UntilEndOfTurn, UntilYourNextTurn, Indefinite:
			continue
		}
		for _, a := range se.Affected {
			if a.ID == id {
				return true
			}
		}
	}
	return false
}
