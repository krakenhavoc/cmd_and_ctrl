# #7589: a creature-enter payoff before the creatures it pays on

**Switch:** `Config.PlanEnterPayoffsFirst` (`plan_enter_payoff.go`). It is on
in `DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:PlanEnterPayoffsFirst`.

**What changed.** In the turn plan (ADR 0136 §4), a permanent whose triggered
row is a declared creature-enter payoff is marked `enterFirst`. Impact
Tremors, Purphoros and Agate Instigator are examples. Within its class it goes
before the other members, and it moves up to the earliest class of a
creature or creature-token member that adds no mana. If the new order can't
pay for a set, the set falls back to §4's order (`altOrder`).

**Where it was found.** The bot39 audit played 89 all-heuristic games on
develop `a5a6f1cf6` (see `7576-kill-piece-first.md`). Seed 7740606, turn 22:
`plan: Goblin Rabblemaster → Impact Tremors`, so the Tremors' 1 damage to each
opponent for the Goblin was lost. A declared enter payoff was cast 7 times in
those games, and this was the one window where a creature went first.

## Games

Head to head against the same binary with the switch off. Both seatings of
every deal, lockstep, rotation, `GOMAXPROCS=2`. Decks come from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

| tables | seeds | games | current wins | share (95% CI) | pairs (cur / base / split) |
|---|---|---:|---:|---|---|
| curated ×3 and wide ×2 | 7744000–7744007 | 80 | 40 | 50.0% (39.3–60.7) | 0 / 0 / 40 |

Against the pin, `boteval strength --tables curated --seeds 4 --seed 7745000`
(`GOMAXPROCS=2`): develop `a5a6f1cf6` and the branch both won 16 / 24,
66.7% (46.7–82.0), Elo +120. All 24 games ended with the same winner on the
same turn.

**Suite:** 2092 / 2549 on develop and on the branch (pin 767), with no new
misses.

## Why it is kept

The window is rare, and the head-to-head run is an exact mirror, so the games
can't show a difference. The change is kept because it removes a clearly
wrong order with no change in any game or suite position.
`TestImpactTremorsGoesBeforeTheGoblin` fails with the switch off.
