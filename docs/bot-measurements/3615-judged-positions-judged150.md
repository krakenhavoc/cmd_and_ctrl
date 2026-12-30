# Judged positions, judged150 (#3615, S75)

64 all-heuristic games on develop `5f8c1580bd` (roll-up 180): 40
**four-seat** Commander games and 24 **heads-up** Commander games. Every
table ran `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log --decision-log-mode all
--decision-log-max-mib -1 --no-tally`, with `GOMAXPROCS=1` and decks from
the `work/s82-cards` dump. The dump's 35 `reversible_card` printings were
flattened to their front face, its 2,411 art-series rows dropped and its
27 doubled `X // X` names cut. The tables were dealt from the 32 precon and
wide decks with a seeded shuffle (seed 150). No earlier round used seeds
1505xxxx. There were 0 stalls, 0 rejected moves and 0 fallbacks across
110,329 decisions. Nothing was dropped from the decision logs, and every
game was decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| F1 | 15050100–103 | mkc-deadly-disguise 1, otc-quick-draw 0, mkc-blame-game 0, mardu-vampires 3 | 8–13 |
| F2 | 15050200–203 | blc-squirreled-away 3, mkc-deep-clue-sea 0, lcc-ahoy-mateys 1, blc-family-matters 0 | 12–17 |
| F3 | 15050300–303 | otc-most-wanted 1, golgari-reanimator 1, lcc-veloci-ramp-tor 1, selesnya-tokens 1 | 11–20 |
| F4 | 15050400–403 | atraxa-superfriends 3, otc-grand-larceny 0, blc-animated-army 0, jund-landfall 1 | 9–24 |
| F5 | 15050500–503 | m3c-graveyard-overdrive 0, mkc-revenant-recon 3, lcc-explorers-of-the-deep 0, dimir-ninjas 1 | 9–20 |
| F6 | 15050600–603 | blc-peace-offering 1, m3c-eldrazi-incursion 0, dsc-endless-punishment 3, dsc-death-toll 0 | 8–19 |
| F7 | 15050700–703 | m3c-tricky-terrain 1, azorius-counters 1, lcc-blood-rites 2, dsc-miracle-worker 0 | 10–18 |
| F8 | 15050800–803 | dsc-jump-scare 2, m3c-creative-energy 1, group-hug 0, otc-desert-bloom 1 | 10–20 |
| F9 | 15050900–903 | lcc-blood-rites 0, blc-family-matters 1, lcc-explorers-of-the-deep 0, dsc-endless-punishment 3 | 10–12 |
| F10 | 15051000–003 | otc-grand-larceny 1, dimir-ninjas 1, m3c-creative-energy 0, lcc-veloci-ramp-tor 2 | 10–15 |
| H1 | 15051100–103 | lcc-blood-rites 1, dsc-death-toll 3 | 9–14 |
| H2 | 15051200–203 | otc-grand-larceny 1, golgari-reanimator 3 | 9–13 |
| H3 | 15051300–303 | mkc-revenant-recon 1, otc-most-wanted 3 | 9–13 |
| H4 | 15051400–403 | dsc-miracle-worker 4, m3c-tricky-terrain 0 | 8–12 |
| H5 | 15051500–503 | blc-family-matters 1, blc-animated-army 3 | 8–10 |
| H6 | 15051600–603 | otc-quick-draw 0, lcc-explorers-of-the-deep 4 | 8–13 |

## The random sample: 128 decisions, 0 clear misses

A seeded sample (seed 150) drew 2 windows per game from rounds 4–12 where
the deciding seat had at least two distinct real moves (not passes or
mana). Each window was judged against the board, the deciding seat's hand
and command zone, and the priced candidates. In 79 the pick was the top
price. The other 49 were instants held for an opponent's turn, a plan
whose later member was the top price, or picks under 2 apart.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| four-seat | 80 | 0 | 0–4.6% |
| heads-up | 48 | 0 | 0–7.4% |
| **all** | **128** | **0** | **0–2.9%** |

