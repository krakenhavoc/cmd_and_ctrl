# A counter war is fought by its stake (#8483, S75)

`Config.CounterWarByStake` (`counter_war_stake.go`, read in
`counter_threat.go`'s `keepsCounter`; the field is in `config_bodies.go` after
`CounterWaitCountsQueue`; off in `BaselineConfig` and as
`heuristic-without:CounterWarByStake`). It extends #6657's kept counter
(`Config.KeepCounterThreat`) to a counter war.

**What was wrong.** `counterThreatOf` prices a counter at an opponent's spell
that targets a spell of the bot's at the flat `CounterValue` (3.00), and
`keepsCounter` never kept one: "a counter war is fought with what is held". So
the bot fought over anything. In seed 1770000, turn 5, mono-blue-artifacts cast
Wayfarer's Bauble, the Izzet seat cast a free Fierce Guardianship at it, and the
Bauble's controller spent Counterspell on the Guardianship (+3.00) to keep a
one-mana rock that fetches a basic. Two Offers You Can't Refuse followed, so five
cards went over the Bauble.

**What the bot does now.** When the opponent's spell does nothing to the bot but
target spells of its own (no sweep that costs it, no target of the bot or its
permanents, no shielded pick), each of those spells is given a stake, in the units
`counterThreatOf` prices an opponent's spell in:

- a declared sweep: what the board gains (`sweepCostBy` with the bot as caster,
  negated);
- a target of an opponent's permanent: that permanent's value. A target of an
  opponent's spell: what countering it is worth (`counterThreatOf`), and in a
  nested war, the stake of what that counter protects;
- a permanent spell: its body and the yield of its declared rows;
- anything else: `SpellPerMana` per mana of its mana value, X included;
- the bot's commander, a drain loop that completes, an alternative win, or an
  attacking-creatures sweep (Aetherize) while a creature attacks the bot: never
  kept, since a combat answer has no later.

The largest of these is the stake. The counter is kept when every stake is below
the bar the same counter would be kept against for an opponent's spell:
`KeepCounterThreat` × the reserve (`threatsToCome`) × the cards the cast spends ÷
the counters the bot can point at that spell. Anything that also hits the bot is
priced as before and never kept.

**Tests.** `counter_war_stake_test.go`, on three recorded windows
(`testdata/bot177-*.json.gz`): over the Bauble the Counterspell is kept, and with
the switch off it is cast. Over the bot's own Day of Judgment and its Dig Through
Time, the bot still fights. A commander spell is never kept.
`counter_threat_test.go`'s `TestCounterWarIsNotKept` now keeps the counter over a
Divination (1.80, below the bar of 4.00) and fights with the switch off. The
strength suite's judged-c5f40132-1937-s3 (Force of Negation at Swan Song, saving
the bot's Aetherize from a one-on-one attack) still passes, through the
attacking-creatures rule.

Measured in
[`../bot-measurements/8483-a-counter-war-is-fought-by-stake.md`](../bot-measurements/8483-a-counter-war-is-fought-by-stake.md).
