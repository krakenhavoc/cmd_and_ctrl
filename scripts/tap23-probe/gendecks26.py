# Probe only (tap23): audit-only Commander decks heavy on mana from
# creatures and artifacts: mana dorks (small and attacking ones), artifact
# creatures that tap for mana, Signets/Talismans/plain rocks, rocks with a
# drawback (monoliths, Mana Vault, Talismans' life), Treasure, Gold,
# Powerstone and Eldrazi Spawn makers, haste givers.
import json,random,sys,re
S=sys.argv[1]
d=json.load(open(S+'/cards.json'))
cat={l.split('\t')[0] for l in open(S+'/catalog.tsv')}
by={}
for c in d:
    if c.get('oracle_id') in cat and c.get('layout') not in ('token','emblem','art_series','double_faced_token'): by.setdefault(c['name'],c)
def ci(c): return set(c.get('color_identity',[]))
def legal(c): return c.get('legalities',{}).get('commander')=='legal'
BASIC={'W':'Plains','U':'Island','B':'Swamp','R':'Mountain','G':'Forest'}
TYPE={v:k for k,v in BASIC.items()}
L=lambda s:[x.strip() for x in s.split(';') if x.strip()]
LANDS=L("Command Tower;Exotic Orchard;Path of Ancestry;Temple Garden;Breeding Pool;Stomping Ground;Overgrown Tomb;Hallowed Fountain;Watery Grave;Blood Crypt;Godless Shrine;Steam Vents;Sacred Foundry;Canopy Vista;Cinder Glade;Prairie Stream;Sunken Hollow;Smoldering Marsh;Evolving Wilds;Terramorphic Expanse;Rogue's Passage;Myriad Landscape;Reliquary Tower;Ancient Tomb;Gaea's Cradle;Nykthos, Shrine to Nyx;Llanowar Wastes;Sulfurous Springs;Yavimaya Coast;Karplusan Forest;Adarkar Wastes;Underground River;Battlefield Forge;Caves of Koilos;Brushland;Shivan Reef")
DORK=L("Birds of Paradise;Llanowar Elves;Elvish Mystic;Fyndhorn Elves;Noble Hierarch;Ignoble Hierarch;Avacyn's Pilgrim;Elves of Deep Shadow;Sylvan Caryatid;Paradise Druid;Bloom Tender;Arbor Elf;Gilded Goose;Delighted Halfling;Incubation Druid;Lotus Cobra;Priest of Titania;Elvish Archdruid;Werebear;Leafkin Druid;Steward of Valeron;Rattleclaw Mystic;Zhur-Taa Druid;Druid of the Cowl;Overgrown Battlement;Axebane Guardian;Vine Trellis;Llanowar Tribe;Sakura-Tribe Elder;Wall of Roots;Somberwald Sage;Selvala, Heart of the Wilds;Karametra's Acolyte;Marwyn, the Nurturer;Bighorner Rancher;Devoted Druid;Joraga Treespeaker;Fanatic of Rhonas;Circle of Dreams Druid;Faeburrow Elder;Utopia Mycon;Orcish Lumberjack;Boreal Druid;Dawntreader Elk;Wild Growth;Utopia Sprawl;Topiary Stomper;Ilysian Caryatid;Jaspera Sentinel;Tyvar's Stand;Gyre Sage;Knight of the White Orchid;Generator Servant;Cultivator Colossus;Prosperous Innkeeper;Beast Whisperer;Sylvan Ranger;Ornithopter of Paradise;Palladium Myr;Iron Myr;Gold Myr;Leaden Myr;Silver Myr;Copper Myr;Plague Myr;Alloy Myr;Manakin;Pilgrim's Eye;Burnished Hart;Solemn Simulacrum;Bloodline Pretender;Etched Oracle;Gemhide Sliver;Manaweft Sliver;Harabaz Druid;Nantuko Elder;Druid of Purification;Patagia Tiger;Quirion Elves;Skyshroud Elf;Treespring Lorian;Urborg Elf;Wirewood Channeler;Heritage Druid;Crypt Ghast;Badgermole Cub;Paradise Plume")
ROCK=L("Sol Ring;Arcane Signet;Mind Stone;Thought Vessel;Fellwar Stone;Commander's Sphere;Thran Dynamo;Hedron Archive;Worn Powerstone;Everflowing Chalice;Coldsteel Heart;Gilded Lotus;Chromatic Lantern;Coalition Relic;Manalith;Prismatic Lens;Star Compass;Guardian Idol;Darksteel Ingot;Pristine Talisman;Springleaf Drum;Azorius Signet;Dimir Signet;Rakdos Signet;Gruul Signet;Selesnya Signet;Orzhov Signet;Izzet Signet;Golgari Signet;Boros Signet;Simic Signet;Talisman of Progress;Talisman of Dominance;Talisman of Indulgence;Talisman of Impulse;Talisman of Unity;Talisman of Hierarchy;Talisman of Creativity;Talisman of Resilience;Talisman of Conviction;Talisman of Curiosity;Grim Monolith;Basalt Monolith;Mana Vault;Mana Crypt;Sisay's Ring;Ur-Golem's Eye;Mox Diamond;Chrome Mox;Lotus Petal;Lion's Eye Diamond;Celestial Prism;Prophetic Prism;Mana Geode;Fractured Powerstone;Cultivator's Caravan;Astral Cornucopia;Skull of Ramos;Heart of Ramos;Eye of Ramos;Horn of Ramos;Paradise Mantle;Jeweled Lotus;Mox Amber;Mox Opal;Pyramid of the Pantheon;Firemind Vessel;Ornithopter of Paradise;Mind's Eye;Charcoal Diamond;Fire Diamond;Moss Diamond;Sky Diamond;Marble Diamond;Wayfarer's Bauble;Cursed Totem;Pentad Prism;Liquimetal Torque;Bonder's Ornament;Patriar's Seal;Gemstone Array;Victory Chimes;Sphere of the Suns;Dreamstone Hedron;Khalni Gem;Mana Cylix;Altar of the Pantheon;Krark-Clan Ironworks;Cryptolith Rite;Earthcraft")
TOKEN=L("Dockside Extortionist;Smothering Tithe;Big Score;Unexpected Windfall;Pitiless Plunderer;Professional Face-Breaker;Goldspan Dragon;Old Gnawbone;Revel in Riches;Tireless Provisioner;Brazen Collector;Storm-Kiln Artist;Captain Lannery Storm;Treasure Map;Strike It Rich;Seize the Spoils;Deadly Dispute;Xorn;Magda, Brazen Outlaw;Ragavan, Nimble Pilferer;Gala Greeters;Monologue Tax;Black Market Connections;Tendershoot Dryad;Sword of Wealth and Power;Awakening Zone;Kozilek's Predator;Emrakul's Hatcher;Nest Invader;Glaring Fleshraker;Catacomb Sifter;Eldrazi Skyspawner;Brood Monitor;Pawn of Ulamog;From Beyond;Sifter of Skulls;Spawning Bed;Gild;Kinnan, Bonder Prodigy;Goldvein Pick;Golden Egg;Hoarding Broodlord;Pirate's Pillage;Inspiring Statuary;Mahadi, Emporium Master;Ziatora's Envoy;Shiny Impetus;Rain of Riches;Galazeth Prismari;Lotho, Corrupt Shirriff;Jolene, the Plunder Queen;Stimulus Package;Tempting Offer;Hellkite Charger;Saheeli, Sublime Artificer;Excavated Wall;Thran Spider;Third Path Iconoclast;Urza, Lord Protector;Hall of Tagsin;Powerstone Fracture;Gix's Command;Mishra's Command;Weakstone's Subjugation;Scrapwork Mutt;Thran Vigil;Glimmerburst;Fallaji Archaeologist;Bitter Reunion")
HASTE=L("Lightning Greaves;Swiftfoot Boots;Thousand-Year Elixir;Concordant Crossroads;Fervor;Urabrask's Forge;In the Presence of Ages")
GROUPS=[LANDS,DORK,ROCK,TOKEN,HASTE]
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
SPECIAL=set(sum(GROUPS,[]))
okl=('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=7 and c.get('layout') in okl]
isI=lambda c: 'Instant' in c['type_line'] or 'Flash' in c.get('oracle_text','')
isC=lambda c: 'Creature' in c['type_line']
def gen(k,ids,cmdr):
    rng=random.Random(7615000+k); C=set(ids)
    taken=set()
    def pick(pool,n):
        p=[x for x in pool if x not in taken and fits(x,C)]; rng.shuffle(p); taken.update(p[:n]); return p[:n]
    lands=pick(LANDS,9)
    special=pick(DORK,14)+pick(ROCK,14)+pick(TOKEN,8)+pick(HASTE,2)
    pool=[c for c in nl if ci(c)<=C and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    sel=[]
    sel+=[c['name'] for c in pool if isC(c) and c.get('cmc',0)<=4][:14]
    sel+=[c['name'] for c in pool if c['name'] not in sel and isI(c)][:8]
    nland=32
    cl=[x for x in 'WUBRG' if x in C]
    nb=nland-len(lands); basics=[]
    for i,x in enumerate(cl):
        n=nb//len(cl)+(1 if i<nb%len(cl) else 0)
        if n: basics.append((BASIC[x],n))
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=99-nland-len(special)-len(sel)
    main=lands+special+sel+rest[:max(need,0)]
    return C,[(n,1) for n in main],basics
KIDS=['G','G','GW','GU','BG','RG','GWU','BRG','RGW','GU','WB','UR','WUBRG','BG','RG','UB']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal' and c.get('cmc',0)>=3]
rng=random.Random(7615000); rng.shuffle(cmdrs)
out=[]; used=set()
for k,ids in enumerate(KIDS):
    ids='' if ids=='C' else ids
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids) and c['name'] not in used),None)
    if cm is None: print('NO',ids); continue
    used.add(cm['name'])
    out.append((k,cm)+gen(k,ids,cm))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tap23): creature and artifact mana audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for k,*_ in out: f.write(', ta26k%02d'%k)
    f.write(')\n}\n\n')
    for k,cm,C,main,basics in out:
        ident=idn(C); did='ta26k-%02d-%s'%(k,(ident or 'c').lower())
        f.write('var ta26k%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tap23 audit deck.",\n'%(k,q(did),q(did),q(ident)))
        f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            if not b: continue
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'],len(main)+sum(c for _,c in basics),[n for n,_ in main if n in SPECIAL])
