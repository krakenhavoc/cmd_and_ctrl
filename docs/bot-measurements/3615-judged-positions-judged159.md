# Judged positions, judged159 (#3615, S75)

24 all-heuristic **four-seat** Commander games on develop `de54fd58e`
(roll-up 199). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's 35
`reversible_card` printings were flattened to their front face, its 2,411
art-series rows were dropped, and its 27 doubled `X // X` names were cut
to one. The six tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 159). No earlier round used seeds 1591xxxx–1596xxxx.
All 24 games ended `last_standing`, with 0 stalls, 0 rejected moves and 0
fallbacks across 54,912 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 15910000–003 | m3c-tricky-terrain, golgari-reanimator, dsc-death-toll, dsc-endless-punishment | dsc-endless-punishment 3, golgari-reanimator 1 | 11–15 |
| F2 | 15920000–003 | blc-family-matters, mkc-revenant-recon, otc-grand-larceny, mardu-vampires | mardu-vampires 3, mkc-revenant-recon 1 | 8–13 |
| F3 | 15930000–003 | blc-squirreled-away, mkc-deep-clue-sea, lcc-explorers-of-the-deep, m3c-eldrazi-incursion | blc-squirreled-away 2, lcc-explorers-of-the-deep 2 | 9–17 |
| F4 | 15940000–003 | jund-landfall, blc-peace-offering, otc-quick-draw, m3c-graveyard-overdrive | otc-quick-draw 2, blc-peace-offering 1, m3c-graveyard-overdrive 1 | 11–17 |
| F5 | 15950000–003 | dsc-jump-scare, otc-most-wanted, blc-animated-army, azorius-counters | otc-most-wanted 2, blc-animated-army 1, dsc-jump-scare 1 | 12–14 |
| F6 | 15960000–003 | lcc-blood-rites, lcc-veloci-ramp-tor, selesnya-tokens, m3c-creative-energy | selesnya-tokens 4 | 9–22 |

## Method: decisive turns

As judged157 and judged158 did: the decisive turns are each losing seat's
last two rounds and the winner's last round. That is 2,314 priced
windows. Three scans picked windows to
read in full, with the board, the deciding seat's hand and command zone,
every seat's life, the top prices and the turn's log:

1. a pass while a real move was priced above +4, with no hold or wait as
   the reason;
2. a pick more than 4 below the window's top price, with no plan, hold,
   wait or kill as the reason;
3. every block window where the unblocked attackers' power was at least
   the defender's life and the pick was no block.

They flagged 16 windows (12 from the first two, 4 from the third). Beside them, every one of the 72 seat deaths was
read from its last lines: what killed it, and for the 22 seats that died
in a combat they had blockers for, the blocks against the best blocks on
offer. Each non-combat death was read for a seat whose own last move took
its own life. `boteval redecide` replayed the window explained below, and
the replay matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10360** (new, tier 2): Path to Exile at a summoning-sick Trostani for a commander hit the bot then doesn't make | `judged-b22a1164-1590-s0`. Seed 15960001 (F6, game 2), round 9, seq 1590. m3c-creative-energy on 10 life, with Satya, Aetherflux Genius (3/5) its only creature, cast Path at Trostani, Selesnya's Voice (+1.16) while Path at the tapped Wurmcoil Engine (+6.69) was held. `openedRelease` credited Trostani's cast +7.86, all of it `commanderTrackOpened` (#7715): Trostani was the one creature able to block Satya. That kept KeepBestPick (#9038) from moving the cast to Wurmcoil. Then the attack reserve kept Satya home, the bot attacked nobody, Trostani went back to the command zone, and the bot died later in round 9, to the next seat's attack | **fixed** (`feat/bot-r11-judged159-1`) |
| **#10362** (new, tier 2): Gleeful Arsonist's hit on a noncreature cast isn't priced | Seed 15910003 (F1, game 4), round 9, seq 1834. dsc-death-toll on 1 life cast Deluge of Doom (`plan: Deluge of Doom → Guardian Project`, +26.95) into an opponent's untapped Gleeful Arsonist (2 power) and died to its cast trigger. Carrion Grub or a pass kept it alive. Only Kaervek's row declares a per-cast punisher (#8273); the Arsonist declares none | filed: it needs a catalog `Purpose` shape for a hit on the caster |

That's **2 wrong windows from 2 causes in 24 games (0.08 a game)**, both in
four-seat games. That's in line with judged151–158.

**Looked at, not filed:**
- **Seed 15920002 (F2), round 6.** otc-grand-larceny on 12 life held
  Stroke of Midnight (an instant, from exile) for an opponent's turn and
  cast Cruel Celebrant and Nighthawk Scavenger. That's #10146's hold-up
  price.
- **Seed 15920000 (F2), round 13.** blc-family-matters on 41 life with
  eleven 1/1 Citizens faced 69 power. It chumped Yahenni, Edgar Markov and
  three Vampires, and the unblockable Malakir Bloodwitch plus Vito's
  lifelink drain killed it. No block line lived.
- **Seed 15940000 (F4), round 10.** blc-peace-offering on 32 life faced 48
  power, all with trample from Garruk's Uprising. Its four blockers could
  save at most 15, so 33 got through either way.
