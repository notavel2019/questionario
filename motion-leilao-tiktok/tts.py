import subprocess,wave,json
lines=[
 (0,4,"Você colocaria um produto da sua loja em leilão durante uma laive?"),
 (4,10,"O TikTok Shop oferece esse recurso para vendedores selecionados."),
 (10,15,"Você define o lance inicial, e quem oferece mais vence."),
 (15,22,"Mas atenção: ao converter um anúncio comum em leilão, ele deixa de aparecer nas buscas."),
 (22,26,"Eu testaria com um item separado e um lance inicial rentável."),
 (26,30,"E você? Qual produto colocaria em leilão?")]
for i,(a,b,t) in enumerate(lines):
    scale=1.0
    while True:
        subprocess.run(['piper','-m','pt_BR-faber-medium.onnx','--length-scale',str(scale),'-f',f'l{i}.wav'],input=t.encode(),check=True,capture_output=True)
        subprocess.run(['ffmpeg','-y','-v','error','-i',f'l{i}.wav','-af','silenceremove=start_periods=1:start_threshold=-45dB,areverse,silenceremove=start_periods=1:start_threshold=-45dB,areverse',f't{i}.wav'],check=True)
        w=wave.open(f't{i}.wav');d=w.getnframes()/w.getframerate()
        if d<=b-a-0.35 or scale<0.72: break
        scale-=0.04
    print(i,b-a,round(d,2),round(scale,2))
