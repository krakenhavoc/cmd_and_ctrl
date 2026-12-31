package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// ability_rows_view.go — #2219: the art tile's ability chips on the
// wire. A tile shows no rules text, so the server lists the object's
// non-keyword abilities by kind and the client draws one chip per kind
// with a count (⚡ triggered, ◆ static, ↻ activated) whose hover or
// focus lists the labels. The client never reads oracle text; every
// rule about what counts lives in game.AbilityRowsOf.

// AbilityRowView is one non-keyword ability of a card, as its tile
// chip lists it.
type AbilityRowView struct {
	// Kind is "triggered", "static" or "activated".
	Kind string `json:"kind"`
	// Label is the row's player-facing text: what the stack labels the
	// ability with for a triggered or activated row, a static's own
	// label, or what the effect is when the catalog gives it no text.
	Label string `json:"label"`
	// Purpose is the row's declared purpose (ADR 0126 §6,
	// purpose_view.go): `death_payoff` on Blood Artist's trigger, a
	// sweep on a saga chapter. Absent for a static row and a row that
	// declares none. Public and cleared with the row.
	Purpose *PurposeView `json:"purpose,omitempty"`
	// Exert is "linked" on the "when you do" trigger linked to "You may
	// exert this creature as it attacks", and "payoff" on "Whenever you
	// exert a creature" (ADR 0130's amendment of 2026-10-07). Absent on
	// every other row.
	Exert string `json:"exert,omitempty"`
	// Dies is true on a triggered row that triggers when its own object
	// dies (game.TriggeredAbility.Dies, #6611): Doomed Traveler's "When
	// this creature dies, create a 1/1 Spirit". Absent on every other row.
	Dies bool `json:"dies,omitempty"`
	// DamagedPayoff is true on a triggered row that pays its controller
	// whenever its own object is dealt damage
	// (game.TriggeredAbility.DamagedPayoff, #7099): Boros Reckoner, an
	// enrage creature. Absent on every other row.
	DamagedPayoff bool `json:"damaged_payoff,omitempty"`
	// Enters is true on a triggered row that triggers only as its own
	// object enters (game.TriggeredAbility.Enters, #7637): Gray Merchant
	// of Asphodel's drain. Absent on every other row.
	Enters bool `json:"enters,omitempty"`
	// OwnEntry is true on a triggered row that triggers on its own object
	// entering beside another event (game.TriggeredAbility.OwnEntry,
	// #8498): Blight Titan's "whenever this creature enters or attacks".
	// The bot reads it for the self-mill such a row declares (#8706).
	// Absent on every other row.
	OwnEntry bool `json:"own_entry,omitempty"`
	// HostTrigger is, on an Equipment's triggered row, the event of the
	// equipped creature it waits for (game.HostTrigger, #7669): "attacks"
	// on Sword of the Animist's, "combat_damage" on Sword of Fire and
	// Ice's. Absent on every other row.
	HostTrigger string `json:"host_trigger,omitempty"`
	// EntersTreasures is how many untapped Treasures an `enters` row is
	// sure to make for its controller
	// (game.TriggeredAbility.EntersTreasures, #7871): Prosperous
	// Innkeeper 1. Absent on every other row, and on one that makes them
	// tapped or only if something holds.
	EntersTreasures int `json:"enters_treasures,omitempty"`
	// DeathTreasures is how many untapped Treasures a death_payoff row is
	// sure to make for its controller each time it resolves
	// (game.TriggeredAbility.DeathTreasures, judged84): Pitiless
	// Plunderer 1. Absent on every other row, and on one that makes them
	// tapped or only if something holds.
	DeathTreasures int `json:"death_treasures,omitempty"`
	// Chaos is true on a plane's chaos ability, the triggered row the
	// planar die's chaos face and "chaos ensues" trigger
	// (game.AbilityRow.Chaos, CR 311.7, #8337): Academy at Tolaria
	// West's "discard your hand". Absent on every other row.
	Chaos bool `json:"chaos,omitempty"`
	// Landfall is true on a triggered row that triggers as a land enters
	// under its controller's control (game.AbilityRow.Landfall, #8300):
	// Moraug, Fury of Akoum's added combat, Lotus Cobra's mana. Absent on
	// every other row.
	Landfall bool `json:"landfall,omitempty"`
	// TapsArtifacts is on a static row that makes artifacts enter tapped
	// (game.AbilityRow.TapsArtifacts, #7871): "all" (Root Maze) or
	// "opponents", relative to the row's controller (Kismet). Absent on
	// every other row.
	TapsArtifacts string `json:"taps_artifacts,omitempty"`
	// Spent is true on a triggered row of a permanent on the battlefield
	// that has had its one chance to trigger: it triggers only as its
	// object is cast, enters or is turned face up (game.AbilityRow.Spent,
	// #7619). Absent on every other row, and off the battlefield.
	Spent bool `json:"spent,omitempty"`
	// SacrificeOutlet is true on an activated row whose whole cost is
	// sacrificing one creature, and perhaps paying life
	// (game.AbilityRow.SacrificeOutlet, #6610): Carrion Feeder's
	// "Sacrifice a creature:". Absent on every other row.
	SacrificeOutlet bool `json:"sacrifice_outlet,omitempty"`
	// SacrificeSelf is true on an activated row whose cost sacrifices its
	// own source (game.AbilityRow.SacrificeSelf, #8495): Wayfarer's
	// Bauble's "{2}, {T}, Sacrifice this artifact:". The activation menu's
	// ActivatedAbilityView.SacrificeSelf says the same, but only for a
	// permanent on the battlefield; this row is on the stack and in hand
	// too. Absent on every other row.
	SacrificeSelf bool `json:"sacrifice_self,omitempty"`
	// LocksOpponentsOnYourTurn is true on the static row "your opponents
	// can't cast spells during your turn", every spell and no other
	// condition (game.AbilityRow.LocksOpponentsOnYourTurn, #6696):
	// Dragonlord Dromoka, Grand Abolisher. Absent on every other row.
	LocksOpponentsOnYourTurn bool `json:"locks_opponents_on_your_turn,omitempty"`
	// InGraveyard is true on a row that functions while its card is in a
	// graveyard (game.AbilityRow.InGraveyard, CR 113.6, #9054): Bridge
	// from Below's triggers, Bloodghast's return.
	InGraveyard bool `json:"in_graveyard,omitempty"`
	// StopsDeaths is on a static row that exiles creatures instead of
	// letting them die, or keeps their deaths from triggering anything
	// (game.AbilityRow.StopsDeaths, ADR 0241's amendment of 2026-12-23):
	// Rest in Peace, Kalitas, Hushbringer. Absent on every other row.
	StopsDeaths *DeathStopView `json:"stops_deaths,omitempty"`
	// Discounts is on a static row that makes its controller's matching
	// spells cheaper (game.AbilityRow.Discounts, #7614): Goreclaw,
	// Goblin Electromancer. Absent on every other row, and on a discount
	// too narrow for its fields.
	Discounts *SpellDiscountView `json:"discounts,omitempty"`
	// GrantsKeywords is on a static row that gives other creatures
	// keywords (game.AbilityRow.GrantsKeywords, #7901): ["lifelink"] on
	// Whip of Erebos's "Creatures you control have lifelink.", in hand as
	// on the battlefield. Absent on every other row. A pointer so
	// AbilityRowView stays comparable.
	GrantsKeywords *[]string `json:"grants_keywords,omitempty"`
}

