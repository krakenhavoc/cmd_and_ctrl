# Judged positions, judged139 (#3615, S75)

judged139 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `02bf55c8a` (roll-up 166). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally` with `GOMAXPROCS=1`. The decks came from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their
front face and the art-series rows dropped. No earlier round used seeds 1391xxxx.
T1 is the four Bloomburrow precons together, and T2 to T4 mix decks no round
from judged130 to judged138 put together.

The first run hit the decision log's 256 MiB cap in five games, so all four
tables were played again with `--decision-log-max-mib -1`. All 20 games
replayed with the same winners and round counts, and every log is whole. There
were 0 stalls, 0 rejected moves and 0 fallbacks, and every game ended with one
seat left.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (Bloomburrow precons) | 13910100–104 | blc-peace-offering 3, blc-family-matters 1, blc-animated-army 1, blc-squirreled-away 0 | 7–18 |
| T2 (Duskmourn and Modern Horizons 3 precons) | 13910200–204 | dsc-death-toll 3, dsc-jump-scare 1, m3c-tricky-terrain 1, m3c-eldrazi-incursion 0 | 11–17 |
| T3 (mixed) | 13910300–304 | orzhov-aristocrats 4, boros-voltron 1, dimir-ninjas 0, jund-landfall 0 | 10–16 |
| T4 (mixed) | 13910400–404 | wubrg-dragons 4, mkc-deep-clue-sea 1, mkc-deadly-disguise 0, otc-quick-draw 0 | 10–17 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 139 drew 3 windows per game from rounds 5–9 where the deciding
seat had at least one priced move other than passing, mana or floating mana.
Each window was judged against the board, the hand and the candidates the
heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 1 (seed 13910204, round 9, seq 1632: Harrow, an instant, left uncast at the bot's own end step, +0.55 against a pass. Cast there, its two lands would have been untapped for the next turn) |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 1 |

The windows covered held instants (Chaos Warp, Swords to Plowshares, Utter End,
Pongify, Resculpt, Reality Shift, Withering Torment, Fateful Absence and a flashed
Transcendent Dragon), two-turn plans, Evercoat Ursine's hidden card, Selective
Obliteration's colour, a fight declined, Winter's graveyard exile, trigger
order, Sakashima's Student's copy, discards to hand size, sacrifice outlets and
land drops.

## The scans

- **Stalls and refused moves.** None.
- **Passes at a priced move** in the last two rounds of each eliminated seat
  (60 seats): 30 distinct passes left a move priced at 1.0 or more. Most held
  an instant for an opponent's turn, waited for the main phase, or held a
  Ninja for ninjutsu. Each was read to the seat's elimination. That's where
  this round's miss is.
  - **#10146** (new, fixed, below): seed 13910301, round 9, seqs 2008–2018.
  - **Not a miss.** Seed 13910300, round 15–16: orzhov-aristocrats' Teysa,
    Orzhov Scion put three Vindictive Vampire triggers, doubled by Teysa
    Karlov, on the stack at dimir-ninjas on 3 life. The free Deadly Rollick was
    cast at the Vampire with one trigger left, too late to matter. Ashnod's Altar
    and two Eldrazi Spawn with Teysa Karlov were 4 damage at instant speed
    through the whole round, so a cast in the bot's own turn would have been
    answered by sacrifices too.
  - **Not a miss.** Seed 13910201, round 10: Reality Shift held at Rampant
    Frogantua at 4 life was cast in the next seat's main phase.
  - **Not a miss.** Seed 13910404, round 8: Reality Shift went at The Ur-Dragon
    in its declare attackers step, and the dragon board killed the seat anyway.
- **Killing blows.** I read the last rounds and the killing blow of the six
  seats whose flagged passes held removal (13910100, 13910201, 13910300,
  13910301, 13910302 and 13910404). Apart from #10146, they died to a dragon
  board, an aristocrats drain or a swing that the held card couldn't have
  stopped. I didn't read the other 54 eliminations one by one.

## Against judged136 and judged138

| | judged136 | judged138 | judged139 |
|---|---|---|---|
| games | 20 four-seat, develop `86fd214c9` | 20 four-seat, develop `434f1b261` | 20 four-seat, develop `02bf55c8a` |
| random sample | 60 windows, 0 clear (0–6.0%), 1 marginal | 60 windows, 0 clear (0–6.0%) | **60 windows, 0 clear (0–6.0%)**, 1 marginal |
| targeted scans | 1 wrong window, 1 cause, 0.05 a game | 1 wrong window, 1 cause, 0.05 a game, plus 3 windows of an owner-call cause | **1 wrong window, 1 cause, 0.05 a game** |

The four-seat miss rate is the same as judged136 and judged138, on new tables.
All the intervals overlap. As in both of those rounds, the one miss was
removal held through the window where its pick killed the seat.

## #10146: removal held at an Aurelia whose attack trigger kills the bot

At seed 13910301, round 9, heuristic2 (jund-landfall) was on 6 life beside two
Aurelia, the Law Above: boros-voltron's commander and dimir-ninjas' Sakashima's
Student copy. Each deals 3 damage to each of its controller's opponents
whenever any player attacks with five or more creatures. orzhov-aristocrats
had four Spirits and Elenda, the Dusk Rose. heuristic2 held Beast Within at
Aurelia (+6.90, "hold for an opponent's turn"). After two Smothering Tithe
payments it cast Tireless Provisioner (+3.27, seq 2018) with its last three
mana. holdUp keeps held removal's mana open at half its price (3.45), which
lost to 3.27 and the hold's margin. orzhov-aristocrats attacked with the five,
both Aurelias triggered as attackers were declared, and heuristic2 was
eliminated.

`Config.ReleasePunisherKill` (`punisher_kill_hold.go`) reads the declared
attack-count rows (`Fires: player_attacks`, `AttackersAtLeast`,
`DamageEachOpponent`), which `attack_punisher.go` (#6922) already reads for the
bot's own attacks, for an opponent's next attack. Each opponent with at least a
row's threshold of creatures can set it off. When the rows one opponent sets off
reach the bot's life, and without the pick's rows they don't, removal at the
pick is not held (`hold_removal.go`, one check beside the lethal token engine's
and the seen drain's). The switch is on in DefaultConfig and off in
BaselineConfig.

A first version only gave held removal its full price in holdUp. That kept
Beast Within's mana in the replay, but the bot then held the card through
orzhov-aristocrats' beginning of combat and cast it after the triggers. Removal
in the declare attackers step is too late for an attack trigger. So the kept
version doesn't hold the card at all.

Tests: `punisher_kill_hold_test.go`. The bot is on 6 with three Forests,
Beast Within and a three-mana 5/5, with two Aurelias and a seat with five 1/1s:

- Beast Within is cast at Aurelia. With the switch off, the 5/5 is cast.
- With four 1/1s (no attack sets the triggers off), the 5/5 is cast.
- On 7 life (6 doesn't kill), the 5/5 is cast.

The strength position is `judged-d2d5daa2-2018-s2`: cast Beast Within at Aurelia,
not Tireless Provisioner. The pin misses it too.

### Measurements

| measurement | develop | branch |
|---|---|---|
| strength suite, develop `7e699a831` (roll-up 167) | 2834 / 3021, 0 new misses (187 known). With this round's position, 2834 / 3022 and 1 new miss (`judged-d2d5daa2-2018-s2`) | **2835 / 3022, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:ReleasePunisherKill` | | **32 / 64, 50.0% (Wilson 38.1–61.9%)**, Elo +0: 0 deals won by the switch in both seatings, 0 by off, 32 split. Each side won 13 games holding boros-voltron |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, on develop `02bf55c8a` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | 16 / 24, 66.7% (46.7–82.0%), Elo +120: the same 24 results |
| seed 13910301 replayed | heuristic2 casts Tireless Provisioner, and both Aurelias' triggers eliminate it in round 9 | heuristic2 casts Beast Within at Aurelia in its own main phase (seq 2008) and takes 3 from the other Aurelia. It's still eliminated that combat, by four Spirits on 3 life. boros-voltron wins in round 15, not 13 |

The head to head used T3's decks and curated table 1, which holds boros-voltron
and its Aurelia (`dimir-ninjas, jund-landfall, orzhov-aristocrats,
boros-voltron` and `mono-green-stompy, mono-white-weenie, boros-voltron,
wubrg-dragons`), on seeds 13920000–015, each deal played in both seatings,
lockstep, turn budget 40. There were 0 stalls.

The window is rare: no game of the 64 changed its winner. The fix is kept because
it removes a clearly wrong decision and nothing measured got worse. In the
replay the right cast wasn't enough to save the seat. Without it the triggers
alone were lethal. With it, the seat also needed a blocker for the Spirits.

Games in all: the 20 judged games played twice (the second time with uncapped
logs), 64 head to head, 4 in two replay runs of seeds 13910300–301, and 2 × 24
against the pin, for 156. Every arena and
strength run used `--no-tally`.
