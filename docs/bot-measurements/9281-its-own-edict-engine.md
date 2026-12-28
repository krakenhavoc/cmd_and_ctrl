# Its own edict engine is priced by what it takes (#9281, S75)

`Config.PriceOwnEdictEngines` (`own_edict_engine.go`; off =
`heuristic-without:PriceOwnEdictEngines`), measured on develop `dd6474db5a`
with `boteval strength`, lockstep, turn budget 60. The head-to-head tables each
hold both aristocrats decks, which have Grave Pact, Dictate of Erebos and
Butcher of Malakir:

- `mono-black-aristocrats, orzhov-aristocrats, mardu-vampires, lcc-blood-rites`
- `orzhov-aristocrats, selesnya-tokens, mono-black-aristocrats, dsc-death-toll`
- `mono-black-aristocrats, gruul-counters, orzhov-aristocrats, jund-landfall`

| run | games | on wins | share (95% CI) | deals |
|---|---:|---:|---|---|
| on vs off, seeds 9282000–007 (fresh) | 48 | 24 | 50.0% (36.4–63.6%), Elo 0 | all 24 split |
| on vs off, seeds 9281000–007 (also used to tune, below) | 48 | 23 | 47.9% (34.5–61.7%), Elo −14 | 23 split, 1 won by off |
| on vs the pin `7f9090ce8b6f`, curated, seeds 1000–1003 | 24 | 14 | 58.3% (38.8–75.5%) | current 3, pin 1, 8 split |
| off vs the pin, the same deals | 24 | 14 | 58.3% (38.8–75.5%) | the same |

Strength suite: 2770 of 2961, 0 new misses. Without the change it is 2769: the
new position, `judged-4e8b025e-882-s0`, is missed.

**No difference is detectable, and the interval is wide.** The case for the
switch is the judged window, not these games.

**The first version did worse, and was changed.** It also counted the bot's
commander and Teysa Karlov as deaths. On seeds 9281000–007 it won 21 of 48
(43.8%, 30.7–57.7%), with three deals won by off in both seatings and none by
on. In one of them (second table, 9281002) it cast Dictate of Erebos at +4.97
with only Teysa Karlov on the battlefield, over Sorin, Lord of Innistrad. Those
two no longer count as deaths. The same seeds then gave 23 of 48, which is not
an independent result; the fresh seeds are.

**The deal still won by off** is the second table's 9281000. Replayed in both
seatings, the games part at round 5: the Orzhov seat casts Grave Pact (+6.81
with its follow-up) before Teysa, Orzhov Scion with the switch on, and after it
with the switch off. With it on that seat was one of the last two, at round 13.
With it off it was out by round 9. It lost both, so the deal is no evidence
that the cast was wrong.

## The two shares

13 all-heuristic games on two aristocrats tables (seeds 92810100–106 and
92810200–205), 419 windows. A window runs from a seat's main phase to the end
of its second turn after.

| free sacrifice outlet | windows with a creature | deaths, of the first 3 creatures | share |
|---|---:|---:|---:|
| none in reach | 195 | 284 of 408 | 0.70 |
| in hand | 25 | 24 of 45 | 0.53 |
| on the battlefield | 33 | 55 of 78 | 0.71 |

So a death counts 0.70, and an outlet in hand adds nothing. The hand sample is
small. Of 2117 opposing creatures, 904 (43%) were dead by the end of the window
anyway, so a victim counts 0.57. Both come from tables full of sacrifice decks,
and other tables may differ.

## In judged114's games

Every logged window of the three seeds that offered one of the cards was
decided again, on and off. The pick changed in three, all at seed 11410103:

| round | off | on |
|---|---|---|
| 5 | Read the Bones | Grave Pact (4.08) |
| 7 | Kokusho, the Evening Star (7.21) | Grave Pact (9.23), then Mentor of the Meek |
| 8 | Vindictive Vampire | Grave Pact (6.21), then Vindictive Vampire |

Elsewhere it still loses to a better play: at round 6 Grave Pact is 5.77 and
Sun Titan 7.71. At seed 11410101 it stays at 1.40 in round 4, when the bot has
no creature, and in rounds 7 and 8, when the victims' drains would kill the bot.
