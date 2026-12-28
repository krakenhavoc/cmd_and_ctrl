# A goad pick spares the teammate (#8731, judged108)

Branch `feat/bot-r11-judged108-1`, on develop `405d94044` (roll-up 132).
Switch: `Config.GoadSparesTeammate` (`goad_teammate.go`, read in
`goadTargetsValue`, `ward_targets.go`).

## Where it came from

The judged108 round played all-heuristic Two-Headed Giant, Emperor and
four-seat precon games on develop `405d94044`, judging team attacks, blocks
and picks. Settings were `--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text --turn-budget 40` and `GOMAXPROCS=1`,
with decks from the `work/s82-cards` dump (35 `reversible_card` printings
flattened to their first face).

At 2HG, a scan of every pick whose reason was `goad the biggest body` found
three that went at the picker's teammate:

| seed, round, seat | source | pick |
|---|---|---|
| 10800000 r7 s1 | Hot Pursuit's enters trigger, "target creature an opponent controls" | the teammate's Don Andres, the Renegade (7.9, over Satya at 7.15) |
| 10800001 r7 s0 | Nelly Borca's attack trigger, "suspect target creature" | the teammate's Blaster Hulk |
| 10800403 r8 s0 | Nelly Borca's attack trigger | the teammate's Redemption Choir |

`goadTargetsValue` priced any creature the bot doesn't control by its whole
body, as the attack the goad turns away from the bot. A teammate's creature
never attacks the bot (CR 102.3), so the goad turns nothing away. It only
makes the team's creature attack each combat, and a suspected one can't block
for the team (CR 701.60c). With the switch on, a teammate's creature is priced
through `targetsValue` (`cardTargetValue`'s team branch,
`OwnPermanentTarget`), as the bot's own creature is.

Hot Pursuit could be pointed at the teammate at all because of an engine
bug: `effects.OpponentControls()` is "not you", so it is filed separately as
#8732. Nelly Borca's "target creature" is legal on anyone.

## Tests

`TestAGoadPickSparesTheTeammatesCreature` (`goad_teammate_test.go`): Nelly's
suspect at a 2HG table takes the other team's 3/3 over the teammate's 7/7.
With the switch off it takes the 7/7. At a free-for-all table seat 1 is an
opponent, and the 7/7 is the pick either way.

## Measurements

**The windows, replayed** (the same tables and seeds, develop against the
branch):

| table | develop | branch |
|---|---|---|
| lcc-ahoy-mateys, otc-grand-larceny / mkc-blame-game, m3c-creative-energy, seeds 10800000–001 | 3 goad picks, 2 at the teammate (Don Andres, Blaster Hulk) | 3 goad picks, 0 at the teammate (Satya, Gonti). Both games have the same winner on the same turn |
| blc-animated-army, otc-quick-draw / lcc-veloci-ramp-tor, mkc-deadly-disguise, seeds 10800400–403 | 2 goad picks, 1 at the teammate (Redemption Choir) | 1 goad pick, 0 at the teammate (Thrashing Brontodon). 10800400–402 are unchanged. In 10800403, team 2 wins on turn 14, where develop had team 1 winning on turn 15 |

**Head to head**, 2HG, `heuristic` ×2 against
`heuristic-without:GoadSparesTeammate` ×2. Every deal was played in both
seatings (the teams' specs swapped), `--rotate`, 16 seeds a table:

| table | seeds | switch on wins | Wilson 95% | same policy won both seatings |
|---|---|---:|---|---|
| lcc-ahoy-mateys, otc-grand-larceny / mkc-blame-game, m3c-creative-energy | 10810000–015 | 16 / 32 | 33.6–66.4% | 0 on, 0 off, 16 split |
| blc-animated-army, otc-quick-draw / lcc-veloci-ramp-tor, mkc-deadly-disguise | 10810100–115 | 16 / 32 | 33.6–66.4% | 0 on, 0 off, 16 split |
| **both** | | **32 / 64** | 38.1–61.9% | 0 / 0 / 32 split |

Every deal is split, so the seat decides these games, not the switch. The
pick is rare: a goad or suspect source at a team table.

**`boteval strength --tables curated --seeds 4`** against the pin
`7f9090ce8b6f`: 14 / 24, 58.3% (38.8–75.5%), Elo +58, the same as develop.
The curated tables are free-for-all, where the switch can't fire. The suite
is 2762 / 2956 on both develop and the branch (judged 2358 / 2552), with 0
new misses.

## Checks

`go test` passes for `./internal/aiseat/...`, `./internal/botarena/...`,
`./cmd/boteval/...` and `./internal/docsguard/...`. `go vet` and
golangci-lint are clean on `aiseat/heuristic`.
