# A block reads what cards do beyond their bodies (#7141, blocks3, S75)

Two of blocks1's four #7141 windows, each behind its own switch:

- **The bot's own damage bonus and halving** (`Config.BlockOwnDamageBonus`,
  on, `block_own_amps.go`). `decideBlock` read every creature's power as
  the damage it deals. With Gisela, Blade of Goldnight on the bot's side
  its blockers deal double and the attackers at it deal half, rounded
  down, so its 6/6 Imperial Hellkite kills a 10/10 Hydra Broodmaster and
  lives (t06w12). Gisela's `damage_bonus` now also declares
  `halves_taken` (`DamageBonus.HalvesTaken`, additive). With the switch
  on, the block reads a copy of the board on which each of the bot's
  creatures has the power its own `damage_bonus` rows give it against an
  opponent's permanent, and, under a `halves_taken`, each attacker at the
  bot or its permanents has half its power. What a card is worth is still
  priced off the card as it is (`baseCard`).
- **A gang of free deaths** (`Config.BlockFreeGangKills`, on,
  `block_free_gang.go`). Blocks are declared one at a time, and every
  step of a gang of small blockers before the last adds a death and no
  kill, so the bot stopped at one Spirit chumping Valgavoth while its
  Dictate of Erebos, doubled by Teysa Karlov, made each of those deaths
  free (t13w05). With the switch on, a block whose new blockers all die
  for free (`blockerLoss` no more than `ownDeathCredit`) is also credited
  the attacker's kill when the other free creatures offered a block of it,
  biggest power first, complete a gang that kills it.

`BaselineConfig()` turns both off; `heuristic-blockownamps` and
`heuristic-blockfreegang` seat today's heuristic without each.

A third window, Elenda's growth, is `Config.BlockSourceGrowth` (on,
`block_growth.go`). Elenda, the Dusk Rose's "whenever another creature
dies, put a +1/+1 counter on Elenda" row now declares a `death_payoff`
on any other creature with `source_counters` 1. `source_counters` was
allowed only on an activated row; it is now also allowed on a
`death_payoff` trigger, as `team_counters` is. With the switch on,
#6899's `deathGrowthCost` charges a block the counters its deaths put on
an opposing source that survives the combat, the way it charges
Cordial Vampire's team counters. The bot's own such row is priced per
death by its counters in `deathRowValue`, not by the generic
`DeathPayoff`. In t13w07 (seed 142305, round 12) Evolution Sage blocked a
Soldier token whose death put two counters on Elenda under Teysa, when it
could have killed the 1/1 Elenda and lived. Now it kills her.
`heuristic-nosourcegrowth` seats today's heuristic without it.

**Flanking** (`Config.BlockReadsFlanking`, on, `block_flanking.go`). A
creature without flanking that blocks a flanking attacker gets -1/-1 per
instance before damage (CR 702.25a, 702.25b), but `decideBlock` read it at
its printed size: a 2/4 "killed" Gustcloak Cavalier (2/2), and two 1/1s
were a double block to kill it. With the switch on, `decideBlock` reads
every group in front of a flanking attacker shrunk by it, and a blocker
at 0 toughness deals no damage and is lost whatever the attacker's power.
It has still blocked, so a chump that keeps the bot alive is unchanged,
and what a blocker is worth is still priced off the card as it is. The
bot's own flanking attackers, and an attacker that may leave combat when
it becomes blocked (the Gustcloak creatures), are not read.
`heuristic-without:BlockReadsFlanking` turns it off in the arena; `BaselineConfig`
leaves it off.

`Config.BlockEarlyGrowth` (#7477, on, `block_early_growth.go`) reads such
counters when they come before regular damage. With a first striker in the
combat there are two damage steps (CR 510.4), and what the first one's
deaths trigger resolves before the second. A block is priced against each
attacker without first strike as it will be then: with the counters that
the creatures the declared blocks kill in the first step put on it, from
an `opponent_creature_dies` row (Yahenni, Undying Partisan), a
`death_payoff` row's `source_counters` (Elenda) or its `team_counters`
(Cordial Vampire). First strikers that kill the attacker in the first step
still do. Not read: an attacker with first or double strike, and a new
chump that would feed an attacker the bot has already blocked.
`heuristic-without:BlockEarlyGrowth` seats today's heuristic without it.

**What a death in a block pays** (`block_dies_rows.go`), on either side.
`Config.BlockLossPaysBack`: a blocker the bot loses costs less what its own
death gives back beyond the tokens `BlockOwnDeathTokens` counts: the
permanent it comes back as (`returns_source: noncreature`, the Enduring
cycle), or a card for a clause that works from the graveyard
(`graveyard_team_with`, Brawn, when the bot controls the land and has no
copy there yet). `Config.BlockKillPaysBack`: an attacker's dies row costs
the kill its cards and its tokens together (Clavileño's grant), and the
life its own `self_dies` drain takes (`damage_each_opponent_power`, Flaming
Tyrannosaurus; Kokusho) is charged on the life curve at what the combat
leaves.

**A survivor before a chump** (`Config.BlockSurvivorOverChump`,
`block_survivor.go`). `BlockCalmTrade`'s case with a creature that lives in
place of a kill: when this combat doesn't kill the bot, a chump gives way to
the same creatures' block of another attacker that loses none of them, if
that is worth more on the life curve alone and no opponent's next swing
kills the bot after it and not after the chump. At 20 life Trostani (2/5)
holds a 4/4 rather than die to a 9/9. `BaselineConfig` leaves all three off.