- **Seed 15910000 (F1), round 13.** m3c-tricky-terrain on 10 life cast
  Arcane Denial, took 6 from Giggling Skitterspike's attack trigger, and
  died in its next upkeep and draw step to Spiteful Visions. It was the
  Skitterspike's damage, not a draw of its own choosing.
- The other flagged windows were orderings where the bigger move was still
  made in the same turn: Lord Windgrace's loot before the land drop (4),
  Professor Onyx's +1 before a lethal Gray Merchant (`LoyaltyBeforeCast`),
  Sol Ring before End-Raze Forerunners (a two-turn plan), a seat on 1 life
  keeping its mana for Deluge of Doom after combat (2), and High Fae
  Trickster held for the end step before the bot's turn. The three other
  no-block flags were the final "Done blocking" after blocks already
  declared.
- None of the 22 deaths in a combat with blockers on offer had a block
  that lived. For 18, even an upper bound (every blocker stopping its
  attacker's whole power) left the seat dead. The other four were read in
  full: trample from Garruk's Uprising (seed 15940000), a 3-life seat whose
  one flying blocker faced two fliers (seed 15950002), 13 saved of 23 on 9
  life (seed 15950000), and a forestwalking Chatterfang (seed 15930000).

## The fix

**#10360, `feat/bot-r11-judged159-1`.** New `Config.OpenedTrackMeetsReserve`
(`cmdr_track_reserve.go`, `config_lethal.go`): `commanderTrackOpened`
opens nothing for a commander that `decideAttack`'s reserve would keep
home. It makes the same test `decideAttack` makes before it prices an
attacker: below ReserveLife with an opposing creature out, AttackReserve
bodies (less `reserveGuardsNothing` and a teammate's home creatures)
against `reserveBodies`, unless `reserveYields`. Vigilance, a copy that
deals damage as it enters, and an attack trigger that untaps the commander
still count, as `decideAttack` lets those attack. So does a hit that ends
the commander-damage track. Off is `heuristic-without:OpenedTrackMeetsReserve`.

In `judged-b22a1164-1590-s0` the branch keeps Path and cracks Commander's
Sphere instead (+0.70). That's what the bot did with its mana that turn
anyway.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3080 positions
with this branch's one):

| | `judged159-1` | `judged159-1`, `heuristic-without:OpenedTrackMeetsReserve` | develop `de54fd58e` (3080 positions) |
|---|---|---|---|
| all | **2895 / 3081, 0 new misses** | 2894 / 3081, 1 new miss (`judged-b22a1164-1590-s0`) | 2894 / 3080, 0 new misses |
| judged | 2465 / 2651 | 2464 / 2651 | 2464 / 2650 |

There are 186 known misses in each, unchanged. Rebased on develop
`c96eb9f1e` (roll-up 200, 3081 positions with judged158's), the branch is
**2897 / 3082 with 0 new misses**, and 2896 / 3082 with 1 new miss (this
branch's position) with the switch off. 185 known misses in both.

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `de54fd58e` and `judged159-1`
play **the same 24 games, with the same winners on the same turns**.
That's 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 /
9, 0 stalls.

**Head to head for #10360** (`heuristic-without:OpenedTrackMeetsReserve`):
two seats with the change against two without, on three of this round's
tables. Each deal was played in both seatings (two runs with the seats
swapped, same seeds), with `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text`.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| F6's decks (m3c-creative-energy's Satya) | 15903100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| F2's decks | 15903200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| F5's decks | 15903300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **72** | **36** | **50.0% (38.7–61.3%)** | **0 / 0 / 36** |

In every deal the same deck won on the same turn in both seatings, with 0
stalls: the change was inert there. It fires only when a removal's sole
pick is the one blocker of a commander the reserve keeps home, on a seat
below ReserveLife. Neither run can show a gain at this size, and neither
shows a regression. Replaying seed 15960001 itself (F6's decks, the same
chairs) on the branch, the game leaves the log at seq 1590: the bot cracks
Commander's Sphere and keeps Path. Wurmcoil dies to another seat's Patron
of the Vein, the bot exiles Brash Taunter with Path in round 10, and it
dies at −3 in round 10 instead of round 9. Lcc-blood-rites wins that game
instead of selesnya-tokens.

**Tests:** the full `go test ./...` passed on develop `de54fd58e`: 101
packages ok, exit 0 (`go test -p 3 -timeout 170m ./...`, local Go 1.27.5,
since Docker isn't up). A first run beside the arena games failed
`botarena` on two wall-clock stalls (2 minutes at turn 1 and 2) and lost
two compiles to the memory limit. The rerun, with nothing else on the
box, is the one reported. On the branch, `go test ./internal/aiseat/...
./cmd/boteval/... ./internal/docsguard/...` passed, and after the rebase
on `c96eb9f1e` the `aiseat/heuristic`, `aiseat/suite` and `docsguard`
tests passed again. The two new tests
(`TestPathWaitsWhenTheReserveKeepsSatyaHome`,
`TestTheReserveIsWhatClosesTheTrack`) are fixed tables, not randomized,
and pass with `-count=20`. `go vet` is clean, and `golangci-lint run
--new-from-rev origin/develop ./internal/aiseat/heuristic/` reports 0
issues. The branch merges cleanly with the queued `data190-1` and
`own-dmg-1`.
