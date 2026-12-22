# Probe only (tapaudit11): audit-only 4/5-colour Commander decks and 40-card cube decks.
import json,random,sys
S=sys.argv[1]
d=json.load(open(S+'/cards.json'))
cat={l.split('\t')[0] for l in open(S+'/catalog.tsv')}
by={}
for c in d:
    if c.get('oracle_id') in cat and c.get('layout') not in ('token','emblem','art_series','double_faced_token'): by.setdefault(c['name'],c)
def ci(c): return set(c.get('color_identity',[]))
def legal(c,f='commander'): return c.get('legalities',{}).get(f)=='legal'
BASIC={'W':'Plains','U':'Island','B':'Swamp','R':'Mountain','G':'Forest'}
TYPE={v:k for k,v in BASIC.items()}
FILTER="Mystic Gate,Sunken Ruins,Graven Cairns,Fire-Lit Thicket,Wooded Bastion,Fetid Heath,Cascade Bluffs,Twilight Mire,Rugged Prairie,Flooded Grove,Darkwater Catacombs,Shadowblood Ridge,Mossfire Valley,Sungrass Prairie,Skycloud Expanse,Silent Clearing".split(',')
FETCH2="Polluted Delta,Flooded Strand,Bloodstained Mire,Wooded Foothills,Windswept Heath,Marsh Flats,Scalding Tarn,Verdant Catacombs,Arid Mesa,Misty Rainforest".split(',')
FETCHANY="Prismatic Vista,Fabled Passage,Evolving Wilds,Terramorphic Expanse".split(',')
PAIN="Adarkar Wastes,Underground River,Sulfurous Springs,Karplusan Forest,Brushland,Caves of Koilos,Shivan Reef,Llanowar Wastes,Battlefield Forge,Yavimaya Coast".split(',')
BOUNCE="Azorius Chancery,Dimir Aqueduct,Rakdos Carnarium,Gruul Turf,Selesnya Sanctuary,Orzhov Basilica,Izzet Boilerworks,Golgari Rot Farm,Boros Garrison,Simic Growth Chamber".split(',')
SHOCK="Overgrown Tomb,Breeding Pool,Watery Grave,Godless Shrine,Hallowed Fountain,Stomping Ground,Sacred Foundry,Blood Crypt,Steam Vents,Temple Garden".split(',')
TRI="Raffine's Tower,Zagoth Triome,Ketria Triome,Indatha Triome,Savai Triome,Raugrin Triome,Spara's Headquarters,Xander's Lounge,Ziatora's Proving Ground,Jetmir's Garden".split(',')
SIGNET="Azorius Signet,Dimir Signet,Rakdos Signet,Gruul Signet,Selesnya Signet,Orzhov Signet,Izzet Signet,Golgari Signet,Boros Signet,Simic Signet".split(',')
TALIS="Talisman of Progress,Talisman of Dominance,Talisman of Indulgence,Talisman of Impulse,Talisman of Unity,Talisman of Hierarchy,Talisman of Creativity,Talisman of Resilience,Talisman of Conviction,Talisman of Curiosity".split(',')
TREAS="Smothering Tithe,Dockside Extortionist,Big Score,Unexpected Windfall,Pitiless Plunderer,Goldspan Dragon,Professional Face-Breaker,Xorn,Jewel Thief,Prosperous Innkeeper,Tireless Provisioner,Deadly Dispute,Strike It Rich,Seize the Spoils".split(',')
def fits(n,C): return ci(by[n])<=C
def fetchfits(n,C):
    t=by[n]['oracle_text']; return sum(1 for b,x in TYPE.items() if b in t and x in C)>=2
