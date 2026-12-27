# A tutor's cast reads what the library could give (#8457, S75)

`Config.PriceTutorCasts` (`tutor_cast.go`, in `config_cards.go`; off in
`BaselineConfig` and as `heuristic-without:PriceTutorCasts`). ADR 0247,
amendment 3.

**What was wrong.** `purposeValue` priced a tutor's find at `Hand × TutorWeight`
(1.20 × 1.50 = 1.80), less the card spent, so Demonic Tutor and Diabolic Tutor
were +0.60 in every window, whatever was left to find. That's a cantrip's price.
In data109's seed 10910401 (`mono-black-aristocrats`, Planechase), Diabolic Tutor
was offered on turns 5, 7 and 8 and lost to a free planar die roll (+1.00) and to
Strip Mine at a Snarl (+0.84). Across 24 games it was offered in 10 main-phase
windows and cast in none.

**What it does now.** A hand tutor (an instant or sorcery that searches to hand
or the top and need not find a land, `handTutor` from #8456) owned by the bot is
priced by ADR 0247's own-library model. The find is the highest mana value, at
most the bot's mana sources plus one (next turn's land drop), at which the model
still expects half a nonland card. It is worth a card in hand plus
`PermanentPerMana` (0.50) a mana, never less than the flat 1.80. With a 6-drop
left and six mana next turn the cast is +3.00, on the scale of the 4-mana
permanents it competes with. With only 2-drops left it is +1.00. An opponent's
tutor, a creature tutor, a land search, or a seat with no decklist told keep the
flat price.

`tutor_cast_internal_test.go` pins it: the premium at 0, 1, 4 and 6 mana sources,
`purposeValue` on less off, and no premium for an opponent's tutor, without the
model, for a land-only search or for a creature tutor.

Measured in [../bot-measurements/8457-tutor-cast-reads-the-library.md](../bot-measurements/8457-tutor-cast-reads-the-library.md).