judged149's sample was 0 of 68 (0–5.3%), judged147's 0 of 80 (0–4.6%) and
judged146's 0 of 96 (0–3.8%). All the intervals overlap.

## The scans

1. The losing seats' last three rounds: every window where the pick sat
   more than 3 below the window's top price, and every pass with a real
   move priced above 2. That gave 1,203 windows (973 four-seat, 230
   heads-up) in 131 groups (one seat, one top card, one game). Nearly all
   were instants held for an opponent's turn.
2. For each group whose top was priced above 5, whether the seat ever
   cast that card before it died: 23 groups never did. Each was read.

| issue | position | outcome |
|---|---|---|
| **#10246** (new, tier 2): the bot's own "you may pay" trigger takes the mana it held for instant removal | Seed 15050101 (F1), round 8, seq 1707. heuristic1 (mkc-deadly-disguise, 9 life, facing nine Vampires) kept {2}{G} open for Beast Within through both main phases ("hold up: 3 mana for Beast Within (+6.19) over cast permanent (+4.15)"). In its end step it paid Killer Service's {2} for a 4/4 Rhino at the default yes. Beast Within was never cast, and the seat died in round 9 | **fixed** (`feat/bot-r11-judged150-1`) |
| **#10250** (new, tier 1): a mana rock that is a held instant's only colour reads as spare | Seed 15050702 (F7), round 13, seq 2925. heuristic1 (dsc-miracle-worker, 18 life, every land tapped) sacrificed Commander's Sphere to draw (+0.70) with Pongify (+7.79 at a 12/12 Hydra Broodmaster) in hand. Thought Vessel's {C} was left, which can't pay {U}. Still missed on develop `71ec789d6` | **fixed** (`feat/bot-r11-judged150-2`) |
| **#10247** (new, tier 3): an instant held through an opponent's wheel | Seed 15051601 (H6), round 11, seq 737. heuristic1 (otc-quick-draw, 13 life) held Reality Shift (+14.52 at Genesis Hydra) with the opponent's Memory on the stack. Memory shuffled it away, the Hydra attacked, and the seat chump-blocked. The stack item declares nothing about hands | filed |

That's 3 wrong windows from 3 causes in 64 games, **0.05 a game**: 2 in
40 four-seat games and 1 in 24 heads-up games. judged149 had 0.05,
judged147 0.03 and judged146 0.08.

