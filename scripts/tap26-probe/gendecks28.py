# Probe only (tap26): convoke, delve, improvise, affinity, cost reducers, X spells beside reducers, Treasures. Was (tap25): X spells and X abilities, Treasure makers, X-only mana. Was (tap24): manlands, utility lands and permanents with coloured activations, duals, instants. Was (tap21): audit-only Commander decks heavy on colour fixing:
# filter lands, tri-lands and triomes, fetch lands with typed duals,
# Signets, Talismans, Arcane Signet and other any-colour rocks, Treasure
# makers, Birds and other mana creatures, and many coloured instants.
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
FILTER="Mystic Gate,Sunken Ruins,Graven Cairns,Fire-Lit Thicket,Wooded Bastion,Fetid Heath,Cascade Bluffs,Twilight Mire,Rugged Prairie,Flooded Grove,Skycloud Expanse,Darkwater Catacombs,Shadowblood Ridge,Mossfire Valley,Sungrass Prairie,Desolate Mire,Ferrous Lake,Viridescent Bog,Sunscorched Divide,Overflowing Basin".split(',')
TRI="Arcane Sanctum,Crumbling Necropolis,Jungle Shrine,Savage Lands,Seaside Citadel,Mystic Monastery,Nomad Outpost,Opulent Palace,Sandsteppe Citadel,Frontier Bivouac,Indatha Triome,Ketria Triome,Raugrin Triome,Savai Triome,Zagoth Triome,Jetmir's Garden,Spara's Headquarters,Raffine's Tower,Xander's Lounge,Ziatora's Proving Ground,Ancient Den".split(',')
DUAL="Tundra,Underground Sea,Badlands,Taiga,Savannah,Scrubland,Volcanic Island,Bayou,Plateau,Tropical Island,Hallowed Fountain,Watery Grave,Blood Crypt,Stomping Ground,Temple Garden,Godless Shrine,Steam Vents,Overgrown Tomb,Sacred Foundry,Breeding Pool,Prairie Stream,Sunken Hollow,Smoldering Marsh,Cinder Glade,Canopy Vista".split(',')
FETCH="Evolving Wilds,Terramorphic Expanse,Fabled Passage,Prismatic Vista,Polluted Delta,Flooded Strand,Bloodstained Mire,Wooded Foothills,Windswept Heath,Marsh Flats,Scalding Tarn,Verdant Catacombs,Arid Mesa,Misty Rainforest".split(',')
ANY="Command Tower,Exotic Orchard,City of Brass,Mana Confluence,Reflecting Pool,Path of Ancestry,Unclaimed Territory,Forbidden Orchard,Plaza of Harmony,Gemstone Caverns,Grand Coliseum,Thriving Bluff,Thriving Grove,Thriving Heath,Thriving Isle,Thriving Moor".split(',')
ROCK="Azorius Signet,Dimir Signet,Rakdos Signet,Gruul Signet,Selesnya Signet,Orzhov Signet,Izzet Signet,Golgari Signet,Boros Signet,Simic Signet,Talisman of Progress,Talisman of Dominance,Talisman of Indulgence,Talisman of Impulse,Talisman of Unity,Talisman of Hierarchy,Talisman of Creativity,Talisman of Resilience,Talisman of Conviction,Talisman of Curiosity,Arcane Signet,Commander's Sphere,Fellwar Stone,Chromatic Lantern,Coalition Relic,Manalith,Prismatic Lens,Mind Stone,Sol Ring,Mana Prism,Star Compass,Guardian Idol,Darksteel Ingot,Pristine Talisman,Springleaf Drum".split(',')
DORK="Birds of Paradise,Llanowar Elves,Elvish Mystic,Noble Hierarch,Avacyn's Pilgrim,Elves of Deep Shadow,Sylvan Caryatid,Paradise Druid,Bloom Tender,Fyndhorn Elves,Arbor Elf,Utopia Sprawl,Wild Growth,Ignoble Hierarch,Gilded Goose,Delighted Halfling,Incubation Druid,Bird of Paradise,Lotus Cobra,Faeburrow Elder,Priest of Titania,Deathrite Shaman".split(',')
TREAS="Dockside Extortionist,Smothering Tithe,Big Score,Unexpected Windfall,Pitiless Plunderer,Professional Face-Breaker,Goldspan Dragon,Old Gnawbone,Revel in Riches,Tireless Provisioner,Prosperous Innkeeper,Brazen Collector,Storm-Kiln Artist,Captain Lannery Storm,Treasure Map,Strike It Rich,Seize the Spoils,Deadly Dispute,Mahadi, Emporium Master,Xorn,Magda, Brazen Outlaw,Ragavan, Nimble Pilferer,Gala Greeters,Monologue Tax,Black Market Connections,Tendershoot Dryad".split(',')
MANL="Restless Bivouac,Restless Cottage,Restless Anchorage,Restless Ridgeline,Restless Vents,Restless Reef,Restless Prairie,Restless Spire,Restless Fortress,Restless Vinestalk,Raging Ravine,Celestial Colonnade,Treetop Village,Faerie Conclave,Lavaclaw Reaches,Creeping Tar Pit,Stirring Wildwood,Lumbering Falls,Needle Spires,Hissing Quagmire,Shambling Vent,Wandering Fumarole,Ghitu Encampment,Forbidding Watchtower,Spawning Pool,Lair of the Hydra".split(',')
UTIL="Kessig Wolf Run,Gavony Township,Vault of the Archangel,Castle Vantress,Castle Ardenvale,Nephalia Drownyard,Desolate Lighthouse,Grim Backwoods,Kjeldoran Outpost,Shivan Gorge,Mount Doom,Vitu-Ghazi, the City-Tree,Sunhome, Fortress of the Legion,Castle Embereth,Castle Locthwain,Slayers' Stronghold,Skarrg, the Rage Pits,Kor Haven,Argoth, Sanctum of Nature,Kher Keep,Orzhova, the Church of Deals,Nivix, Aerie of the Firemind,Spectacle Summit,Titan's Grave,Fields of Strife,Forum of Amity,Paradox Gardens,Duskmantle, House of Shadow,Novijen, Heart of Progress,Volrath's Stronghold,Academy Ruins,Realm of Koh,Agna Qel'a,Fire Nation Palace,Kishla Village".split(',')
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
REDUCE="Goblin Electromancer,Urza's Incubator,Herald's Horn,Goblin Warchief,Etherium Sculptor,Foundry Inspector,Jhoira's Familiar,Semblance Anvil,Ruby Medallion,Sapphire Medallion,Jet Medallion,Pearl Medallion,Emerald Medallion,Cloud Key,Goblin Anarchomancer,Edgewalker,Heartless Summoning,Dragonspeaker Shaman,Krosan Drover,The Ur-Dragon,Grand Arbiter Augustin IV,Biomancer's Familiar,Nightscape Familiar,Sunscape Familiar,Thornscape Familiar,Thunderscape Familiar,Stormscape Familiar,Daru Warchief,Warchief Giant,Ghirapur Aether Grid,Bontu's Monument,Hazoret's Monument,Oketra's Monument,Kefnet's Monument,Rhonas's Monument".split(",")
ARTS="Ornithopter,Memnite,Mishra's Bauble,Signal Pest,Bone Saw,Chromatic Star,Chromatic Sphere,Ichor Wellspring,Prophetic Prism,Whirler Rogue,Sai, Master Thopterist,Pia Nalaar,Thopter Engineer,Tireless Tracker,Academy Manufactor,Myr Battlesphere,Thopter Spy Network,Retrofitter Foundry,Saheeli, Sublime Artificer,Efficient Construction,Breya's Apprentice,Darksteel Citadel,Seat of the Synod,Vault of Whispers,Great Furnace,Tree of Tales,Ancient Den,Frogmite,Myr Enforcer".split(",")
TOKS="Raise the Alarm,Secure the Wastes,Krenko, Mob Boss,Dragon Fodder,Beetleback Chief,Hordeling Outburst,Avenger of Zendikar,Tendershoot Dryad,Scute Swarm,Captain of the Watch,Siege-Gang Commander,Bitterblossom,Young Pyromancer,Lingering Souls,Spectral Procession,Elspeth, Sun's Champion,Battle Screech,Llanowar Elves,Elvish Mystic,Saproling Migration,Sprout Swarm,Midnight Haunting".split(",")
XONLY="Rosheen Meanderer,Elementalist's Palette,Helga, Skittish Seer,Troyan, Gutsy Explorer,Anina, Natural Parallelist".split(',')
BIG="Thran Dynamo,Gilded Lotus,Everflowing Chalice,Worn Powerstone,Hedron Archive,Basalt Monolith,Grim Monolith,Cabal Coffers,Nykthos, Shrine to Nyx,Gaea's Cradle,Ancient Tomb,Mana Vault,Sol Ring,Coalition Relic,Jeweled Lotus".split(',')
def isX(c):
    if '{X}' in c.get('mana_cost',''): return True
    for l in c.get('oracle_text','').split('\n'):
        if ':' in l and '{X}' in l.split(':')[0] and len(l.split(':')[0])<40: return True
    return False
