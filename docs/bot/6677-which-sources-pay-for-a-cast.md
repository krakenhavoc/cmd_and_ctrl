# Which sources pay for a cast (#6677, #6678, S75)

A cast move is sent with `auto_tap`, so the engine's auto-tapper picks the
sources. It ranks them by its own thrift: colourless mana for generic
first, then the fewest colours, with a Treasure and a card in hand last.
It does not know what the bot holds next. In 12 logged games
(652 casts on tables A and C), it spent the colour a held instant needed
5 times. In 82 of 895 casts on the three curated tables, it tapped a land
with an ability of its own (Strip Mine, Kessig Wolf Run, Rogue's Passage)
or a mana creature when a plain land would have paid.

Since #6690 the auto-tapper itself pays with a plain source before a
utility land or rock, and with either before a mana creature, for every
player ([ADR 0136, amendment of 2026-12-17](../decisions/0136-planning-the-turns-mana.md#amendment-2026-12-17-a-plain-source-pays-before-a-utility-source-or-a-mana-creature-6690)).
Since #6777 the engine keeps a colour back only for a card the mana
left after the payment could still pay, and reads a permanent's colours
across all of its mana abilities.
Since #6856 a permanent the cast sacrifices as a cost (Harrow's land,
Deadly Dispute's artifact) is tapped for its mana first, since it is
leaving anyway ([ADR 0135, amendment of 2026-12-18](../decisions/0135-alternative-costs-that-tap-discard-awaken-and-emerge.md#amendment-2026-12-18-6856-the-permanent-being-sacrificed-pays-first)).
Since #6931 a payment that would tap the last lands and leave a Signet
with nothing to pay its {1} taps a land into the Signet instead, so a land
stays untapped ([ADR 0136, amendment of 2026-12-18](../decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-a-payment-does-not-strand-a-signet-6931)).
Since #6953 it also funds a Signet when that keeps the lands a held card
needs, such as Counterspell's Islands.
Since #6933 it does not tap a source that makes more than the cost needs
(Sol Ring for a lone {1}) when another payment uses its mana in full and
leaves the held cards no worse ([ADR 0136, amendment of 2026-12-18](../decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-a-payment-uses-the-mana-it-makes-6933)).
Since #6988 and #6989 the same checks run when only a Signet plan pays (a
second Signet in the chain spares a mana creature or a held card's land),
and a payment leaves two utility lands at once, or a land enchanted with
Weirding Wood, untapped when plain lands pay.
Since #6993 a symbol a spend grant widened (a spell cast from exile under
"mana of any type") is paid by a land of any colour before a Treasure or
a painland that makes its printed colour; since #6994 City of Brass is
ranked with the painlands (its tap trigger deals the damage), and a
Treasure under Goldspan Dragon pays alone with its two mana rather than
beside a painland.
Since #8386 and #8387 a land tap that another permanent or a face-up
plane charges for is ranked by that charge: damage (Manabarbs, Tember
City, Overabundance) as pain, and a land that is destroyed, returned or
kept tapped (Price of Glory on another player's turn, Storm Cauldron, an
opponent's Vorinclex or Mana Web) behind an untap it would miss. A Mind
Stone then pays a `{1}` that such a land would have paid.
Since #7919 a permanent booked for a colour that costs life (a painland,
a Talisman, Grand Coliseum, Tarnished Citadel) pays with its painless {C}
instead when another source the plan taps anyway makes that colour, so
Talisman of Impulse and City of Brass pay {1}{G} for 1 life, not 2.
Since #7920 a colour a permanent makes only with life does not count as
a spare for a held card, so a Mountain beside Grand Coliseum stays for a
held Lightning Bolt and the Coliseum's {C} pays the generic.
Since #6995 and #6996 a payment also tries the plans one swap away (a
Forest for Arch of Orazca, Shattered Sanctum for Shipwreck Marsh), funds a
stranded Signet from the land a held card does not need, and treats a
cycling land on the battlefield as a plain land.
Since #8091 a held card is priced as it will cost once the paid spell is
cast: a "first artifact spell you cast each turn" reduction (Artificer
Class) that the payment uses up no longer counts for a held artifact.
When the paid spell is a permanent that makes held cards cheaper
(Foundry Inspector beside Emry, Lurker of the Loch), a tie at today's
costs goes to the payment that keeps those cards payable once it
resolves ([ADR 0136, amendment of 2026-12-25](../decisions/0136-planning-the-turns-mana.md#amendment-2026-12-25-held-cards-are-priced-as-they-will-cost-after-the-paid-spell-is-cast-8091)).
The locks below still decide what the engine's order cannot: a held
card's reserve, and a creature or utility source that the hand's colours
would otherwise have the engine tap.

`aiseat.ManaKeeper`, threaded in as `legal.Options.KeepManaSources`,
lets the policy price its untapped sources by what keeping each one
untapped is worth for a given cast. The enumerator names the sources
worth keeping in the cast's `locked_sources`, the list a player's
lock-tap sends, so the engine's payment rules are unchanged
(`legal/keep_mana.go`). It tries them dearest first and keeps a lock only
while the cast is still affordable without it, asking the same
affordability probe the move was offered by. Sources priced exactly the
same are one group, locked whole or not at all, because half a reserve
pays nothing. A lock therefore never makes an offered cast one the
engine refuses. Nor does it make the payment dearer: a lock is kept only
when the engine's plan for the payment spends no more Treasures, energy,
cards out of hand or once-a-turn abilities than it did without it (a
painland's point of life for a held answer is allowed)
(`game.AutoTapPlanToppingUpForEffect`, the preview's planner, read-only).

The heuristic's prices (`heuristic/keep_mana.go`, `Config.KeepManaSources`,
off in the arena's `heuristic-nokeepmana`) come in this order:

1. **A held instant's or flash card's reserve:** the sources that pay it,
   its scarcest colour first, each from the source that makes the fewest
   colours. Between two equally flexible sources, it takes one that makes
   none of the cast's colours. Cheaper held cards are reserved first.
   A card is reserved for only if the sources left still pay the cast,
   and a spell is never reserved for itself.
2. **In the bot's own main phase, the next spells in hand,** the same way.
   This puts the spell that needs the scarce colour ahead of the one cast
   before it.
3. **A mana creature,** which, once tapped for mana, cannot block until the
   bot untaps. A creature with a restricted row (Delighted Halfling) is
   left to the engine, which spends restricted mana first where it may.
4. **A land or rock with a non-mana activated ability.**

**A mana rock's ramp target comes first (#8120).** With
`Config.RockKeepsRampTarget` (on, `keep_mana_rock.go`), a mana rock paid
for in the bot's own main phase reserves, ahead of item 1, the cards it
ramps into. These are the sorcery-speed cards in hand with a mana cost
and no {X}, and the bot's commanders in the command zone at their tax,
costliest first. Between two that cost the same, the one with more
coloured symbols goes first, then a commander. The rock's own mana pays
each target's generic first, and then a coloured symbol it makes. Each
target that the sources left after the rock can pay is reserved, a step
apart, at prices above every held instant's. A turn plan that casts the
rock first spends the turn's mana on what follows it, so holding mana up
has to wait. Before this, the reserve read the hand only and could not
count the rock's mana. On seed 10010000, Mind Stone was paid with the
only Mountain before Bello, Bard of the Brambles. On 10010300, Sol Ring
was paid with Atsushi's second red source while Terminate's reserve held
the first. `heuristic-without:RockKeepsRampTarget` turns it off.

**A turn plan's next cast comes first (#8821).** The prices above are made
before the window's moves exist, so they can't read the turn plan. With
`Config.PlanCastKeepsNext` (on, `plan_keep.go`), the heuristic checks its plan
once it has chosen it. If the sources the first cast locks don't pay the
plan's later members, the decision carries new prices
(`aiseat.Decision.KeepPrices`). They reserve the later members first, in the
order the plan pays them, including any it holds for the end step. The runner
asks the enumerator for that one card's moves again with those prices and
plays the same cast with the new locks. If the same cast isn't offered, it
plays the move it had. On seed 12810301, Kinjalli's Sunwing was paid with both
Mountains to keep Courageous Resolve's mana, and the plan's Wayta, Trainer
Prodigy was stranded. The decision log's move list still shows the locks as
first offered; a decision with `keep_prices` was paid with others.
`heuristic-without:PlanCastKeepsNext` turns it off.

Inside a reserve, a creature or a utility land is taken before a plain
source that is just as flexible, so the reserve keeps it untapped too. If
that starves the cast, the reserve is tried again preferring the plain
source. Treasures and other sources a cost eats are already the
auto-tapper's last resort, and a filter (a Signet) is never priced.

Since #6857 and #6858 the auto-tapper also weighs each payment as a whole,
for every player: of the plans that spend nothing more, it takes one that
leaves more held cards payable (a land still to be played counts), then
one that taps fewer utility sources and mana creatures
([ADR 0136, amendment of 2026-12-18](../decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858)).
Since #6954 a spend rider that would fire (Path of Ancestry's scry) gives
way to a plan that leaves more held cards payable, and a Signet left
untapped counts as a source for a held card (#6858).
The locks above still win: the engine never taps a locked source.
