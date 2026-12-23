import json,sys,glob,os,collections
d=sys.argv[1]; soft='-s' in sys.argv
cnt=collections.Counter(); n=0; nw=0; ns=0
for f in sorted(glob.glob(d+'/[am]*.jsonl')):
    b0=os.path.basename(f); t=int(b0[1:-6]); SA=int(os.environ.get('SA','7620000')); SB=int(os.environ.get('SB','7621000')); base=SA if b0[0]=='a' else SB
    for l in open(f):
        r=json.loads(l)
        if 'a' in r and r['n']>0: n+=1
        if 'chosen' not in r: continue
        if r.get('soft'): ns+=1
        else: nw+=1
        if r.get('soft') and not soft: continue
        c=r['chosen'];b=r['better']
        diff={k:(c[k],b[k]) for k in ('Life','Sacs','Cards','Energy','Keep','Left','Held','Colours','Abil') if c[k]!=b[k]}
        print(b0[0]+str(t),base+100*t+r['seq'],'r%d'%r['turn'],'SOFT' if r.get('soft') else 'WORSE',r['kind'],'inst' if r['inst'] else '',r['step'],r['card'],r['cost'],diff)
        print('   chosen',c['Used'],'pool',c['Pool'],'pool0',r['pool0']); print('   better',b['Used'],'pool',b['Pool'],'locks',r['locks'])
        print('   board',r['board']); print('   hand',r['hand']); print('   abil',c.get('AbilNames'))
print('payments',n,'worse',nw,'soft',ns)
