# Pending-choice answers (#3615, S75)

A pass over the prompts the engine asks a seat besides casting and
combat found seven answers that fell to the enumerator's first offer or
priced the wrong thing. Each is a `Config` switch, on in
`DefaultConfig` and off in `BaselineConfig`, with an arena name that
turns it off alone; `heuristic-nochoicepicks` turns off the first five
together.

- **An opponent's library top** (`OpponentTopWorst`,
  `opp_library_top.go`, #3615 judged38). An ordered placement on top
  of an opponent's library (Portent) priced only the card left on top
  of the bot's own library, so every order tied and "leave the order
  alone" won: Portent left Flaming Tyrannosaurus on heuristic1's
  library over a Mountain. Now the card an answer leaves on top of an
  opponent's library is charged a tenth of its `cardValue` to that
  player, a land read against that player's own lands (worth a draw
  below `LandsWanted`, little after). The "have that player
  shuffle?" that follows is `KeepOrderedTop`'s, next.
  `heuristic-opptopflat`.
- **Look at the top, put back in any order** (`PriceLookAtTop`,
  `look_at_top.go`, #7494). Ponder, Index, Sensei's Divining Top, Spy
  Network and the other `LookAtTop` rows ask a `look_at_top` prompt,
  which no branch priced: every answer tied and "leave the order alone"
  won (29 of 29 in data52's games). Each answer is now priced by the
  card it leaves on top, a tenth of its `drawValue`, as an ordered
  `put_in_library` prices the bot's own top card.
  `heuristic-lookattopflat`.
- **The shuffle after an order** (`KeepOrderedTop`,
  `ordered_top_shuffle.go`, #7410). "You may shuffle" after Ponder,
  Omen or Pondering Mage, and "you may have that player shuffle" after
  Portent or Natural Selection, was taken like any other offer, so the
  order just set was lost. The prompt now carries
  `accept_shuffles_ordered_top`, and the bot compares the card it left on
  top (remembered from the order prompt, where it was shown it) with a
  random card of that library: the mean of the cards already seen out of
  it, shrunk toward `ScryKeep` (`libraryMean`, `Policy.drawValue`'s
  estimate for any seat). Its own top is kept when it is worth at least
  that, an opponent's when it is worth no more than that to them. No
  library card is read. `heuristic-without:KeepOrderedTop`.
- **Untap picks** (`PriceUntapPicks`, `untap_pick.go`). "Untap up to
  five lands" (Peregrine Drake, Frantic Search, Time Spiral, Finale of
  Revelation, Teferi, Hero of Dominaria) is a choose_cards prompt over
  every tapped land at the table, "choose nothing" first. It now
  declares the `untap` destination (`game.ChooseUntap`), and the bot
  names its own lands and none of an opponent's. Before, it untapped
  nothing. `heuristic-nountappicks`. With `UntapForHand`
  (`untap_for_hand.go`, #7634) it names the lands whose colours its hand
  needs, and `aiseat.UntapPricer` puts those first in the enumerator's pool.
- **Piles** (`PricePiles`, `piles.go`). Fact or Fiction's split is a
  reveal_pick with no floor and a ceiling of every card, and the pick
  of a pile is an option_pick whose two options carry the piles. Both
  had no rule: the splitting opponent put nothing in pile 1, and the
  caster took pile 1. Now a pile is worth its cards' `cardValue` plus
  `pileCardBase` each to whoever gets it; the pick takes the pile worth
  most when the cards are the bot's, and the split makes the bigger
  pile as small as it can (or, splitting its own cards for an opponent
  to pick, the smaller as big as it can). Only piles of cards off the
  battlefield are priced; a split of permanents (Do or Die, Liliana of
  the Veil) loses the pile it names and keeps its old answer.
  `heuristic-nopiles`.
- **Sacrifice payoffs** (`PriceSacrificePayoffs`, `sacrifice_payoff.go`,
  #6984). An optional "you may sacrifice X. When you do, <payoff>"
  prompt (an own_permanents pick of zero or one) scored every answer 0,
  so "choose nothing" won: Ziatora, Skyfisher Spider, Chitterspitter and
  Promise of Aclazotz were never taken in 240 games. The trigger row
  declares what one sacrifice buys (`sacrifice_payoff`), and each answer
  is priced as that payoff less the permanent's sacrifice cost
  (`sacrificeCost`): damage equal to the creature's power at its best
  home (an opponent, or a creature or planeswalker it prices), the best
  opposing nonland permanent "destroy" removes, tokens at `TokenWeight`,
  a populate at the best creature token kept, a draw at a card, and an
  anthem counter at a point of power and toughness on each creature of
  its subtype. "Choose nothing" stays 0. `heuristic-nosacrificepayoffs`.
  `PriceNamedSacrificePayoffs` (`named_sacrifice_payoff.go`, #7668) adds
  fixed damage, damage only a creature (Bolg of the North) or only an
  opponent or planeswalker can take, "destroy target creature" (Cavalier
  of Night) and +1/+1 counters on the source (Harvester Troll), and
  leaves a permanent that can't be targeted (hexproof, shroud,
  protection) out of every payoff here.
  `heuristic-without:PriceNamedSacrificePayoffs`.
  Yuma, Proud Protector's "you may sacrifice a land. If you do, draw a
  card" declares `draws: 1`; with `SacrificeSurplusLands` a land given up
  for a payoff costs a surplus land's keep value (`landWantedValue`,
  #6816) once the bot's other mana sources and the lands in its hand
  reach `RampWantCap` and nothing it holds needs more mana, so Yuma trades
  an eighth basic for a card and keeps a land it needs. A land with an
  ability row (a Desert) or one making more than one mana keeps its full
  price.
  Spirit-Sister's Call's "you may sacrifice a permanent that shares a
  card type with the chosen card. If you do, return the chosen card"
  declares `returns_target` (#7470): with `SacrificeReturnsTarget` the
  payoff is the trigger's graveyard target as a permanent on the bot's
  side (a creature's value, as a declared reanimation's pick), read off
  its stack item, so a token goes for Ondu Spiritdancer and a commander
  stays for a 1/1. `heuristic-sisterreturnfree`.
  #7482 declares the earlier payoffs on seven more cards: Ruthless
  Lawbringer's `destroys_nonland` (Skyfisher Spider's text), Heart-Piercer
  Manticore's and Surtland Flinger's `damage_at_power` (the Flinger's
  doubling for a Giant is not counted), and `draws: 1` on Benthic
  Criminologists, Buzzard-Wasp Colony, Swarm Culler and Wilhelt, the
  Rotcleaver.
  Altar of the Wretched asks "you may sacrifice a nontoken creature" as a
  yes/no and then which creature as a plain `sacrifice_choice`, and draws
  and mills as many cards as that creature's power. Its row declares
  `draws_at_power` and `mills_at_power` (#7804). With
  `SacrificePickReadsPayoff` each answer of a `sacrifice_choice` that the
  bot's own triggered row asks adds that row's declared payoff for the
  creature named, and the draw is counted in cards kept under the library
  clock (none, and a loss, when the draw and its mill would empty the
  library). The empty-handed bot gives up a 2-power creature for two cards,
  not its 0-power Francisco for none. Off: `heuristic-without:SacrificePickReadsPayoff`.
- **Free value** (`PriceFreeChoiceValue`, `free_value.go`, #6764).
  Three prompts were answered against the bot. "You may put two +1/+1
  counters on a creature you control" (Agitator Ant, an own_permanents
  pick of zero or one) scored every answer 0, so the bot chose nothing;
  the counters on its own creature are now priced as `engine_yield.go`
  prices a +1/+1 counter. Explore's "put <card> into your graveyard?"
  took every accept; it is now a scry of the revealed card (read from
  the view's reveals, a creature at its mana value in power and
  toughness), so a card worth drawing stays on top. And the card a
  put-back (Brainstorm) leaves on top is priced by `drawValue`, as a
  scry's is, so Ponder goes back over a tenth land.
  `heuristic-nofreechoicevalue`.
- **A reveal that drains** (`TopCardsFeedRevealDrain`,
  `reveal_drain_top.go`, #7953). A triggered row that reveals the top
  card of its controller's library and drains each opponent by its mana
  value declares `reveals_top_drains` (Yuriko, the Tiger's Shadow). When
  a Ninja of the bot's has a live opponent with no creature that could
  block it, a put-back of two or more cards from the hand (Brainstorm) is
  credited the most expensive named card's mana value, at
  `DamageToOpponent` for each live opponent, and the order puts that card
  second, where the reveal takes it after the next draw.
  `heuristic-without:TopCardsFeedRevealDrain`.
- **Rummages** (`PriceRummageDraws`, `rummage.go`, #7074). A discard of
  the bot's own cards is scored by what it keeps, so an optional "you may
  discard two cards. If you do, draw three cards" (Thrilling Discovery)
  always answered nothing. When the prompt names a draw after its
  discard ("discard two cards to draw three?", "discard up to two cards,
  then draw that many"), the answer that discards is credited the cards
  it draws at `Weights.Unknown` each, under the library clock. Two late
  lands go for three cards; a hand of strong cards is kept. A loot that
  draws first names no draw after its discard and is unchanged.
  `heuristic-norummagedraws`.
- **Surveil** (`PriceSurveil`, `surveil.go`). A surveil had no rule and
  kept every card on top. It is priced as a scry into the graveyard.
  `heuristic-nosurveil`.
- **Sacrifices** (`PriceSacrificeLoss`, `sacrifice_loss.go`). An edict's
  pick and a sacrifice_choice read the board value, which discounts a
  tapped or summoning-sick creature for this turn and prices a token
  like a card. A sacrificed permanent is gone for good: it is now
  priced untapped and unsick, a card costs `sacrificeCardCost` more
  than a token, and the bot's own commander adds `CommanderBonus` and
  `CommanderTax` for the recast. Before, the bot gave up a Sai it had
  just cast to keep its Thopter token, and its commander to keep a
  vanilla 3/3. A creature's dies trigger is not on the wire as one, so
  Solemn Simulacrum is still priced as a 2/2 card.
  `heuristic-nosacrificeloss`.
- **Sacrifice picks keep the payoffs** (`SacrificePickPayoffs`,
  `sacrifice_pick.go`, #7241). A sacrifice paid as a cost already
  counted `DeathPayoff` for each `death_payoff` row the bot keeps
  (`sacrificeCost`); an edict's pick and a sacrifice_choice did not, so
  a payoff with a small body went first. The bot's own Fleshbag Marauder
  took Vindictive Vampire over the spent Marauder, whose death the
  Vampire and Syr Konrad would both have paid for. A pick of the bot's
  own creatures is now credited `DeathPayoff` per creature for each row
  that stays. `heuristic-sacpickflat`.
- **Keep picks and engines** (`SacrificeKeepsEngines`,
  `sacrifice_engine.go`, #7401). Promise of Loyalty's "choose a creature
  you control to keep; you sacrifice the rest" is an own_permanents pick,
  which the policy priced as what it gives up, so the bot kept a 1/1 Bird
  token and sacrificed Emeria Angel. A question carrying `KeepPickMarker`
  (" to keep; ": Promise of Loyalty, Cataclysm, Cataclysmic Gearhulk) is
  now priced by the candidates it does not name. A sacrifice of the bot's
  own permanent also costs what its declared anthems give the creatures
  that stay, what its landfall rows pay over the lands it expects, and its
  declared yield, so The Eldest Reborn takes the Thopter token over
  Stridehangar Automaton, which pumps it. `heuristic-sacengineflat`.
- **An edict reads the battlefield** (`SacrificePicksReadBoard`,
  `sacrifice_board.go`, #7615). "Each player sacrifices a creature" is a
  `choose_cards` prompt, and its candidates are bare cards with no ability
  rows, anthems or keyword grants. The pick priced those, so on a real edict
  the two charges above and #7498's were zero: The Eldest Reborn still took
  Stridehangar Automaton, and Plaguecrafter took Omnath, Locus of Rage over
  a commander at 3 loyalty. The pick now prices the battlefield's copy, with
  its landfall payoffs and yield. `heuristic-without:SacrificePicksReadBoard`.
- **A dies trigger that returns a card reads the graveyard**
  (`DeathsReadReturns`, `dies_returns.go`, #7615). Undead Butler's "return
  target creature card from your graveyard to your hand" was credited
  `DeathPayoff` whatever the graveyard held, so the bot gave the Butler to its
  own Plaguecrafter with nothing to return (`judged-bac0c0dc-495-s3`). The row
  now declares `graveyard_return` with `fires: self_dies`, and a death is
  credited with what it would return: a card, or nothing. While such a
  creature stays behind a graveyard with nothing for it, a pick that puts its
  first card there is credited one `DeathPayoff`. Undead Butler, Doombot
  Harbinger, Dutiful Attendant and Sylvan Hierophant declare it.
  `heuristic-without:DeathsReadReturns`.
- **Destroy the rest** (`DestroyRestKeepsBest`, `destroy_rest.go`, #7485).
  Duneblast's "choose up to one creature; destroy the rest" is an
  own_permanents pick of zero or one over every creature on the
  battlefield, and no reader priced it, so "choose nothing" won and the
  caster destroyed its whole board, though the cast was priced as a sweep
  that spares part of it. A creature of the bot's own is now priced at its
  `sacrificeLoss`, an opponent's below nothing, an indestructible one at
  nothing. `heuristic-destroyrestnone`.
- **Each player's keep** (`PriceKeepLegs`, `keep_leg.go`, #7768,
  judged54). The Eternal Wanderer's −4 asks its controller, one player at
  a time, "choose the creature that player keeps": a their_permanents leg
  per opponent and an own_permanents leg for the bot. No reader priced it,
  so the first listed was kept, and seed 7854301 left one opponent Mondrak,
  Glory Dominus and another Purphoros where a 1/1 token was on offer in
  each leg. An opponent's kept creature now costs its board value, and the
  bot's own is worth its `sacrificeLoss`. Benthic Anomaly's copy legs
  (#7700) carry a copy destination and are unchanged.
  `heuristic-without:PriceKeepLegs`
  ([measurement](../bot-measurements/7768-the-eternal-wanderers-keep-legs.md)).
- **The legend rule's keep** (`PriceLegendKeep`, `legend_keep.go`,
  #7594). The "keep one" prompt (CR 704.5j) had no reader, so the first
  listed stayed: an Azlask token over Azlask the card, a tapped Omo over
  an untapped one. Keeping one now costs the `sacrificeLoss` of every
  other candidate, so the card stays over a token and the bigger or
  countered copy over the smaller, with a small tiebreak for a copy that
  is untapped and not summoning sick. `heuristic-without:PriceLegendKeep`.
- **Scry by sources** (`ScryBySources`, `scry_value.go`). `cardValue`
  discounts a card by the bot's untapped mana, and a scry mostly comes
  after the bot has tapped its lands, so it bottomed two-mana removal
  and kept every land. A scried or surveilled card is the next draw,
  so `drawValue` reads the bot's mana sources, tapped or not, and wants
  a land while the sources are short of `LandsWanted` or a card in hand
  cannot yet be cast. `heuristic-noscrysources`.
- **A next draw that fits the mana** (`DrawFitsMana`, `draw_fit.go`,
  #7331). `drawValue` still kept three weak draws on top. A land was
  wanted for any card in hand the bot couldn't cast, however far off
  (Ancient Stone Idol's {10} on seven sources), whatever lands it held;
  a card far out of reach kept 0.6 of its board price; and a mana rock
  kept its price on ten sources. Now the lands in hand count toward
  `LandsWanted`, and past it only a hand card within `drawReach` (two)
  mana makes a land or a plain rock wanted. A land or rock the bot
  doesn't want, and a card more than `drawReach` mana away that doesn't
  cycle, are worth a late land (0.3). A split card, an adventure, a
  prototype or a modal card is as far away as its cheapest face; a
  discount the card gives itself isn't on the wire, so it isn't read. A wanted
  rock is worth 1.2, just over an unknown card. Scry, surveil, explore
  and the card left on top of the bot's library all read it.
  `heuristic-drawfitflat`.
- **An instant as the next draw** (`DrawKeepsInstants`, `scry_value.go`,
  #7331). `drawValue` priced a spell by its mana value, so a one-mana
  Swords to Plowshares was worth 0.6, less than an unknown card, and a
  surveil binned it. An instant the bot can cast is now worth at least a
  card (`Weights.Hand`), as a look that puts it into hand already had it
  (`libraryPickValue`). `heuristic-without:DrawKeepsInstants`.
- **A miracle as the next draw** (`TopReadsMiracle`, `miracle_top.go`,
  #9590). The first card a player draws in a turn may be cast for its
  miracle cost (CR 702.94a), and `drawValue` priced every card at its mana
  cost. So Aminatou, Veil Piercer's upkeep surveil kept a Plains on top of
  Athreos, Shroud-Veiled at six lands. A card on top is now priced at the
  better of its two costs. Both miracle costs come from the bot's own
  decklist, read off its cards' catalog rows: the printed one
  (`aiseat.DeckCard.Miracle`), and the one a card of the deck that grants
  miracle would give it (`DeckCard.MiracleBy`). The granted one counts
  while the bot controls the granter: Aminatou's enchantments at their
  cost less {4}, Lorehold's instants and sorceries, and every card under
  Terminus, End of the Line or Molecule Man. An opponent's grant is never
  read.
  `heuristic-without:TopReadsMiracle`.
- **A known top a shuffle or an exile gives up** (`ShuffleReadsKnownTop`,
  `ExileTopReadsKnownTop`, `shuffle_known_top.go`, #9776 and #9816). Oracle of
  Mul Daya, Courser of Kruphix and Mystic Forge show the bot its top card, and
  so does a scry's keep. A move that searches its own library and shuffles it
  (a fetch, Sakura-Tribe Elder, Cultivate, Solemn Simulacrum's "search for a
  basic land?") and Mystic Forge's "exile the top card of your library" were
  priced as if the top were unknown: Sakura-Tribe Elder shuffled away a
  revealed Avenger of Zendikar for +0.90, and Forge paid 1 life at 13 to exile
  Eternal Witness. Such a move is now charged the top card's `drawValue`
  less `libraryMean` (#7410's comparison). A shuffle's charge is capped at a
  card in hand (`Weights.Hand`), so a fetch needed for mana isn't held behind
  a seven-drop; an exile's isn't, because a held Forge costs nothing (the top
  is drawn at the next draw step). A poor top is no credit, because `drawValue` reads some
  good cards low (Black Market Connections), and a credit took Forge's exile
  over Eternal Witness in the suite's `judged-282389fa-2543-s1`. A row that
  hands the exiled card back (Ugin's +1) isn't charged. `heuristic-without:ShuffleReadsKnownTop`,
  `heuristic-without:ExileTopReadsKnownTop`.
- **A binned creature a free return brings back** (`BinnedCardsReturn`,
  `binned_returns.go`, #7331). A surveil and an explore priced the
  graveyard as the bottom of the library. A creature card they put there
  is now also worth its body on the battlefield, less the best creature
  already there, when a return the bot has will bring it back for no card
  and no mana: a row on its battlefield with `fires: your_end_step` that
  reanimates, within the row's limit (Mirko's `lesser_power`, Meren's
  experience), or the surveilling spell's own next clause
  (`surveils_then_returns_creature`: Charnel Serenade, Concoct). Other
  end-step returns with a limit the wire can't say (Battle of Hoover Dam,
  Celestine) declare nothing yet, and a reanimation spell in hand isn't
  counted: it costs its card. `heuristic-without:BinnedCardsReturn`.
- **A binned card that returns itself** (`BinnedCardReturnsItself`,
  `binned_self_return.go`, #7331). A nonland card that returns itself from
  the graveyard (`self_return`), for mana and life the bot will have, keeps
  `FuelRecast` (0.55) of its worth as the next draw when a surveil puts it
  there, as it does in a discard (`DiscardSeesReturn`). That share stands
  for the cost and the window the return needs. The bot must have the
  amount and the colour in its sources and the lands in its hand, after the
  self-returns already in its graveyard have had their mana. A permanent
  that exiles what would go to its graveyard (`stops_deaths`: Rest in Peace)
  takes the credit away. A card that Mirko would return as well gets the
  larger of the two credits, not both. A surveil's options carry
  `ability_rows` for this; the next draw's own price doesn't read them.
  Explore isn't covered, because its reveal carries no rows, and neither is
  a flashback, whose cost is sent on a hand card only.
  `heuristic-without:BinnedCardReturnsItself`.
- **An engine the deck rarely fires** (`RareCastEngines`,
  `rare_cast_engine.go`, #7331). A surveil prices a noncreature permanent
  whose rows are all `fires: you_cast` by what they should give: one firing
  for each card of the kind (`cast_spells`) in the bot's hand, plus the
  kind's share of its own cards for each draw over `engineTurns`. It only
  lowers the price, and only with at least ten nonland cards of its own
  seen, under a fifth of them of the kind. Ugin's Mastery then goes to the
  graveyard in a deck with few colorless creatures. An undeclared row keeps
  the full price, except "you may turn a face-down creature you control
  face up", and any face-down permanent of the bot's keeps it too. A morph
  or disguise card in hand counts as a colorless creature. One in the
  graveyard or already face up doesn't, because the view doesn't say what
  it is. A scry's options carry no rows, so it still pays the full price.
  `heuristic-without:RareCastEngines`.
- **A tax before the main phase** (`PriceTaxBeforeMain`,
  `tax_before_main.go`). Smothering Tithe asks "pay {2}?" in the bot's
  draw step, before the turn plan that [an opponent's tax against the
  turn plan](an-opponents-tax-against-the-turn-plan-adr-0136-2026-10-09.md)
  weighs, so it was always paid. The bot now fills the mana it can
  make, plus a land drop, with the casts in its hand, worth most first,
  with and without the tax, and declines when the casts lost are worth
  more than the decline gives the tax's owner (`giftsValue`).
  `heuristic-notaxbeforemain`.
  With `TaxReadsMainPhase` (#7501, `tax_main_phase.go`) both sides are
  read as the main phase will have them. The tax is paid from the mana
  the bot can make now; the land drop and Carpet of Flowers' mana (the
  most Islands an opponent controls) are added after it. A card is
  credited at the price of its best cast, target and discard included,
  in the best set the turn plan's search finds, so a cast worth nothing
  is no reason to decline; the commander is not counted. An instant, a
  flash card and a cast the view cannot rebuild (modes, an {X}) keep the
  card price. Judged47's `judged-b0b81a40-684-s1` declined a Tithe for a
  Seize the Spoils it then did not cast. Other main-phase mana (Hulking
  Raptor) is not counted: the view does not say when a triggered row
  fires. `heuristic-taxflat`.
- **A discard by sources** (`DiscardBySources`, `card_choices.go`). A
  land the bot might discard (the cleanup discard, a loot) was wanted
  while its untapped mana was short of `LandsWanted`, the same misread
  as the scry's, so tapped out at the end of its turn with 25 lands it
  discarded Swan Song to keep an Island. A land is now wanted by the
  bot's mana sources. `heuristic-nodiscardsources`.