SPECIAL=set(FILTER+FETCH2+FETCHANY+PAIN+BOUNCE+SHOCK+TRI+SIGNET+TALIS+TREAS+['City of Brass','Mana Confluence','Sol Ring','Mind Stone','Arcane Signet',"Commander's Sphere",'Command Tower','Exotic Orchard','Fellwar Stone'])
nonland=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and 'X' not in c.get('mana_cost','') and c.get('mana_cost') and c.get('cmc',0)<=7 and c.get('layout') in ('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')]
def gen_cmd(k,cmdr):
    rng=random.Random(45000+k); C=ci(cmdr)
    L=[]
    pick=lambda pool,n:(lambda p:(rng.shuffle(p),p[:n])[1])([x for x in pool if x not in L])
    L+=pick([n for n in FILTER if fits(n,C)],5)
    L+=pick([n for n in FETCH2 if fetchfits(n,C)],3)+pick(FETCHANY,2)
    L+=pick([n for n in PAIN if fits(n,C)],4)
    L+=pick([n for n in BOUNCE if fits(n,C)],3)
    L+=['City of Brass','Mana Confluence','Command Tower','Exotic Orchard']
    L+=pick([n for n in SHOCK if fits(n,C)],2)+pick([n for n in TRI if fits(n,C)],1)
    rocks=['Sol Ring','Arcane Signet']+pick([n for n in SIGNET if fits(n,C)],2)+pick([n for n in TALIS if fits(n,C)],3)+[rng.choice(["Commander's Sphere",'Fellwar Stone','Mind Stone'])]
    tre=pick([n for n in TREAS if fits(n,C) and legal(by[n])],4)
    nb=36-len(L)
    cols=[x for x in 'WUBRG' if x in C]
    basics=[(BASIC[x],nb//len(cols)+(1 if i<nb%len(cols) else 0)) for i,x in enumerate(cols)]
    pool=[c for c in nonland if ci(c)<=C and legal(c) and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    gold=[c for c in pool if len(ci(c))>=2][:16]
    rest=[c for c in pool if len(ci(c))<2]
    need=99-36-len(rocks)-len(tre)-len(gold)
    spells=[c['name'] for c in gold]+[c['name'] for c in rest[:need]]
    return C,[(n,1) for n in L+rocks+tre+spells],basics
def gen_cube(k,cols):
    rng=random.Random(46000+k); C=set(cols)
    L=[]
    pick=lambda pool,n:(lambda p:(rng.shuffle(p),p[:n])[1])([x for x in pool if x not in L])
    L+=pick([n for n in FILTER if fits(n,C)],2)+pick([n for n in FETCH2 if fetchfits(n,C)],2)+pick(FETCHANY,1)
    L+=pick([n for n in PAIN if fits(n,C)],2)+pick([n for n in BOUNCE if fits(n,C)],1)+pick([n for n in SHOCK if fits(n,C)],1)
    L+=[rng.choice(['City of Brass','Mana Confluence'])]
    rocks=pick([n for n in SIGNET+TALIS if fits(n,C)],2)+[rng.choice(['Sol Ring','Mind Stone','Arcane Signet'])]
    tre=pick([n for n in TREAS if fits(n,C)],2)
    nb=17-len(L)
    cl=[x for x in 'WUBRG' if x in C]
    basics=[(BASIC[x],nb//len(cl)+(1 if i<nb%len(cl) else 0)) for i,x in enumerate(cl)]
    pool=[c for c in nonland if ci(c)<=C and ci(c) and legal(c,'vintage') and c.get('cmc',0)<=6]
    rng.shuffle(pool)
    gold=[c for c in pool if len(ci(c))>=2][:5]; rest=[c for c in pool if len(ci(c))<2]
    need=40-17-len(rocks)-len(tre)-len(gold)
    spells=[c['name'] for c in gold]+[c['name'] for c in rest[:need]]
    return C,[(n,1) for n in L+rocks+tre+spells],basics
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and len(ci(c))>=4 and legal(c) and c.get('layout')=='normal']
rng=random.Random(45000); rng.shuffle(cmdrs)
cmdrs=[c for c in cmdrs if len(ci(c))==4][:6]+[c for c in cmdrs if len(ci(c))==5][:6]
cmd=[('cmd',k,cmdrs[k])+gen_cmd(k,cmdrs[k]) for k in range(12)]
CUBE=['WU','UB','BR','RG','GW','WB','UR','BG','RW','GU','WUB','UBR','BRG','RGW','GWU','WBG','URW','BGU','RWB','GUR']
cube=[('cube',k,None)+gen_cube(k,c) for k,c in enumerate(CUBE)]
q=json.dumps
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport (\n\t"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\t"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"\n)\n\n// Probe only (tapaudit11): audit decks. Never merge.\n\nvar _ = game.FormatStandard\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for kind,k,*_ in cmd+cube: f.write(', ta11%s%02d'%(kind,k))
    f.write(')\n}\n\n')
    for kind,k,cm,C,main,basics in cmd+cube:
        ident=idn(C); did='ta11%s-%02d-%s'%('c' if kind=='cube' else 'k',k,ident.lower())
        f.write('var ta11%s%02d = decks.Deck{\n\t%sID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tapaudit11 audit deck.",\n'%(kind,k,'Format: game.FormatStandard, ' if kind=='cube' else '',q(did),q(did),q(ident)))
        if cm: f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE[b]),c))
        f.write('\t},\n}\n\n')
for kind,k,cm,C,main,basics in cmd+cube:
    print(kind,k,cm['name'] if cm else '',idn(C),len(main)+sum(c for _,c in basics))
