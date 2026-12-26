# The mana model

The bot counts its own mana from the view (§2, `plan.go`):

- **Its mana:** the floating pool, plus one source for each untapped
  permanent it controls whose repeatable mana ability it can use now.
  A summoning-sick creature without haste is left out, and so is a land
  with no mana ability of its own (a fetchland). Mana that may be spent
  only on some spells (Delighted Halfling's colour, Cavern of Souls'
  chosen type) counts only for the spells its restriction admits, and
  is spent first on them, as auto-pay does (the amendment of
  2026-10-16, `PlanRestrictedMana`).
- **Each spell's cost:** the total mana the cast move charges,
  including X, the commander tax and any cost reduction. The enumerator
  stamps this on the move as `cost.mana`.
- **Mana added during the turn:** a rock, a hasty dork, or a ramp spell
  whose lands enter untapped (`purpose.lands_untapped`) adds its mana
  for the spells after it. A rock whose own row says "Enters tapped"
  adds none this turn (`PlanSkipsTappedRockMana`, #8510).
- **Lands a spell untaps** (`PlanLandRefunds`, `plan_land_refunds.go`,
  #6767): Frantic Search's "untap up to three lands"
  (`purpose.refunds_lands`) is mana back for the spells after it. The
  same field covers an enters trigger (Peregrine Drake). Only the bot's
  own lands that are tapped by then count, the ones the plan taps
  included, at one mana each of what they make. When more are tapped
  than may untap, a colour counts only as often as the worst choice
  leaves it. `ManaKeep` keeps rocks and mana creatures out of such a
  spell's payment when lands can pay it, since a rock would stay tapped;
  when they cannot, the plan takes the rocks to have paid first. A set
  of casts payable without the untap is planned as before; in one only
  the untap pays for, the spell goes as late as the set can be paid.
  `BaselineConfig()` turns it off, and `heuristic-nolandrefunds` seats
  today's heuristic without it.
  With `PlanOneShotRefunds` (`plan_oneshot_refunds.go`, #7628), when no
  other mana pays for the set, a Treasure or other one-shot source may
  pay for such a spell, cast first, if the lands sure to come back are at
  least its whole cost
  ([the measurement](../bot-measurements/7628-a-treasure-starts-a-land-refund.md)).
- **Treasures a permanent makes as it enters** (`PlanEnterTreasures`,
  `plan_treasures.go`, #7871): Prosperous Innkeeper's Treasure
  (`ability_rows[i].enters_treasures`) is one mana of any colour for the
  casts after it. With six lands the bot casts the Innkeeper, then
  Twinblade Assassins for {3}{B}{G}. It is counted only for a set nothing
  else pays for. In such a set the Innkeeper goes as late as the set can
  still be paid, and never ahead of a sweep. The server declares only
  Treasures the row is sure to make untapped, and none is counted while a
  permanent makes the bot's artifacts enter tapped (`taps_artifacts`:
  Kismet, Root Maze). Torpor Orb and Null Rod are not read. A Treasure
  already on the battlefield still counts for nothing in the plan, beyond
  `PlanOneShotRefunds`
  ([the measurement](../bot-measurements/7871-a-treasure-made-on-entry-pays-for-the-next-cast.md)).
- **Filter lands:** a filter land such as Flooded Grove counts as a
  filter, paid with one of the colours its cost names. When nothing can
  pay that cost, it counts as its plain {C} ability.
- **Triggered mana (off by default):** with `PlanTriggerMana` a source
  also makes the mana its row's `trigger_adds` names
  ([protocol.md](../protocol.md)): what triggered mana abilities add when
  it is tapped, judged by the auto-tap planner's own judge, so a Swamp
  under Crypt Ghast counts as {B}{B}. Without it the model reads only
  `produced`, which CR 106.7 keeps that mana out of, and under-plans a
  turn with two spells; the bot still casts them one at a time, because
  the engine's payer counts the trigger mana ([ADR 0074](../decisions/0074-triggered-mana-abilities.md)'s
  amendment of 2026-10-30). Two rows of one land whose trigger mana
  differs are not merged, since a tap makes one row's mana and its
  trigger's, never a mix. The field is left out where the extra mana
  depends on the colour picked (Mirari's Wake on a dual land), so such a
  land counts as its own mana. The switch ships off until the arena shows
  it helps ([the measurement](../bot-measurements/4770-triggered-mana-in-the-turn-plan.md));
  `heuristic-triggermana` seats it on.

The bot pays in the same order as the engine's auto-tapper: painless
sources before painful ones, then the source with the fewest colours.
Where the auto-tapper could break a tie either way, the model assumes
the worse case. The model is advisory. When it is wrong, the next spell
is not offered in the next window, the bot plans again, and the worst
case is a one-spell turn. The arena counts these windows as plan
misses ([Reading the report](../bot.md#reading-the-report)).

The bot never pays on paper. Every cast and activation it is offered
is strict and auto-tapped, so it never uses Cast anyway, never has a
payment waived, and never meets the "what did you pay?" question a
human player is asked when a waived payment is read by something on
the table ([#3855](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3855),
pinned by `legal`'s `TestBotMovesNeverWaiveAPaymentSomethingReads`).