// SpellDiscountView is game.SpellDiscount on the wire: the generic mana
// off each spell the row's controller casts that has every part set here.
type SpellDiscountView struct {
	Amount int `json:"amount"`
	// TypeWords are type-line words, any one of which matches.
	TypeWords string `json:"type_words,omitempty"`
	// Color is the colour letter the spell must have.
	Color string `json:"color,omitempty"`
	// MinPower is the least printed power the spell must have.
	MinPower int `json:"min_power,omitempty"`
	// Colorless is true when the spell must have no colour (#8288).
	Colorless bool `json:"colorless,omitempty"`
}

func viewOfSpellDiscount(d game.SpellDiscount) *SpellDiscountView {
	if d.Amount <= 0 {
		return nil
	}
	v := SpellDiscountView(d)
	return &v
}

// DeathStopView is game.DeathStop on the wire: whose creatures the row
// reaches, relative to the row's own controller. It is an upper bound; a
// narrower clause is only in the label.
type DeathStopView struct {
	// Whose is "all", "opponents" or "yours".
	Whose string `json:"whose"`
	// NontokenOnly is true when tokens still die as usual.
	NontokenOnly bool `json:"nontoken_only,omitempty"`
}

func viewOfDeathStop(d game.DeathStop) *DeathStopView {
	if d.Whose == "" {
		return nil
	}
	return &DeathStopView{Whose: string(d.Whose), NontokenOnly: d.NontokenOnly}
}

