const {chromium}=require('playwright'),{spawn}=require('child_process'),http=require('http'),fs=require('fs'),path=require('path');
const mime={'.js':'text/javascript','.html':'text/html','.json':'application/json','.woff2':'font/woff2'};
const srv=http.createServer((q,r)=>{const f=path.join(__dirname,q.url==='/'?'index.html':q.url);fs.readFile(f,(e,d)=>{if(e){r.statusCode=404;return r.end()}r.setHeader('content-type',mime[path.extname(f)]||'');r.end(d)})});
(async()=>{await new Promise(ok=>srv.listen(0,'127.0.0.1',ok));
const b=await chromium.launch({args:['--use-gl=angle','--use-angle=swiftshader','--enable-unsafe-swiftshader']});
const pg=await b.newPage({viewport:{width:1080,height:1920}});
pg.on('pageerror',e=>console.log('ERR',e.message));
await pg.goto(`http://127.0.0.1:${srv.address().port}/`);await pg.waitForFunction('window.ready');
const stills=process.argv.slice(2).map(Number);
if(stills.length){for(const t of stills){await pg.evaluate(t=>seek(t),t);await pg.screenshot({path:`s_${t}.png`})}}
else{const ff=spawn('ffmpeg',['-y','-v','error','-f','image2pipe','-framerate','30','-i','-','-i','mix.wav','-af','loudnorm=I=-14:TP=-1.5','-ar','48000','-c:v','libx264','-crf','20','-preset','medium','-pix_fmt','yuv420p','-c:a','aac','-b:a','192k','-t','30','-movflags','+faststart','out.mp4'],{stdio:['pipe','inherit','inherit']});
for(let i=0;i<900;i++){await pg.evaluate(t=>seek(t),i/30);const s=await pg.screenshot({type:'jpeg',quality:94});if(!ff.stdin.write(s))await new Promise(ok=>ff.stdin.once('drain',ok));}
ff.stdin.end();await new Promise(ok=>ff.on('close',ok));console.log('ok')}
await b.close();srv.close()})();
