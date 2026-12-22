import re,sys,glob,os
def load(d):
    out={}
    for f in glob.glob(d+'/[am]*.md'):
        for l in open(f):
            m=re.match(r'\s*game \d+/\d+ seed (\d+): (.*)',l)
            if m: out[int(m.group(1))]=m.group(2).split(' in ')[0]
    return out
a=load(sys.argv[1]);b=load(sys.argv[2])
common=set(a)&set(b); same=sum(1 for s in common if a[s]==b[s])
print('games',len(common),'same end',same)
for s in sorted(common):
    if a[s]!=b[s]: print(s,a[s],'|',b[s])
