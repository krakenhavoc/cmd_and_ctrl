# Landfall payoffs before a land spell and by the turn's spend (#6765, S75)

`Config.LandfallPayoffBeforeRamp` and `Config.LandfallPayoffBySpend`
(`landfall_first.go`, [bot.md](../bot.md)); `heuristic-oldpayofforder`
turns both off. Found by lands7's land audit.

**The audit.** 176 all-heuristic four-seat games on develop `2fa3864fc`
plus `feat/bot-r11-judged18-1`, 16 on each of the 11 curated, wide and
precon tables (seeds 142000–142015, 142100–142115, … 143000–143015),
`--rotate --lockstep --block-grace 0`, turn budget 60, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
2026-12-22 UTC. Every game had a winner; none stalled. Of 5,608
seat-turns with a land on offer in a main phase, 5 ended with no land
played. 120 windows were judged blind (the judge saw the board, hand,
command zone, oracle text and the legal moves, never the pick): 60
landfall-sequencing windows (a landfall payoff or a land spell on offer
beside a land drop), 40 choices between lands that are not all basics,
and 20 own-turn fetch windows.

| kind | windows | the judge's pick | other | the judge calls the bot's move a clear mistake |
|---|---:|---:|---:|---:|
| landfall sequencing | 60 | 27 | 20 | 13 |
| which land | 40 | 31 | 9 | 0 |
| fetch | 20 | 15 | 5 | 0 |

Every clear mistake is the same family: the land (or a land spell)
before a landfall payoff the turn could cast first. Replayed on this
branch, 4 of the 13 take the judge's pick (Avenger of Zendikar, Omnath,
Locus of Rage, Valakut Exploration, Lotus Cobra) and 4 more of the 20
"other" windows move to it; no window moves away from the judge's pick.
`feat/bot-r11-lands7-2` declares Nissa, Resurgent Animist's landfall
mana, which takes 4 more (rounds 4, 7, 8 and 9 on jund-landfall). The
rest are filed: Mossborn Hydra, Seer's Sundial and Titania, Nature's
Force declare no payoff (#7135); Magus of the Candelabra untaps
untapped lands, most of them opponents' (#7134); and a Ghalta cast that
leaves Craterhoof a mana short is #6724's.

**Measured** (this branch on `feat/bot-r11-judged18-1`, otherwise as
above):

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-oldpayofforder`, curated A, wide jund-landfall, m3c and lcc tables | 143000–143011 | 96 | 50 / 46, 52.1% (42.2–61.8), Elo +14 | 3 / 1, 44 split |
| `boteval strength` against the pin, curated and wide (`--tables all`) | 144000–144003 | 40 | 22 / 18, 55.0% (39.8–69.3), Elo +35 | 7 / 5, 8 split |
| `heuristic-oldpayofforder` against the pin, same deals | 144000–144003 | 40 | 22 / 18, 55.0% (39.8–69.3), Elo +35 | 6 / 4, 10 split |
| strength suite | | 1233 positions | 1076 (judged 711 / 868), 3 more than the base, no new miss | |

37 of the 40 pin games have the same winner and turn both ways; one
flipped each way (curated A seed 144002, second seating, to the pin;
selesnya-tokens' table seed 144000, second seating, to today's). The
games cannot tell; the change is kept for the clear mistakes it removes:
`judged-af32aa6c-300-s1` (Tatyova before Three Visits), and
`judged-41788010-574-s1` (Tireless Tracker before the Plains) and
`judged-7b89f72a-1106-s0` (Tatyova before Nature's Lore) pass and leave
`known-misses.txt`. `TestTatyovaBeforeThreeVisitsPosition`,
`TestLandfallPayoffFirstBySpend` and
`TestLandfallManaPayoffFirstCountsItsOwnMana` fail with their switch
off.

**Nissa, Resurgent Animist's landfall mana** (`feat/bot-r11-lands7-2`,
#7135). Her landfall row now declares `LandfallPayoff{Mana: 1}`, as Lotus
Cobra's does, so `LandfallPayoffFirst` casts her before the land. The
audit's four Nissa windows (jund-landfall seeds 142400 round 4 and 142413
rounds 7, 8 and 9), replayed with the declaration added to their views,
all take the judge's pick. It is a catalog declaration, read only through
the switches above. Against the pin on the wide jund-landfall table,
seeds 145000–145011, 24 games: 14 / 23 decided (60.9%, 40.8–77.8, Elo
+77) with it and the same without it; 20 of 24 games the same winner and
turn, two flips each way. Suite 1076 / 1233 both ways.
