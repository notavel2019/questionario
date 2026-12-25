import wave,json,numpy as np,subprocess
SR=44100;mix=np.zeros(SR*30)
def put(x,t,g=1):
    i=int(t*SR);n=min(len(x),len(mix)-i);mix[i:i+n]+=g*x[:n]
def tone(f,d,dec=8): t=np.arange(int(d*SR))/SR;return np.sin(2*np.pi*f*t)*np.exp(-dec*t)*np.minimum(1,t*400)
rng=np.random.default_rng(1)
def whoosh(d=.5):
    n=int(d*SR);x=np.convolve(rng.standard_normal(n),np.ones(24)/24,'same');return x*np.sin(np.linspace(0,np.pi,n))**2
def knock(): return tone(180,.4,18)+.6*tone(430,.4,30)+.5*rng.standard_normal(int(.4*SR))[:int(.4*SR)]*np.exp(-np.arange(int(.4*SR))/SR*90)
for t in [0,3.75,9.8,14.8,21.8,25.75]: put(whoosh(),t,.35)
for t in [1,2,3]: put(tone(880,.15,25),t,.18)
for t,f in [(4.9,900),(6.3,1100),(7.9,1320)]: put(tone(f,.5)+.5*tone(f*1.5,.5),t,.2)
for t in [10.0,10.5,11.5]: put(tone(1000,.18,20),t,.22)
put(tone(1500,.6,5),12.5,.22);put(knock(),12.5,.5)
for t in [15.05,15.4]: put(tone(330,.3,6)+tone(311,.3,6),t,.17)
put(whoosh(1.4),17.3,.4)
for i in range(6): put(tone(1800,.05,60),22.5+i*.2,.1)
for f,d in [(660,0),(880,.12),(1100,.24)]: put(tone(f,.4),24.4+d,.18)
put(knock(),26.55,.9)
starts=[0,4,10,15,22,26]
texts=["Você colocaria um produto da sua loja em leilão durante uma live?","O TikTok Shop oferece esse recurso para vendedores selecionados.","Você define o lance inicial, e quem oferece mais vence.","Mas atenção: ao converter um anúncio comum em leilão, ele deixa de aparecer nas buscas.","Eu testaria com um item separado e um lance inicial rentável.","E você? Qual produto colocaria em leilão?"]
chunks=[["Você colocaria um produto","da sua loja em leilão","durante uma live?"],["O TikTok Shop oferece","esse recurso para","vendedores selecionados."],["Você define o lance inicial,","e quem oferece mais vence."],["Mas atenção:","ao converter um anúncio","comum em leilão, ele deixa","de aparecer nas buscas."],["Eu testaria com um item","separado e um lance","inicial rentável."],["E você? Qual produto","colocaria em leilão?"]]
cues=[]
for i,a in enumerate(starts):
    assert ' '.join(chunks[i])==texts[i]
    subprocess.run(['ffmpeg','-y','-v','error','-i',f't{i}.wav','-ar',str(SR),'-ac','1',f'r{i}.wav'],check=True)
    w=wave.open(f'r{i}.wav');x=np.frombuffer(w.readframes(w.getnframes()),np.int16)/32768;d=len(x)/SR
    s=a+(.7 if i==5 else .2);put(x/np.abs(x).max(),s,.85)
    tot=sum(map(len,chunks[i]));c=s
    for k in chunks[i]:
        e=c+d*len(k)/tot;cues.append([round(c,2),round(e,2),k]);c=e
    cues[-1][1]+=.3
json.dump(cues,open('vo.json','w'),ensure_ascii=False)
mix/=max(1,np.abs(mix).max()/.95)
w=wave.open('mix.wav','w');w.setnchannels(1);w.setsampwidth(2);w.setframerate(SR);w.writeframes((mix*32767).astype(np.int16).tobytes())
