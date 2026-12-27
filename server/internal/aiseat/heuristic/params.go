package heuristic

import "encoding/json"

// params.go re-declares the wire payload shapes `internal/legal`
// emits, so the policy can read a Move's parameters without a handle
// on the engine. They are deliberately duplicated rather than
// imported: legal's param structs are unexported, and exporting them
// would make the policy depend on the enumerator's internals when
// what it actually depends on is the WIRE, which is stable.
//
// Only the fields the policy reasons about are declared; the rest of
// each payload (strict, auto_tap, face, …) decodes and is dropped.
//
// paramsFor* return the zero value on a payload that does not parse.
// That is not a silent failure worth shouting about: a move whose
// params the policy cannot read simply scores as an unknown, and the
// enumerator's own tests are what guarantee the shapes.

type targetRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	// Slot is the target clause this pick answers, within its
	// statement, and Mode the occurrence in the move's `modes` whose
	// statement that is (ADR 0065 §2). Both zero for a single-clause
	// non-modal move. The policy reads them to find a declared target
	// entry (ADR 0126's amendment of 2026-10-08).
	Slot int `json:"slot"`
	Mode int `json:"mode"`
}

type castParams struct {
	InstanceID string `json:"instance_id"`
	FromZone   string `json:"from_zone"`
	// Face is the printed face the move casts (ADR 0034). It is the
	// face the card sits as unless an offer casts another: disturb's
	// back face, and More Than Meets the Eye's (ADR 0152 §6).
	Face int `json:"face"`
	// Fuse casts both halves of a split card with fuse (CR 702.102a);
	// Face is 0 then too (split_half.go).
	Fuse bool `json:"fuse"`
	// AlternativeCost is the CR 118.9 price this cast claims —
	// "flashback", "escape", "overload", "pitch" — or "" for the
	// printed mana cost (#673). The policy reads it to tell a
	// flashed-back Faithless Looting from a hard-cast one, which are
	// the same card at two prices with two different consequences.
	AlternativeCost string `json:"alternative_cost"`
	// OptionalCosts are the optional additional costs this cast pays
	// (CR 601.2b), as positions in the card's OptionalCosts, repeated
	// once per payment for a multikicker. Non-empty on a card with one
	// kicker means the kicker is paid: what the card's `purpose.kicked`
	// declares then happens too (castPurpose, #3762).
	OptionalCosts []int `json:"optional_costs"`
	// GiftOpponent is the opponent this cast promises its gift to (CR
	// 702.174a, ADR 0089), "" when it promises none (gift_price.go).
	GiftOpponent string `json:"gift_opponent"`
	// AltCostIDs are the cards paid to the NON-MANA half of that
	// price: escape's exiled graveyard, Force of Will's pitched blue
	// card, Daze's returned Island. Real resources, priced below.
	AltCostIDs []string `json:"alt_cost_ids"`
	// DelveIDs are the graveyard cards delve exiles (CR 702.66a, ADR
	// 0100) — the same resource escape's exiled graveyard is, priced
	// the same way.
	DelveIDs     []string    `json:"delve_ids"`
	Targets      []targetRef `json:"targets"`
	Modes        []int       `json:"modes"`
	XValue       int         `json:"x_value"`
	DiscardIDs   []string    `json:"discard_ids"`
	SacrificeIDs []string    `json:"sacrifice_ids"`
	// ExilePermanentIDs is the permanent a mandatory exile-a-permanent
	// additional cost gives up (#3402) — gone from the board exactly as a
	// sacrificed one is, and priced the same way.
	ExilePermanentIDs []string `json:"exile_permanent_ids"`
	// ReturnIDs is the permanent a mandatory return-a-permanent additional
	// cost sends back to its owner's hand (#5247, Fear of Isolation) —
	// priced as a permanent returned as a cost is (selfReturnCost).
	ReturnIDs []string `json:"return_ids"`
	// ExileFromHandIDs are the hand cards a March's additional cost exiles
	// for its discount (#3175) — lost from hand as a discarded card is.
	ExileFromHandIDs []string `json:"exile_from_hand_ids"`
	// RevealIDs is the one card a reveal or behold cost names. It costs
	// nothing unless the behold EXILES it (#4687, the Champions'
	// "behold a Kithkin and exile it"), when it is priced as an exiled
	// permanent or hand card is (castBeholdExiles).
	RevealIDs []string `json:"reveal_ids"`
	// ExileIDs are the graveyard cards a mandatory exile-N-cards
	// additional cost spends (#3536) — the same resource escape's exiled
	// graveyard and delve are, priced the same way.
	ExileIDs []string `json:"exile_ids"`
	// TeamworkIDs are the creatures tapped for teamwork or escalate, or
	// the permanents a mandatory tap cost taps (#3868, New Blood). Only
	// the last are priced (valueOfCast), as an alternative cost's taps are.
	TeamworkIDs []string `json:"teamwork_ids"`
	// ConspireIDs are the two creatures a conspire cost taps (#5688), on
	// their own list. Not priced, as they were not on teamwork_ids.
	ConspireIDs []string `json:"conspire_ids"`
	// TapIDs are the permanents a convoke or improvise payment taps
	// (#7706). The enumerator offers them only on a cast mana alone
	// can't pay; each creature is priced as a blocker spent.
	TapIDs []string `json:"tap_ids"`
	// CostBranch is the either/or additional cost's branch the cast pays
	// (ADR 0100 §2), nil for a card with none.
	CostBranch *int `json:"cost_branch"`
}

