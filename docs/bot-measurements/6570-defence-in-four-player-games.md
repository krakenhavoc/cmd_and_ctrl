# Defence in four-player games (#6570, S75)

A pass on blocks and on what an attacking seat leaves home, run beside
the combat pass (#6579, attack pricing). The dump and the three tables
are the second pass's. All runs: develop `d143c7423` (before #6579 and
#6584 merged), four seats,
`--rotate --lockstep`, turn budget 60, 2026-12-14 UTC.

**How seats die.** I reconstructed every elimination in 36 logged
games (seeds 1000–1011 on each table, all four seats `heuristic`) from
the decision logs' game log and boards: 70 deaths, 11 of them
noncombat (drains, Kokusho, Syr Konrad). For each of the 59 combat
deaths I matched the swing that killed the seat against its blockers,
once with what it had untapped and once with the creatures it had
attacked with on its own turn before kept home as well:

| What the seat had against the killing swing | Deaths |
|---|---:|
| no creature at all (most had never had more than one; two lost their board to a wipe or removal between turns) | 10 |
| creatures, but no set of blocks survives, even with its attackers home | 28 |
| a set of blocks that survives only if its last attackers had stayed home | 16 |
| a set of blocks that survives with what it had | 5 |

Of the last five, one was a real misblock (below); the others died to
an unblockable grant (Rogue's Passage) or to life loss after combat
that the count does not see. The bot never declined a block that would
have saved it. The 16 are the crack-back: by deck, izzet-spellslinger
4, orzhov-aristocrats 2, simic-ramp 2, gruul-counters 2, boros-voltron
2, and one each for mono-red-aggro, mono-black-aristocrats,
wubrg-dragons and mono-blue-artifacts. In most of them the board that
killed the seat was bigger on the turn it died than on the turn it
attacked: a haste creature, an anthem or a token maker arrived in
between.

**Measurement.** Each change ran head to head against the same build
with it off (`boteval strength --baseline <variant>`): two chairs each,
every deal played in both seatings, chairs rotating, seeds 2000–2023 on
each table (144 games), and 3000–3023 as well where the first batch did
not settle it. Intervals are Wilson 95% over decided games. In about 70
of every 72 deal pairs each side wins one seating, so the deck or the
chair decides most games and only a large change shows; that is why
each row also carries a direct measure.

| Change | Games | Wins on / off | Direct measure |
|---|---:|---|---|
| `RaceRefusesFreeKills` (kept, #6569) | 144 | 71 / 73: 49.3% (41.3–57.4) | The strength position `bad-attack-392ede8a-2554-s3` now passes. Replayed over the 1,720 attack windows of the 36 logged games, it changes none. A first version that refused every free kill changed 18 (12 turns) and broke the #2310 and #2400 race tests: there the attacker the free block eats is what lets the rest connect, so the refusal now asks whether the swing without it connects for as much now. |
| `BlockLifeCurve` (kept) | 288 | 146 / 142: 50.7% (44.9–56.4); seeds 2000–2023 72 / 72, 3000–3023 74 / 70 | Replayed over the 557 block windows of the 36 logged games, it changes 37 (22 turns). In nearly all of them the bot now chumps the biggest attacker instead of killing a small one: Scurry Oak over a Squirrel, Kokusho over a Spirit, Purphoros over Pashalik Mons. 5 of the 37 change "done blocking" to a chump. The one real misblock in the death count is one of them. Not all of them are clearly better: Purphoros over Pashalik Mons chumps the indestructible Purphoros with Burnished Hart instead of killing Pashalik Mons with Wurmcoil Engine. It is kept because the wins and the pin are level and the misblock it removes cost a game. |
| `CrackBackHold`, margin 5 (dropped) | 288 | 142 / 146: 49.3% (43.6–55.1); seeds 2000–2023 72 / 72, 3000–3023 70 / 74 | In 72 logged games, all four seats on or all off (seeds 1000–1023 on each table, the same deals), deaths the last attackers kept home would have prevented: 16 of 123 combat deaths on, 30 of 120 off (z ≈ 2.1). They moved to swings nothing would have survived (61 vs 51), since a game always has three deaths, and the wins did not move. |

**The crack-back hold, measured and dropped.** It kept an ordinary
attacker home when, without it, one opponent swinging everything at the
seat into what it kept home would deal at least its life less a margin,
and less with it home. Every creature that opponent controls counted,
since tapped and new ones are ready by its turn. A creature that can't
block was neither held nor counted as the old reserve's blocker. Two
margins were tried first against the hold off over seeds 2000–2023:
margin 0 won 73 of 144 (50.7%, 42.6–58.7) and margin 5 won 74 (51.4%,
43.3–59.4). Replayed over the attack windows of the 16 crack-back deaths
in the first 36 logged games, margin 0 held a creature home in 4 of
them and margin 5 in 7. Margin 5 is the row above. Against the pin, on develop `2f84fbed9`,
it won 67 of 144, 46.5% (38.6–54.7). This is the third crack-back hold to cut the deaths it aims at
and leave the wins where they were (pass 3 #6555, #6579). The
hold only chooses which swing kills a seat. The code is not in the tree.

`boteval strength --seeds 24` against the pin (`7f9090ce8`) with the
refusal on: 69 of 144, 47.9% (39.9–56.0), as develop's last measured 69;
the suite 215 of 236, the pin 202.

`BlockLifeCurve` against the pin, rebased onto develop `b8c533d42`:
71 of 144, 49.3% (41.3–57.4), and develop alone on the same deals 71 of
144, the same 25 deal pairs won both ways (12 and 13). The suite is
unchanged: 225 of 243, the pin 202. `heuristic-noblockcurve` seats
today's heuristic with the flat price.

`heuristic-racefreekills` seats today's heuristic with the refusal off.
Reports and decision logs stayed on the cloud machine.
