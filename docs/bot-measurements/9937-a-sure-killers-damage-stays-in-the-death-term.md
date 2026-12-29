# A sure killer's damage stays in the death term (#9937, S75)

`Config.CrackSkipsSureKillers` (`crack_sure_killer.go`; off =
`heuristic-without:CrackSkipsSureKillers`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_block.go`, after `CrackBackFocus`.
It came out of bot297's audit of the bot as the table's target: its blocks,
holds, whom it hits back and when it races.

**What changes.** `crackFocusCost` (#8135) prices the crack-back twice: the
chance that the opponents who swing at the bot kill it, and the pooled swing's
expected damage on the life curve. An opponent whose attackers that nothing at
home can block deal the bot its life on their own is in both. Where it swings
at the bot, the bot is dead, and the death term prices that. Where it doesn't,
its damage is zero. Its share of the expected damage still moved the bot down
the life curve into the danger zone, so each home blocker's `keepValue` grew
with damage it can't stop. With the switch on, those attackers are left out of
the expected damage on both sides of `keepValue`'s comparison and the wide
swing's (`crackFocusDelta`). The death term is unchanged.

In seed 29700300 (develop `fbb733bd6`, curated table 3), round 6, Gruul
Counters was on 11 life and had been attacked by two seats since its last
turn. Seat 1 had six 2/2 flying Drakes, 12 damage that the Gruul board
(no flier, no reach) can't block. Grumgully, Voracious Hydra and Bristly Bill
each read `needed at home −1.59`, so all three stayed home, and the Drakes
killed the bot the next round. On the branch the same view reads Grumgully
`needed at home −0.15` (+0.79), and it attacks the seat whose blockers can't
profit.

**The first cut was too wide.** It read a sure killer from the crack-back's
own per-seat swing. That read is pessimistic: it adds pumps and growth, and
removes blockers an opponent's rows can tap. So it also called kills that the
bot's blockers can still stop. It cost 8 judged suite positions that keep
blockers home, such as `judged-f5291767-2757-s2` (Loki at 2 life against the
Wolves). The rule now counts only attackers that no creature at home can
block, and leaves out infect.

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:CrackSkipsSureKillers --no-suite` on the branch, with
lockstep, rotation, turn budget 60, and each deal played in both seatings:

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1023 | 144 | 73 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 of 72 (on 1) | 0 |
| precon, seeds 1000–1007 | 96 | 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 0 of 48 | 0 |
| **all** | 240 | 121 | 50.4% | +3 | 1 of 120 | 0 |

A focused seat facing lethal unblockable power while holding ground blockers
is rare on these tables, so the switch moves few games.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%,
38.8–75.5), Elo +58, 0 stalls. Develop `fbb733bd6` played the same 24 games,
with the same winner on the same turn. The suite is 2804 of 2993 with 0 new
misses, the same as develop.

**Kept** because it removes a double count with a clear wrong decision behind
it. The games are neutral, and the suite has no new misses.
