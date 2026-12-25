# Cultivate goes before the land loot (#7888, S75)

**The cause.** `judged-c4cb93d7-1218-s0` (judged54, develop `d48e9d78a`, seed
7854403, round 6, jund-landfall): Lord Windgrace on 7 loyalty, ten lands and two
rocks untapped, no land in hand, and a hand of Commander's Sphere, Deadly
Dispute and Cultivate. The bot used the +2 first ("Discard a card, then draw a
card. If a land card is discarded this way, draw an additional card") and threw
the Sphere for one card, then cast Cultivate, which put a Mountain in its hand.
Cultivate first gives the +2 a land to throw: two cards, and the Sphere kept.
#7652's `LandLootBeforeDrop` and `CreditLandLoot` read only a land already in
hand. Two rules put the +2 first: the general ranking, and #7088's
`loyaltyBeforeCast`, which makes a free plus ability before a sorcery.

**The change.** `Config.LandLootAwaitsFetch` (`land_fetch_loot.go`). In the
bot's own main phase, when the decision is a land loot (the clause on the row's
label, as `land_loot.go` reads it) that costs no mana, the library can give the
extra card, and the hand holds no land the loot would throw
(`landLootTakesLand`), a cast that searches a land into the hand and clears
`PassThreshold` goes first. Such a cast is one whose purpose declares `tutors`
beside `lands`, with more tutors than `tutors_onto_battlefield` and no
`lands_from_hand`: Cultivate, Kodama's Reach. `loyaltyBeforeCast` skips the
same loot for the same cast, so it doesn't put the +2 back in front. Once the
land is in hand, #7652's two rules decide whether to throw it or play it. A
landfall payoff changes nothing here (unlike `landLootFirst`'s land drop):
the spell's land enters in either order.

`BaselineConfig()` turns it off; `heuristic-without:LandLootAwaitsFetch` seats
today's heuristic without it. `heuristic/land_fetch_loot_test.go`: on #7888's
shape (Windgrace, eleven lands, Commander's Sphere and Cultivate in hand) the
bot casts Cultivate first, and with the switch off it takes the +2; Rampant
Growth (no tutor) leaves the +2 first, and a spare Mountain in hand leaves the
+2 to throw it.

**Not in the suite.** judged54's four-deck lineups were drawn by a script its
round didn't publish (`random.Random(7854000)` over decks it didn't list), so
the window can't be replayed. Seed 7888106's window below is the same order
but a different call (the land is played, not thrown), and no judge has seen
it, so it isn't added either.

## Measured

All games on develop `5bcac2861` and the branch on it, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened. Head to
head: two chairs with the switch, two without, both seatings.

| table (decks by chair) | seeds | switch on won | share | Wilson 95% | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas | 7888100–115 | 16 / 32 | 50.0% | 33.6–66.4 | 0 / 0 / 16 |

0 stalls. A replay of seeds 7888100–107 in both seatings with decision log
`all` found the shape once, in 78 windows where Windgrace's +2 was taken. Seed
7888106, turn 4, the jund-landfall seat (Windgrace on 3 loyalty, Exploration
just cast, no land in hand, Cultivate and Kodama's Reach castable):

| seat | window 667 | then |
|---|---|---|
| switch off (seating B) | the +2 "before the cast" (`loyaltyBeforeCast`, +1.40 beside Cultivate's +3.40) | discards Swiftfoot Boots, Cultivate later |
| switch on (seating A) | Cultivate (+3.40) | a Forest to hand, played as Exploration's second land, then the +2 |

Early in the game the land is wanted on the battlefield, so #7652's rules play
it rather than throw it; the order still costs nothing and lets the +2 see the
land. atraxa-superfriends won that deal in both seatings, and no game in the head
to head changed. The shape is rare: it needs Windgrace, a land-fetching
sorcery, the mana for it and no land in hand in one main phase.

`boteval strength --seeds 4 --parallel 1` (curated) against the pin: develop and
the branch are identical, 15 / 24 decided (62.5%, 42.7–78.8), Elo +89, pairs
7 / 5, 0 stalls. The suite is 2400 / 2751 on both (pin 821), with the same
misses and 0 new ones.

**Kept** because it removes a clearly wrong order (a blind judge and a second
review called it so), shown by the unit test, with no change in the head to
head or the suite.
