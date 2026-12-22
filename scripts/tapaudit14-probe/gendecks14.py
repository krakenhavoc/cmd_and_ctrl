# Probe only (tapaudit14): audit-only 2/3-colour Commander decks around hybrid,
# Phyrexian, X, cost reducers, multi-mana rocks/dorks and {C} costs.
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
PAIN="Adarkar Wastes,Underground River,Sulfurous Springs,Karplusan Forest,Brushland,Caves of Koilos,Shivan Reef,Llanowar Wastes,Battlefield Forge,Yavimaya Coast".split(',')
CHECK="Glacial Fortress,Drowned Catacomb,Dragonskull Summit,Rootbound Crag,Sunpetal Grove,Isolated Chapel,Sulfur Falls,Woodland Cemetery,Clifftop Retreat,Hinterland Harbor".split(',')
SHOCK="Overgrown Tomb,Breeding Pool,Watery Grave,Godless Shrine,Hallowed Fountain,Stomping Ground,Sacred Foundry,Blood Crypt,Steam Vents,Temple Garden".split(',')
BOUNCE="Azorius Chancery,Dimir Aqueduct,Rakdos Carnarium,Gruul Turf,Selesnya Sanctuary,Orzhov Basilica,Izzet Boilerworks,Golgari Rot Farm,Boros Garrison,Simic Growth Chamber".split(',')
CLAND=['Ancient Tomb','Temple of the False God','Eldrazi Temple','Shrine of the Forsaken Gods','Unclaimed Territory','Cavern of Souls','Command Tower']
COND={'B':['Cabal Coffers'],'G':["Gaea's Cradle",'Krosan Verge']}
ROCKS=['Sol Ring','Worn Powerstone','Thran Dynamo','Gilded Lotus','Basalt Monolith','Hedron Archive','Grim Monolith','Mana Vault','Everflowing Chalice','Coveted Jewel','Palladium Myr','Manalith','Mind Stone']
MED={'W':'Pearl Medallion','U':'Sapphire Medallion','B':'Jet Medallion','R':'Ruby Medallion','G':'Emerald Medallion'}
DORKS=["Priest of Titania",'Elvish Archdruid',"Karametra's Acolyte",'Bloom Tender','Overgrown Battlement','Birds of Paradise','Noble Hierarch','Paradise Druid','Incubation Druid','Somberwald Sage','Gilded Goose','Llanowar Elves','Sylvan Caryatid']
RED=['Goblin Electromancer',"Jhoira's Familiar",'Etherium Sculptor','Foundry Inspector','Herald\'s Horn','Cloud Key','Semblance Anvil','Goblin Warchief','Edgewalker','Helm of Awakening']
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
SPECIAL=set(PAIN+CHECK+SHOCK+BOUNCE+CLAND+ROCKS+list(MED.values())+DORKS+RED+['Cabal Coffers',"Gaea's Cradle",'Krosan Verge','Arcane Signet'])
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=8 and c.get('layout') in ('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')]
cost=lambda c:c.get('mana_cost','')
isH=lambda c: re.search(r'\{[WUBRG2]/[WUBRG]\}',cost(c)) is not None
isP=lambda c: '/P}' in cost(c)
isX=lambda c: '{X}' in cost(c)
isC=lambda c: '{C}' in cost(c)
def gen(k,cols,cmdr):
    rng=random.Random(74000+k); C=set(cols)
    L=[]
    def pick(pool,n):
        p=[x for x in pool if x not in L]; rng.shuffle(p); return p[:n]
    pairs=len(C)
    L+=pick([n for n in PAIN if fits(n,C)],2 if pairs==2 else 3)
    L+=pick([n for n in CHECK if fits(n,C)],1 if pairs==2 else 3)
    L+=pick([n for n in SHOCK if fits(n,C)],1 if pairs==2 else 2)
    L+=pick([n for n in BOUNCE if fits(n,C)],1)
    L+=pick(CLAND,5)
    for x in C: L+=[n for n in COND.get(x,[]) if fits(n,C)]
    rocks=pick(ROCKS,7)+[MED[x] for x in C][:2]+['Arcane Signet']
    dorks=pick([n for n in DORKS if fits(n,C)],5)
    red=pick([n for n in RED if fits(n,C)],4)
    pool=[c for c in nl if ci(c)<=C and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    sel=[]
    for f,n in ((isH,8),(isP,5),(isX,7),(isC,4)):
        sel+= [c['name'] for c in pool if f(c) and c['name'] not in sel][:n]
    nb=36-len(L)+ (1 if 'Wastes' else 0)
    wastes=2
    nb=36-len(L)-wastes
    cl=[x for x in 'WUBRG' if x in C]
    basics=[(BASIC[x],nb//len(cl)+(1 if i<nb%len(cl) else 0)) for i,x in enumerate(cl)]+[('Wastes',wastes)]
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=99-36-len(rocks)-len(dorks)-len(red)-len(sel)
    main=L+rocks+dorks+red+sel+rest[:need]
    return C,[(n,1) for n in main],basics,{'H':sum(isH(by[n]) for n in main),'P':sum(isP(by[n]) for n in main),'X':sum(isX(by[n]) for n in main),'C':sum(isC(by[n]) for n in main)}
IDS=['WU','UB','BR','RG','GW','WB','UR','BG','RW','GU','WUB','BRG','GWU','WBG','URW','BGU']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal' and c.get('legalities',{}).get('commander')=='legal']
rng=random.Random(74000); rng.shuffle(cmdrs)
out=[]
for k,ids in enumerate(IDS):
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids)),None)
    if cm is None: print('NO',ids); continue
    out.append((k,cm)+gen(k,ids,cm))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tapaudit14): audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for k,*_ in out: f.write(', ta14k%02d'%k)
    f.write(')\n}\n\n')
    for k,cm,C,main,basics,st in out:
        ident=idn(C); did='ta14k-%02d-%s'%(k,ident.lower())
        f.write('var ta14k%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tapaudit14 audit deck.",\n'%(k,q(did),q(did),q(ident)))
        f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'],len(main)+sum(c for _,c in basics),st)