**Looked at, not filed:**
- **Seed 15050803 (F8), round 8, seq 1497.** At 18 life, m3c-creative-energy
  cast Hideous Taskmaster on a lethal line that knocked out heuristic2
  (+7.80 as a cast), over Austere Command (+49.86, "it stops the attack
  that kills me next"). It died two rounds later. The lethal-line rule
  working as designed. Marginal.
- **Seed 15050401 (F4), rounds 12–14.** otc-grand-larceny at 2 life held a
  stolen Deadly Rollick (+79.88 at Avenger of Zendikar) for 33 windows,
  then cast it in Avenger's controller's beginning of combat. Not a miss.
- **Seed 15051203 (H2), round 11, seq 717.** At 2 life, otc-grand-larceny
  cast Damnation over the stolen Beast Within. Not a miss.
- **Seed 15051103 (H1), round 12.** lcc-blood-rites held Swift End, then
  cast Fumigate on a +51.80 plan. Not a miss.
- **Seed 15050101 (F1), round 10, seq 2158.** otc-quick-draw cast Talrand
  over Reality Shift (+33.47), with Reality Shift in the same plan. Not a
  miss.
- **Seed 15050100 (F1), round 7.** A Stella Lee exile (Abrade) was held:
  its permission lasts until the end of the bot's next turn. Not a miss.

## The fixes

**#10246, `feat/bot-r11-judged150-1`.** `own_payment_held.go` and one call
in `choices.go`, beside `taxAgainstRemoval`. On its own turn, after the
first main phase, the bot's own mana "you may pay" whose payment leaves
instant removal in hand uncastable is weighed against that removal. The
removal is priced at `holdRemovalShare` of its best cast at an opposing
creature, as `taxAgainstRemoval` prices it against an opponent's tax. The
payment is priced at the creature tokens its prompt's row declares
(`tokenBodyValue` each), and the bot declines when the removal is worth
more. A row that declares nothing the bot can price keeps the default yes.
It is gated with `taxAgainstRemoval` under `Config.TaxKeepsRemoval`; there
is no new Config field, because `config_*` belongs to the pricing lane
(bot360). At the judged window the rule reads "keep the mana for Beast
Within on their turns (+6.19) over the payment (+4.18)": the same +6.19 the
bot's two main-phase hold-ups gave the card.

**#10250, `feat/bot-r11-judged150-2`.** `rockHoldsInstants`
(`spare_rock_instants.go`, #7276) also holds a rock when an instant or
flash card in hand is payable with the open mana and not without the rock
(`rockHoldsAColour`, `canPay` on the card's cost). Before, it compared only
the mana count, so a rock that was the only source of a colour read as
spare.

For each head to head, a local measurement-only field gated the change
(`ZZOwnPayment`, `ZZRockColour`, never committed) and was seated as
`heuristic-without:<field>`.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3055 positions with
this round's two):

| | develop `71ec789d6` | `judged150-1` | `judged150-2` |
|---|---|---|---|
| all | 2870 / 3057, **2 new misses** (`judged-2988ac82-1707-s1`, `judged-09525113-2925-s1`) | 2871 / 3057, 1 new miss (`judged-09525113-2925-s1`, -2's) | 2871 / 3057, 1 new miss (`judged-2988ac82-1707-s1`, -1's) |
| judged | 2443 / 2630 | 2444 / 2630 | 2444 / 2630 |

Each branch carries only its own position, so on either branch alone the
suite has no new miss.

**Head to head for #10246** (`ZZOwnPayment`, built on develop `5f8c1580bd`):
two seats with the change against two without, each deal in both
seatings (two runs with the seats swapped, same seeds), lockstep,
`--oracle-text`, turn budget 40.

| table | seeds | games | with the change | share (Wilson 95%) |
|---|---|---|---|---|
| A: mkc-deadly-disguise, otc-quick-draw, mkc-blame-game, mardu-vampires | 15060100–115 | 32 | 16 | 50.0% (33.6–66.4%) |
| B: blc-family-matters, mkc-deadly-disguise, dsc-death-toll, selesnya-tokens | 15060200–215 | 32 | 16 | 50.0% (33.6–66.4%) |
| C: mkc-deadly-disguise / lcc-blood-rites | 15060300–315 | 32 | 16 | 50.0% (33.6–66.4%) |
| D: mkc-deadly-disguise / otc-grand-larceny | 15060400–415 | 32 | 16 | 50.0% (33.6–66.4%) |
| **all** | | **128** | **64** | **50.0% (41.5–58.5%)** |

All 64 deals split, and there were 0 stalls: no game reached a window
where the rule changes the answer. Replaying seed 15050101 with decision
logs, develop `71ec789d6` pays Killer Service at seq 1707 as the logged
game did. The branch declines ("may pay: keep the mana for Beast Within on
their turns (+6.19) over the payment (+4.18)") and casts Beast Within at
Legion Lieutenant in mardu-vampires' round-9 attack (seq 1832).
mardu-vampires still wins, in round 10 instead of 11.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals):

| | develop `71ec789d6` | `judged150-1` |
|---|---|---|
| wins | 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 / 9 | the same 24 games, the same winners on the same turns |

**Tests**: `TestOwnPaymentGain` (heuristic, fixed values) and
`TestOwnPaymentKeepsRemovalManaPosition10246` (suite; with
`TaxKeepsRemoval` off it pays, as the logged game did) pass with
`-count=20`. The suite test fails on develop. `TestRockHoldsAColour` and
`TestRockHoldsAColourPosition10250` are -2's, with the same checks.
