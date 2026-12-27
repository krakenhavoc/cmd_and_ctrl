package game

import "github.com/google/uuid"

// commander_followups.go — S82 GAP8 seam S8-15 (#6479): command-zone
// follow-ups to the commander-rule variants of S7-22
// (commander_variants.go), built as each card says (owner answer Q7 (a),
// s82/GAP7PLAN.md).
//
//	903.8  A player may cast a commander they own from the command zone.
//	       A commander cast from the command zone costs an additional {2}
//	       for each previous time the player casting it has cast it from
//	       the command zone that game. This additional cost is informally
//	       known as the "commander tax."
//	903.10a A player who's been dealt 21 or more combat damage by the
//	       same commander over the course of the game loses the game.
//
// Everything here is DATA the engine already carries or a catalog field
// read through a package-level hook (as CommanderTaxInLife is): nothing
// new is reachable from Game, so the closure census does not move, and
// the snapshot gains no field.
//
//   - "Fixed commander ninjutsu ... (It's like commander ninjutsu, but
//     the commander tax applies.)" (The Multifaceted Phyrexian) is
//     ActivatedAbilityShape.CommanderTax: activated from the command
//     zone, the ability is priced with the tax its activator would owe
//     to cast the card from there (abilityCommanderTaxLocked), and the
//     activation is counted with the casts (noteCommanderTaxPaidLocked),
//     so the next cast or activation from the command zone owes {2} more.
//     Counting it is what makes the tax "apply" to a card that never
//     needs to be cast: without it the ninjutsu would stay free forever.
//   - "Commander Suspend N — cost (You can suspend this from your hand or
//     the command zone. If it's your commander, command tax applies to
//     the suspend.)" (Groaaaaag, Hungry Monster) is SpecialAction.
//     CommanderTax on a suspend offer: the card offers suspend in the
//     command zone too (commanderSuspendZone), priced and counted the
//     same way.
//   - "If an opponent would be dealt commander damage, they receive
//     triple that amount of commander damage instead." (Triple Threat) is
//     CardDef.OpponentCommanderDamageMultiplier, read where the CR
//     903.10a tally is written (commanderDamageTallyLocked). The damage
//     itself is unchanged.

// abilityCommanderTaxLocked is the generic mana the commander tax adds to
// one activation of `ab` on `source` from `zone` by `activator`: {2} for
// each previous time `activator` has cast the card from the command zone
// (CR 903.8), counting earlier taxed activations. Zero unless the
// ability says the tax applies, it is activated from the command zone and
// the card is a commander.
//
// Caller must hold g.mu.
func (g *Game) abilityCommanderTaxLocked(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape) int {
	if !ab.CommanderTax || zone != ZoneCommand || !source.IsCommander {
		return 0
	}
	generic, _ := commanderTaxLocked(g.playerByIDLocked(activator), source, "command")
	return generic
}

// specialActionCommanderTaxLocked is abilityCommanderTaxLocked for a
// special action taken from the command zone (Commander Suspend).
//
// Caller must hold g.mu.
func (g *Game) specialActionCommanderTaxLocked(actor uuid.UUID, card Card, sa SpecialAction) int {
	if !sa.CommanderTax || sa.Zone != ZoneCommand || !card.IsCommander {
		return 0
	}
	generic, _ := commanderTaxLocked(g.playerByIDLocked(actor), card, "command")
	return generic
}

// noteCommanderTaxPaidLocked counts one taxed use of the commander
// `cardID` from the command zone by `player`, as a cast from there is
// counted (mutations.go): the next one owes {2} more.
//
// Caller must hold g.mu (write).
func (g *Game) noteCommanderTaxPaidLocked(player, cardID uuid.UUID) {
	p := g.playerByIDLocked(player)
	if p == nil {
		return
	}
	if c := g.findCardByIDLocked(cardID); c == nil || !c.IsCommander {
		return
	}
	if p.CommanderCasts == nil {
		p.CommanderCasts = make(map[uuid.UUID]int)
	}
	p.CommanderCasts[cardID]++
	g.layerVersion.Add(1)
}

// CatalogOpponentCommanderDamageMultiplier is the catalog hook for a
// permanent whose static multiplies the commander damage its
// controller's opponents receive; carddef.go's init wires it. Zero or one
// is no change. Nil (no catalog) means no card does.
var CatalogOpponentCommanderDamageMultiplier func(oracleID string) int