type activateParams struct {
	SourceCardID string      `json:"source_card_id"`
	AbilityIndex int         `json:"ability_index"`
	Targets      []targetRef `json:"targets"`
	SacrificeIDs []string    `json:"sacrifice_ids"`
	CrewIDs      []string    `json:"crew_ids"`
	// WaterbendIDs are the artifacts and creatures a "Waterbend {N}"
	// cost taps (#1310) — like crew, blockers the move spends.
	WaterbendIDs []string `json:"waterbend_ids"`
	// TapIDs are the creatures a "Tap another untapped creature you
	// control" cost taps — station's (#759).
	TapIDs []string `json:"tap_ids"`
	// UnattachIDs are the Equipment an "Unattach an Equipment from
	// <this>" cost takes off the source (#4799, Captain America, First
	// Avenger): they stay on the battlefield, but the source loses what
	// they gave it until something attaches them again.
	UnattachIDs []string `json:"unattach_ids"`
	// ExileIDs are the cards an "Exile N cards from your graveyard /
	// hand" cost spends (#1297) — the same resource escape's exiled
	// graveyard is, priced the same way.
	ExileIDs []string `json:"exile_ids"`
	// DiscardIDs are the cards a "Discard N cards" cost throws away
	// (#660, #2016) — Solphim's two, Cryptbreaker's one.
	DiscardIDs []string `json:"discard_ids"`
	// ExilePermanentIDs are the permanents an "Exile a creature you
	// control" cost spends (#1600) — gone from the board exactly as a
	// sacrificed one is, and priced the same way.
	ExilePermanentIDs []string `json:"exile_permanent_ids"`
	XValue            int      `json:"x_value"`
	// ReturnIDs are the permanents a "Return a permanent you control to
	// its owner's hand" cost returns (#1213): ninjutsu's unblocked
	// attacker (#6808).
	ReturnIDs []string `json:"return_ids"`
	// Modes are the bullets a modal row is activated with (#7041: Cayth's
	// populate or proliferate), as ModeSpec indexes.
	Modes []int `json:"modes"`
	// CounterSourceIDs, with CounterKind or CounterKinds and CounterCounts
	// beside it, are the permanents a "Remove a counter from another
	// permanent you control" cost takes from (#7150: Xavier Sal's populate).
	CounterSourceIDs []string `json:"counter_source_ids"`
	CounterCounts    []int    `json:"counter_counts"`
	CounterKind      string   `json:"counter_kind"`
	CounterKinds     []string `json:"counter_kinds"`
}

type specialActionParams struct {
	CardID string `json:"card_id"`
	Kind   string `json:"kind"`
	// Door is the door an "unlock" opens — "left" or "right" (ADR 0103).
	Door string `json:"door"`
	// Route is which of a permanent's two turn-face-up offers this is
	// — "mana_cost", "morph" or "disguise" (ADR 0189 decision 4).
	Route string `json:"route"`
	// XValue is the X a turn-face-up move pays for an {X} in its cost
	// (#5249): the enumerator's largest affordable X, which the bot keeps.
	XValue int `json:"x_value"`
	// DiscardID and ReturnIDs pay a turn-face-up whose morph cost is a
	// discard (Gathan Raiders) or a return (Fathom Seer), S82: the cards
	// the enumerator named, priced as a cast's discard and return costs.
	DiscardID string   `json:"discard_id"`
	ReturnIDs []string `json:"return_ids"`
}