// viewOfAbilityRows projects game.AbilityRowsOf. Stamped by viewOfZone
// on the two zones a tile is drawn in, the battlefield and the hand, and
// for the bots on the command zone, the stack and (#6699) the graveyard,
// where no tile is drawn and the client ignores it.
func viewOfAbilityRows(c game.Card) []AbilityRowView { return viewOfAbilityRowsPtr(&c) }

// viewOfAbilityRowsPtr is viewOfAbilityRows without the card copy (#2113).
func viewOfAbilityRowsPtr(c *game.Card) []AbilityRowView {
	return viewOfAbilityRowList(game.AbilityRowsOfPtr(c))
}

// viewOfBattlefieldAbilityRowsPtr is viewOfAbilityRows for a card on the
// battlefield (#2410): a replacement spent as the permanent entered
// ("This land enters tapped") is no longer one of its abilities, so the
// ◆ chip leaves it out. The hand tile keeps it. By pointer (#2113).
func viewOfBattlefieldAbilityRowsPtr(c *game.Card) []AbilityRowView {
	return viewOfAbilityRowList(game.AbilityRowsOnBattlefieldPtr(c))
}

func viewOfAbilityRowList(rows []game.AbilityRow) []AbilityRowView {
	if len(rows) == 0 {
		return nil
	}
	out := make([]AbilityRowView, len(rows))
	for i := range rows {
		r := &rows[i] // #10299: a row is about 3 KB; read it in place
		out[i] = AbilityRowView{Kind: string(r.Kind), Label: r.Label, Purpose: viewOfPurpose(r.Purpose), Exert: string(r.Exert), Dies: r.Dies, DamagedPayoff: r.DamagedPayoff, Enters: r.Enters, OwnEntry: r.OwnEntry, Spent: r.Spent, HostTrigger: string(r.HostTrigger), EntersTreasures: r.EntersTreasures, DeathTreasures: r.DeathTreasures, Chaos: r.Chaos, Landfall: r.Landfall, TapsArtifacts: string(r.TapsArtifacts), SacrificeOutlet: r.SacrificeOutlet, SacrificeSelf: r.SacrificeSelf, StopsDeaths: viewOfDeathStop(r.StopsDeaths), Discounts: viewOfSpellDiscount(r.Discounts), GrantsKeywords: viewOfGrants(r.GrantsKeywords), LocksOpponentsOnYourTurn: r.LocksOpponentsOnYourTurn, InGraveyard: r.InGraveyard}
	}
	return out
}

// viewOfGrants is a static row's keyword grants on the wire, nil for none.
func viewOfGrants(ks []string) *[]string {
	if len(ks) == 0 {
		return nil
	}
	out := append([]string(nil), ks...)
	return &out
}
