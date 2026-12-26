# A tutor prices a reanimation spell by the creature it returns (#8528, S75)

`Config.TutorPricesReanimation` (`tutor_reanimation.go`, read in `choices.go`'s
search pick beside `tutorHandValue`; the field is in `config_cards.go` after
`TutorPicksReadSearchDest`; off in `BaselineConfig` and as
`heuristic-without:TutorPricesReanimation`). It extends #8068's tutor to hand
(`Config.TutorPicksByHand`).

**What was wrong.** A tutor to hand prices each candidate as a card in hand, and
an instant or sorcery is kept at `DiscardSpellPerMana` a mana. So Dread Return was
4.01 whatever the graveyard held. In seed 19400000, turn 12, a Karador reanimator
list had Elesh Norn, Grand Cenobite, Sheoldred, Whispering One and four more
creature cards in its graveyard and nothing in hand to return them. Razaketh took
Grave Titan (14.49) to hard-cast for six. Dread Return ranked sixth. The bot was
on 3 life the next turn and never cast the Titan.

**What the bot does now.** A targeted reanimation spell (one whose target declares
`reanimates`: Reanimate, Dread Return, Animate Dead, Persist, and Unburial Rites once #8543 declares it) is
worth at least the creature card it would return from the bot's own graveyard.
That card is priced as it would be held in hand at the spell's cost
(`keptPermanentValue`), so it compares on one scale with tutoring a creature. The
reanimation spells already in hand take the best targets first: a second spell
is worth the next one down, and nothing when no target is left. The price is cut
by `DistanceDiscount` for each mana the spell is short. Reanimate's life
(`loses_life_target_mana_value`) rules out a target whose mana value is the bot's
life or more, and a card that leaves the graveyard by itself (`leaves_graveyard`)
is no target.

Exhume and Living Death are left as they were. They return a card for every
player, or every creature card, so there is no one creature to price.

**Tests.** `tutor_reanimation_test.go`. Razaketh takes Dread Return over Grave
Titan with Elesh Norn in the graveyard, and takes the Titan with the switch off,
with an empty graveyard, or with Animate Dead already in hand. Reanimate is taken
at 30 life and passed over at 7.

Measured in [`../bot-measurements/8528-a-tutor-prices-a-reanimation-spell.md`](../bot-measurements/8528-a-tutor-prices-a-reanimation-spell.md).