type attackParams struct {
	Attacker string `json:"attacker"`
	Target   string `json:"target"`
	// Exert marks the twin move that also exerts the attacker (ADR 0130
	// §6). The heuristic never picks one yet: pricing an exert is ADR
	// 0130 PR 3 (§9), so until then plainAttack filters them out and the
	// bot attacks exactly as it did before exert existed.
	Exert bool `json:"exert"`
	// Enlist marks a twin move that also enlists a creature (CR 702.154,
	// #5658). The heuristic never picks one: plainAttack filters them
	// out, so every plan still counts each attacker once and the bot
	// attacks as it would without enlist.
	Enlist string `json:"enlist"`
}

type blockParams struct {
	Blocker  string `json:"blocker"`
	Attacker string `json:"attacker"`
}

// blocksParams is the set-shaped declare_blockers payload the
// enumerator emits for a block that is legal only as a GROUP — the
// two creatures a menace attacker takes (#750).
type blocksParams struct {
	Blocks []blockParams `json:"blocks"`
}

// choiceParams covers every resolve_choice shape. The dispatcher
// routes on which field is present and so does the policy, except
// that the policy also has the choice's Kind available from
// GameView.PendingChoices, which is a far better signal than
// guessing from the populated fields.
type choiceParams struct {
	ChoiceID string      `json:"choice_id"`
	CardIDs  []string    `json:"card_ids"`
	Color    string      `json:"color"`
	Order    []string    `json:"order"`
	Apply    *bool       `json:"apply"`
	Target   *targetRef  `json:"target"`
	Targets  []targetRef `json:"targets"`
	Bottom   []string    `json:"bottom"`
	TopOrder []string    `json:"top_order"`
	// Graveyard answers a surveil: the cards put into the graveyard.
	Graveyard []string `json:"graveyard"`
	Call      string   `json:"call"`
	// LifeFrom answers a redistribute_life (#5537): the player whose life
	// total each of the prompt's players receives.
	LifeFrom []string `json:"life_from"`
	// OptionIndex answers an option_pick or an entry_controller
	// prompt (ADR 0102): the offset into the prompt's pick_options.
	OptionIndex *int `json:"option_index"`
	// Amount answers a pay_amount prompt (ADR 0129 §3): the energy
	// paid.
	Amount *int `json:"amount"`
	// PayOption answers an either payment (ADR 0187 §5): the index of
	// the branch taken, into the prompt's pay_either.
	PayOption *int `json:"pay_option"`
	// CardNames answers an outside_collection prompt (ADR 0198): the
	// cards taken from the database, by name.
	CardNames []string `json:"card_names"`
	// SearchZones answers an and/or search's zone question (#4519): the
	// zones searched, asked before any candidate is shown.
	SearchZones []string `json:"search_zones"`
	// Distribution is a divided pick's share per target (#1563).
	Distribution map[string]int `json:"distribution"`
	// Modes answers a mode_pick (#764): the chosen ModeSpec indexes, in
	// the order chosen; empty is "choose none" on an "up to" prompt.
	Modes []int `json:"modes"`
	// CreatureType answers a choose_creature_type prompt (#7756).
	CreatureType string `json:"creature_type"`
}

type mulliganParams struct {
	HandSize int `json:"hand_size"`
}

// playerManaParams is the one field that tells a player mana ability's
// activate_mana_ability move (#4885) from a card's.
type playerManaParams struct {
	PlayerAbility string `json:"player_ability"`
}

// manaCostBranchParams is the field that marks an activate_mana_ability
// move paying an either/or cost (#5397): forage on a mana ability.
type manaCostBranchParams struct {
	CostBranch *int `json:"cost_branch"`
}

// manaExileParams is the field that marks an activate_mana_ability move
// exiling cards as its cost: collect evidence on a mana ability
// (Cryptex), or Cadaverous Bloom's card from the hand.
type manaExileParams struct {
	ExileIDs []string `json:"exile_ids"`
}

type discardSelectionParams struct {
	CardIDs []string `json:"card_ids"`
}

func decode[T any](raw json.RawMessage) T {
	var out T
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}