// commanderDamageTallyLocked is the commander damage `victim` receives
// from `amount` damage dealt by a commander: the amount, times the
// multiplier of every permanent an opponent of `victim` controls whose
// static multiplies it (Triple Threat). Two of them multiply in turn
// (CR 616.1: the affected player orders them, and the order cannot
// change a product). A permanent that has lost its abilities multiplies
// nothing (catalogAbilityKeyOf).
//
// Caller must hold g.mu.
func (g *Game) commanderDamageTallyLocked(victim uuid.UUID, amount int) int {
	if amount <= 0 || CatalogOpponentCommanderDamageMultiplier == nil || g.Battlefield == nil {
		return amount
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == uuid.Nil || !g.IsOpponent(victim, c.Controller) {
			continue
		}
		key := catalogAbilityKeyOf(c)
		if key == "" {
			continue
		}
		if m := CatalogOpponentCommanderDamageMultiplier(key); m > 1 {
			amount *= m
		}
	}
	return amount
}

// ownOfferZone is the zone a card's own special-action offer is taken in:
// the zone it was declared with (Commander Suspend's command zone), or
// the kind's own zone (specialActionZone).
func ownOfferZone(sa SpecialAction) ZoneKind {
	if sa.Zone != "" {
		return sa.Zone
	}
	return specialActionZone(sa.Kind)
}

// commandZoneOwnOfferCard is the card `cardID` in p's command zone when
// that card declares its own offer of `kind` there (Commander Suspend).
// The command zone holds its owner's cards only, so finding it there is
// the ownership check (CR 108.4).
func commandZoneOwnOfferCard(p *Player, cardID uuid.UUID, kind SpecialActionKind) (Card, bool) {
	if p == nil || p.Command == nil {
		return Card{}, false
	}
	for _, c := range p.Command.Cards {
		if c.InstanceID != cardID {
			continue
		}
		for _, sa := range SpecialActionsFor(CatalogKey(c)) {
			if sa.Kind == kind && sa.Zone == ZoneCommand {
				return c, true
			}
		}
	}
	return Card{}, false
}

// --- a maximum commander count (Spice Rack) -------------------------------
//
// "As Spice Rack enters the battlefield, choose an opponent. The chosen
// player's maximum Commander size is one. (They can only have one
// commander in their command zone. If they ever have more than one, they
// must put any excess commanders into their graveyard.)"
//
// CardDef.ChosenPlayerCommanderLimit on a battlefield permanent sets the
// most commanders its ChosenPlayer may have in their command zone (the
// smallest such limit wins). Two halves:
//
//   - A full command zone takes no more: neither CR 903.9a's offer
//     (commander_return.go) nor CR 903.9b's replacement
//     (builtin_replacements.go) is made for a commander whose owner is at
//     the limit, so it stays in the graveyard, exile, hand or library it
//     went to.
//   - A command zone over the limit (two partners there as Spice Rack
//     enters) is a state-based check: its owner chooses which commanders
//     stay, as many as the limit, and the rest are put into their
//     graveyard (queueCommanderLimitChoicesLocked). The prompt is the
//     ordinary keyed choose_cards pick, so the wire is unchanged.

// CatalogChosenPlayerCommanderLimit is the catalog hook for a permanent
// whose static limits how many commanders its chosen player may have in
// their command zone; carddef.go's init wires it. Zero is no limit. Nil
// (no catalog) means no card does.
var CatalogChosenPlayerCommanderLimit func(oracleID string) int

// commanderZoneLimitLocked is the most commanders `owner` may have in
// their command zone, and whether any permanent limits it.
//
// Caller must hold g.mu.
func (g *Game) commanderZoneLimitLocked(owner uuid.UUID) (int, bool) {
	if CatalogChosenPlayerCommanderLimit == nil || g.Battlefield == nil || owner == uuid.Nil {
		return 0, false
	}
	limit, found := 0, false
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.ChosenPlayer != owner {
			continue
		}
		key := catalogAbilityKeyOf(c)
		if key == "" {
			continue
		}
		if n := CatalogChosenPlayerCommanderLimit(key); n > 0 && (!found || n < limit) {
			limit, found = n, true
		}
	}
	return limit, found
}