SPECIAL=set(FILTER+TRI+DUAL+FETCH+ANY+ROCK+DORK+TREAS+MANL+UTIL+XONLY+BIG+REDUCE+ARTS+TOKS)
KW=lambda c,k: k in c.get('keywords',[])
isAlt=lambda c: any(KW(c,k) for k in ('Convoke','Delve','Improvise','Affinity'))
okl=('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=7 and c.get('layout') in okl]
cost=lambda c:c.get('mana_cost','')
pips=lambda c: len(re.findall(r'\{[WUBRG]\}',cost(c)))
cols=lambda c: len(set(re.findall(r'\{([WUBRG])\}',cost(c))))
isI=lambda c: 'Instant' in c['type_line'] or 'Flash' in c.get('oracle_text','')
def gen(k,ids,cmdr):
    rng=random.Random(7870000+k); C=set(ids)
    taken=set()
    def pick(pool,n):
        p=[x for x in pool if x not in taken and fits(x,C) and (len(C)==1 or len(ci(by[x]))!=1 or x in BASIC.values())]; rng.shuffle(p); taken.update(p[:n]); return p[:n]
    L=pick(DUAL,6)+pick(TRI,1)+pick(ANY,3)+pick(['Seat of the Synod','Vault of Whispers','Great Furnace','Tree of Tales','Ancient Den','Darksteel Citadel'],2)
    rocks=pick(REDUCE,7)+pick(ARTS,8)+pick(TOKS,5)+pick(BIG,2)+pick(ROCK,4)+pick(DORK,2)+pick(TREAS,7)
    pool=[c for c in nl if ci(c)<=C and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    sel=[]
    sink=lambda c: 'Land' not in c['type_line'] and any(re.search(r'\{[WUBRG]\}',l.split(':')[0]) and '{T}' not in l.split(':')[0] for l in c.get('oracle_text','').split('\n') if ':' in l and not l.startswith('Cycling') and l.split(':')[0].count('{')>0 and len(l.split(':')[0])<30)
    FAV="Hydroid Krasis,Finale of Devastation,Genesis Wave,Torment of Hailfire,Exsanguinate,Walking Ballista,Stonecoil Serpent,Crackle with Power,Rolling Earthquake,Hangarback Walker,Villainous Wealth,Ingenious Prodigy,Blue Sun's Zenith,Stroke of Genius,Mind Spring,Fireball,Earthquake,Banefire,Comet Storm,Secret Rendezvous,Pull from Tomorrow,Awaken the Woods,Hooded Hydra,Primordial Hydra,Ugin's Conjurant,Endless One,Chalice of the Void,Everflowing Chalice,Treasure Vault,Helm of Obedience,Mirror Entity,Steel Hellkite,Shark Typhoon,Spell Burst,Squall Line,Hurricane,Martial Coup,Entreat the Angels,Wrath of the Skies,Ugin, the Ineffable,Chandra, Awakened Inferno,Profane Command,Decree of Pain,Gelatinous Genesis,Repeal,Spell Swindle,Commence the Endgame,Biomass Mutation,Kessig Wolf Run,Magus of the Candelabra,Mishra's Bauble".split(',')
    sel+=[c['name'] for c in pool if c['name'] not in sel and isAlt(c)][:20]
    taken.update(sel)
    sel+=[c['name'] for c in pool if c['name'] not in sel and isX(c)][:6]
    sel+=[c['name'] for c in pool if c['name'] not in sel and isI(c) and pips(c)>=1][:6]
    nland=36
    cl=[x for x in 'WUBRG' if x in C]
    nb=nland-len(L); basics=[]
    for i,x in enumerate(cl):
        n=nb//len(cl)+(1 if i<nb%len(cl) else 0)
        if n: basics.append((BASIC[x],n))
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=99-nland-len(rocks)-len(sel)
    main=L+rocks+sel+rest[:max(need,0)]
    return C,[(n,1) for n in main],basics
KIDS=['RG','GW','WB','UB','UR','BR','RW','GU','WU','BG','RGW','GWU','WUB','UBR','BRG','BGU']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if c['name']!='The Ur-Dragon']
cmdrs=[c for c in cmdrs if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal' and c.get('cmc',0)>=3]
rng=random.Random(7870000); rng.shuffle(cmdrs)
out=[]; used=set()
for k,ids in enumerate(KIDS):
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids) and c['name'] not in used),None)
    if cm is None: print('NO',ids); continue
    used.add(cm['name'])
    out.append((k,cm)+gen(k,ids,cm))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tap26): alternative-cost audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for k,*_ in out: f.write(', ta28k%02d'%k)
    f.write(')\n}\n\n')
    for k,cm,C,main,basics in out:
        ident=idn(C); did='ta28k-%02d-%s'%(k,ident.lower())
        f.write('var ta28k%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tap26 audit deck.",\n'%(k,q(did),q(did),q(ident)))
        f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'],len(main)+sum(c for _,c in basics),[n for n,_ in main if n in SPECIAL])
