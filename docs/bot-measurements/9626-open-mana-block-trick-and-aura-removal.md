# Open mana: a block's trick and a buff Aura's removal (#9626, S75)

Two look-ahead reads (#8362, ADR 0247 §3) of an opponent's open mana that were
flat guesses or unpriced, found by look15's #9545 audit. Both are built,
unit-tested and measured. **Both are neutral and ship off**, per the issue's
done-when. `heuristic-with:BlockTrickSeen` and `heuristic-with:AuraRemovalRisk`
seat them.

This was look17's `feat/bot-r11-look17-1`, RETURNED from the roll-up for a
conflict in `trickRisk` with look12-1's seen-hand read (#9257,
`Config.BlockTrickReadsSeenHand`), and is rebased by bot363 onto develop
`5f8c1580b` (roll-up 180) as `feat/bot-r11-bot363-2`. look15-1 is on develop
already, `AttackTrickRisk` off. How the two block reads combine: a pump the bot
has *seen* in the attacker's hand is knowledge, and keeps #9257's window and
share; a hand with no seen pump is read from the tricks the seat has *shown*
(`blockTrickShare`). With `BlockTrickSeen` off, `blockTrickShare` is the flat
`BlockTrickShare`, the same as #9257's unseen case, so the shipped heuristic
plays as develop does. Section 4 is the re-measurement on that develop.

## 1. Block side: `Config.BlockTrickSeen` (`block_trick_seen.go`)