// commandersInCommandZoneLocked is `owner`'s commanders in their command
// zone, in zone order.
//
// Caller must hold g.mu.
func (g *Game) commandersInCommandZoneLocked(owner uuid.UUID) []uuid.UUID {
	p := g.playerByIDLocked(owner)
	if p == nil || p.Command == nil {
		return nil
	}
	var out []uuid.UUID
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		if c.CommanderForEffect() && c.CommanderPlayer() == owner && !c.IsToken() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// commandZoneFullLocked reports whether `owner`'s command zone already
// holds as many commanders as a permanent lets them have there.
//
// Caller must hold g.mu.
func (g *Game) commandZoneFullLocked(owner uuid.UUID) bool {
	limit, ok := g.commanderZoneLimitLocked(owner)
	return ok && len(g.commandersInCommandZoneLocked(owner)) >= limit
}

// commanderLimitKeep is the keyed continuation of the over-the-limit
// pick: the commanders chosen stay, and every other commander that was
// offered and is still a commander in its owner's command zone is put
// into its owner's graveyard. An on-disk key. Registered in init: the
// continuation reaches the state-based checks that ask for it.
var commanderLimitKeep ChooseCardsThen

func init() {
	commanderLimitKeep = RegisterChooseCardsThen("engine/commander-limit-keep", commanderLimitKept)
}

func commanderLimitKept(g *Game, r CardsChosen) error {
	keep := map[uuid.UUID]bool{}
	for _, id := range r.Picked {
		keep[id] = true
	}
	if !r.Answered {
		// The chooser left the game; their cards left with them.
		return nil
	}
	in := map[uuid.UUID]bool{}
	for _, id := range g.commandersInCommandZoneLocked(r.Chooser) {
		in[id] = true
	}
	for _, id := range r.Candidates {
		if keep[id] || !in[id] {
			continue
		}
		if err := g.PutIntoGraveyardForEffect(id); err != nil {
			return err
		}
	}
	return nil
}

// queueCommanderLimitChoicesLocked asks each player whose command zone
// holds more commanders than a permanent allows which of them stay.
// Returns true when it queued anything. A player with the question
// already open is not asked twice.
//
// Caller must hold g.mu.
func (g *Game) queueCommanderLimitChoicesLocked() bool {
	if CatalogChosenPlayerCommanderLimit == nil {
		return false
	}
	queued := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		limit, ok := g.commanderZoneLimitLocked(p.ID)
		if !ok {
			continue
		}
		in := g.commandersInCommandZoneLocked(p.ID)
		if len(in) <= limit || g.commanderLimitPromptOpenLocked(p.ID) {
			continue
		}
		g.QueueChooseCardsForEffect(ChooseCardsPrompt{
			Chooser:  p.ID,
			Source:   in[0],
			Question: "Maximum commander size — choose the commander to keep in your command zone; the rest go to your graveyard",
			Cards:    in,
			Min:      limit,
			Max:      limit,
			ThenKey:  commanderLimitKeep,
		})
		queued = true
	}
	return queued
}

// commanderLimitPromptOpenLocked reports whether `owner` is already being
// asked which commanders to keep.
//
// Caller must hold g.mu.
func (g *Game) commanderLimitPromptOpenLocked(owner uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == owner && c.PickThen == commanderLimitKeep.key {
			return true
		}
	}
	return false
}

// PutCommanderIntoCommandZoneForEffect is Year-End Review's "Each player
// may put their new commander into the command zone": the card `cardID`,
// which `owner` owns and which is their commander, moves from the
// battlefield, their hand or their graveyard into their command zone
// through the routed move every zone change shares. A card that is no
// longer a commander of `owner`, or is somewhere else, is left alone and
// reports false (CR 400.7).
//
// Caller must hold g.mu in write mode.
func (g *Game) PutCommanderIntoCommandZoneForEffect(owner, cardID uuid.UUID) (bool, error) {
	c := g.findCardByIDLocked(cardID)
	if c == nil || c.CommanderPlayer() != owner || !c.IsCommander {
		return false, nil
	}
	z := g.findCardZoneLocked(cardID)
	if z == nil {
		return false, nil
	}
	switch z.Kind {
	case ZoneBattlefield, ZoneHand, ZoneGraveyard:
	default:
		return false, nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneCommand, DstOwner: owner, Actor: owner})
	return err == nil, err
}