`trickRisk` (`block_trade.go`, #6797) charges a blocker that survives by one
point a flat `BlockTrickShare` (0.25) of itself. It does that whenever the
attacker's controller has a card and a land open, with no colour check. With
the switch on, two things change:

- The charge needs `mayHoldPump`: the controller has an open source of a pump
  colour (G, W, R or B) that its commanders allow. Otherwise there is no charge.
- The chance is `seenTrickChance`: `1 − (1 − q)^hand`, where
  `q = AttackTrickCardShare + AttackTrickSeenShare·min(seen, AttackTrickSeenMax)`.
  This is the chance `attack_trick_seen.go` gives the attacking side, read from
  the same per-game memo, `noteTricks`.
- A prowess attacker keeps the flat share, because any spell grows it.

| test | what it holds |
|---|---|
| `TestBlockTrickSeenReadsShownTricks` | Hill Giant 3/3 into Yawgmoth 2/4 (survives by one), the attacker holding 3 cards with Mountains open. The flat share refuses the block. With the switch, the block is taken with no trick shown and refused with two Giant Growths in the graveyard. Behind Islands only, the block is taken (no pump colour). |
| `TestBlockTrickSeenKeepsProwessFlat` | a prowess attacker behind Islands is still refused |
| `TestABlockOnePumpFromDyingRisksATrick` | unchanged (prowess) |

A lone blocker that loses nothing is a free block (`BlockFreeSurvivors`,
#7235) and skips `trickRisk` unless the attacker has prowess. So the tests turn
that exemption off, and in games the charge bites mostly on gang blocks. An
instrumented build (not committed) logged the window on curated seeds
1000–1003 (24 games): 466 reads at the flat share by the baseline seats. The
switch's seats made 196 reads with no pump colour open (no charge) and 268 at
the seen chance, all with no trick seen, between 0.010 and 0.068.

## 2. Aura side: `Config.AuraRemovalRisk` (`aura_removal_risk.go`)

Some buff Aura casts are charged the cast's worth (the Aura's resolved value
plus its host price) times the chance an opponent answers the host in response.
That applies to a buff Aura (`Purpose.Aura: benefit`) cast from hand at the
bot's own creature, in its own main phase. Each opponent's chance is read like
`counterChance`:

- zero for a seat with no card in hand or no mana open;
- otherwise `1 − (1 − q)^hand`, where
  `q = 0.02 + 0.06·min(seen, 3)` and `seen` is the instant removal that seat
  has shown this game: an instant that declares `answers: remove` (bounce
  included), read from graveyards by owner and from the stack by caster.

The chances combine as the chance that at least one seat answers. The base is
about two instant answers in a 99-card deck. A host with shroud, hexproof or
protection is exempt, and so is an Aura that saves itself (umbra or totem
armor, or a triggered row that returns it to its owner's hand, as Rancor's
does). The cast waits only as any lower price makes it wait. Nothing makes it
hold for a tapped-out turn; the issue suggests that as an option.

`TestAuraRemovalRiskCharges` covers these cases:

- two cards and a Plains open: charged `4·(1 − 0.98²)`;
- two Swords to Plowshares shown: charged `4·(1 − 0.86²)`;
- tapped out, no cards, a hexproof host, Rancor, Snake Umbra, another seat's
  turn, or the switch off: charged nothing.

## Head to head

`boteval strength --current heuristic-with:<Switch> --baseline heuristic
--seed 1000 --no-suite --no-tally` on this branch (develop `8a659e1f4c` plus
look15-1 and this change). Each deal is played in both seatings. The precon
row leaves out the Duskmourn table, which overflows the stack on develop
(#9584, fixed on `feat/bot-r11-look16-1`). The two precon tables that hold a
trick (lcc, m3c) are in it.

| switch | tables | games | on | off | share | 95% CI | Elo | same policy won both seatings (on / off) | split |
|---|---|---:|---:|---:|---:|---|---:|---|---:|
| BlockTrickSeen | curated, 48 deals | 288 | 144 | 144 | 50.0% | 44.3–55.7 | +0 (−40 to +40) | 0 / 0 | 144 |
| BlockTrickSeen | precon, 5 tables, 16 deals | 160 | 79 | 81 | 49.4% | 41.7–57.0 | −4 (−58 to +49) | 0 / 1 | 79 |
| AuraRemovalRisk | curated, 48 deals | 288 | 145 | 143 | 50.3% | 44.6–56.1 | +2 (−38 to +42) | 1 / 0 | 143 |
| AuraRemovalRisk | precon, 5 tables, 16 deals | 160 | 80 | 80 | 50.0% | 42.3–57.7 | +0 (−54 to +54) | 0 / 0 | 80 |

There were 0 stalls and 0 draws. BlockTrickSeen changed no curated deal's
result, though it fires hundreds of times a table: a block that the charge used
to refuse is rarely the one that decides a game. AuraRemovalRisk's only curated
change is one boros-voltron deal (20 against 19 wins holding it). The arena's
buff Auras are few, and its seats show little instant removal.

## Suite

`boteval strength --no-games`, with `--current` set to `heuristic`,
`heuristic-with:BlockTrickSeen` and `heuristic-with:AuraRemovalRisk`, gives the
same result for all three: 2787 of 2975, with 0 new misses in every area.
`judged` is 2377 of 2565.

## Verdict

Neither beats noise, and no judged window has shown the miss either one
removes. Both ship off and are written up here: the issue's second exit for
each part. The block side's flat 25% stays. It is too high for these decks on
paper, but in games it costs nothing that the measurement can see.

## Against the pin

`boteval strength --seeds 8` on this branch (curated tables, 48 games): **31 of
48, 64.6% (CI 50.4–76.6), Elo +104 (+3 to +206)**. The same policy won both
seatings in 9 deals (current 8, pin 1), and 15 split. Both switches are off,
so this is develop's own figure.

## 4. Re-measured on develop `5f8c1580b` (roll-up 180, bot363)

After the rebase, each switch against today's heuristic, `boteval strength
--tables curated --seeds 4` (24 games each, lockstep, rotated, the same deals
for both):

| current | baseline | wins | share (95% CI) | pairs: same policy won both / split |
|---|---|---:|---|---|
| `heuristic-with:BlockTrickSeen` | `heuristic` | 12 / 24 | 50.0% (31.4–68.6%) | 0 / 12 |
| `heuristic-with:AuraRemovalRisk` | `heuristic` | 12 / 24 | 50.0% (31.4–68.6%) | 0 / 12 |

Still neutral, so both stay off. With them off the branch plays move for move
as develop, so its suite and pin figures are develop's.
