import * as THREE from './node_modules/three/build/three.module.js';
import {RoundedBoxGeometry as RB} from './node_modules/three/examples/jsm/geometries/RoundedBoxGeometry.js';
const $=id=>document.getElementById(id);
const cl=(x,a=0,b=1)=>Math.min(b,Math.max(a,x));
const p=(t,a,d=.5)=>cl((t-a)/d);
const out=x=>1-(1-x)**3, io=x=>x<.5?4*x*x*x:1-(-2*x+2)**3/2, back=x=>1+2.7*(x-1)**3+1.7*(x-1)**2;
const R=new THREE.WebGLRenderer({canvas:$('c'),alpha:true,antialias:true,preserveDrawingBuffer:true});
R.setSize(1080,1920);R.shadowMap.enabled=true;R.shadowMap.type=THREE.PCFSoftShadowMap;
const scene=new THREE.Scene(), cam=new THREE.PerspectiveCamera(32,1080/1920,.1,100);
cam.position.set(0,2.2,17);cam.lookAt(0,0,0);
scene.add(new THREE.HemisphereLight(0xdfe8ff,0x101a40,1.5));
const dl=new THREE.DirectionalLight(0xffffff,2.4);dl.position.set(4,8,6);dl.castShadow=true;dl.shadow.mapSize.set(1024,1024);scene.add(dl);
const rim=new THREE.PointLight(0xff7a1a,60,20);rim.position.set(-4,1,2);scene.add(rim);
const mat=(c,r=.35,m=.1)=>new THREE.MeshStandardMaterial({color:c,roughness:r,metalness:m});
const add=(g,geo,m,x=0,y=0,z=0)=>{const o=new THREE.Mesh(geo,m);o.position.set(x,y,z);o.castShadow=o.receiveShadow=true;g.add(o);return o};
// produto sobre pedestal
const stage=new THREE.Group();scene.add(stage);
add(stage,new THREE.CylinderGeometry(2,2.2,.5,64),mat(0x2b4aa0),0,-1.9);
add(stage,new THREE.CylinderGeometry(2.6,2.8,.4,64),mat(0x14265c),0,-2.35);
add(stage,new THREE.TorusGeometry(2.02,.07,16,90),new THREE.MeshBasicMaterial({color:0xff7a1a}),0,-1.66).rotation.x=Math.PI/2;
const prod=new THREE.Group();stage.add(prod);
add(prod,new RB(1.9,2.3,1.3,5,.22),mat(0xff7a1a,.3));
add(prod,new RB(1.35,.65,.08,3,.04),mat(0xffffff,.5),0,0,.66);
add(prod,new THREE.CylinderGeometry(.42,.42,.35,32),mat(0x2ee67c,.3),0,1.3);
// martelo (origem no cabo)
const gavel=new THREE.Group();scene.add(gavel);
const wood=mat(0x9a5524,.4), gold=mat(0xf0b84a,.25,.7);
add(gavel,new THREE.CylinderGeometry(.14,.17,2.6,24),wood,-1.3).rotation.z=Math.PI/2;
const head=new THREE.Group();head.position.x=-2.6;gavel.add(head);
add(head,new THREE.CylinderGeometry(.48,.48,1.5,40),wood);
for(const y of[-.55,.55])add(head,new THREE.CylinderGeometry(.53,.53,.18,40),gold,0,y);
const block=add(scene,new THREE.CylinderGeometry(.9,1,.35,48),wood);
// moedas/partículas
const bits=[...Array(36)].map((_,i)=>add(scene,new THREE.CylinderGeometry(.11,.11,.035,20),i%3?gold:mat(0x2ee67c),Math.sin(i*91)*4.2,0,-2-(i%5)));

function three(t){
  stage.visible=t<4||(t>=22&&t<26); gavel.visible=t<4||t>=26; block.visible=t>=26;
  bits.forEach((b,i)=>{b.position.y=((i*.77+t*.6)%12)-6;b.rotation.set(t*2+i,t+i,0)});
  if(t<4){
    const k=out(p(t,0,.8)), z=io(p(t,3.1,.9));
    stage.position.set(0,-.3,0);stage.scale.setScalar((.4+.6*k)*(1+z*.45));
    prod.rotation.y=-.5+t*.45;prod.position.y=.1+Math.sin(t*2)*.1;
    cam.position.set(0,2.2,21-4*k-t*.4);
    gavel.scale.setScalar(.7);gavel.position.set(3.8,1.5,1.2);
    gavel.rotation.set(0,0,-.6-.5*Math.sin(cl((t-1.2)/.9)*Math.PI)+.5*p(t,2.1,.15));
  }else if(t<26){
    cam.position.set(0,2.2,17);
    stage.position.set(-1.55,.55,0);stage.scale.setScalar(.56*out(p(t,22,.6)));
    prod.rotation.y=-.4+(t-22)*.4;prod.position.y=.1+Math.sin(t*2)*.08;
  }else{
    cam.position.set(0,2.2,17);
    const hit=26.55, a= t<hit-.25? -1.1*out(p(t,26,.3)) : t<hit? -1.1+1.1*((t-hit+.25)/.25)**2 : -.12*Math.sin(p(t,hit,.35)*Math.PI);
    block.position.set(-.9,-1.05,0);
    gavel.scale.setScalar(.85);gavel.position.set(1.31,0,0);
    gavel.rotation.set(0,0,-a*.7);
  }
  cam.lookAt(0,0,0);R.render(scene,cam);
}
const pop=(el,t,a,extra='')=>{const k=p(t,a,.4);el.style.opacity=cl(k*3);el.style.transform=`${extra} scale(${.6+.4*back(k)})`};
const keys=$('keys');for(let i=0;i<9;i++){const d=document.createElement('div');d.style.cssText='height:80px;border-radius:18px;background:#2b3b73';keys.appendChild(d)}
const VO=window.VO=await(await fetch('vo.json')).json();
window.seek=t=>{
  three(t);
  const S=[[0,4,'s0'],[4,15,'s1'],[15,22,'s3'],[22,26,'s4'],[26,30.1,'s5']];
  for(const[a,b,id]of S){const e=$(id);const on=t>=a&&t<b;e.style.display=on?'block':'none';if(on)e.style.opacity=a?p(t,a,.2):1}
  if(t<4){pop($('h0'),t,0.05);pop($('t0'),t,.6);$('t0').textContent='00:'+String(10-Math.floor(t)).padStart(2,'0')}
  if(t>=4&&t<15){
    const h=$('h1'),second=t>=10;
    h.innerHTML=second?'<span>Maior lance</span><br><span class=g>vence!</span>':'<span>Quem dá</span><br><span class=o>mais?</span>';
    pop(h,t,second?10:4.05);
    const k=out(p(t,4,.7));
    $('ph').style.transform=`perspective(2200px) translateY(${(1-k)*900}px) rotateY(${-9+Math.sin(t*.7)*5}deg)`;
    $('price').textContent=t<6.3?'R$ 30':t<7.9?'R$ 35':'R$ 40';
    $('price').style.transform=`scale(${1+.25*Math.max(0,...[4.9,6.3,7.9].map(a=>t>=a?1-p(t,a,.35):0))})`;
    [4.9,6.3,7.9].forEach((a,i)=>{const e=$('b'+i);const k=out(p(t,a,.35));e.style.opacity=k;e.style.transform=`translateX(${(1-k)*-300}px)`});
    const left=t<10?5:Math.max(0,Math.ceil(12.5-t-.001)+0);
    $('t1').textContent='00:0'+Math.min(5,t<10?5:t<10.5?3:t<11.5?2:t<12.5?1:0);
    $('t1').style.opacity=second?1:0;
    $('t1').style.transform=`scale(${second?1+.12*(t<12.6?1-p((t+.5)%1,0,.4):0):1})`;
    pop($('win'),t,12.5);
  }
  if(t>=15&&t<22){
    pop($('h3'),t,15.05);
    const k=io(p(t,17.3,1.6)), f=$('fly');
    f.style.transform=`translate(${k*345}px,${-k*150-Math.sin(k*Math.PI)*260}px) rotate(${Math.sin(k*Math.PI)*14}deg) scale(${1-.3*k+.06*Math.sin(p(t,16.4,.8)*Math.PI*2)})`;
    $('hole').style.opacity=p(t,18.2,.4);
    $('al').style.opacity=.55+.45*Math.sin(t*7);
  }
  if(t>=22&&t<26){
    pop($('h4'),t,22.05);pop($('calc'),t,22.3);
    $('scr').innerHTML=t<23.4?'CUSTO + TAXAS<br>+ FRETE':'LANCE INICIAL<br><b style="font-size:40px">≥ CUSTO TOTAL</b>';
    [...keys.children].forEach((d,i)=>d.style.background=t<23.8&&Math.floor(t*7)%9===i?'#ff7a1a':'#2b3b73');
    $('bar').style.width=(8+80*io(p(t,23,1.6)))+'%';pop($('mok'),t,24.4);
  }
  if(t>=26){
    pop($('q'),t,26.55);pop($('cta'),t,27.6);
    const s=1+.02*Math.sin((t-28)*6)*p(t,28.2);$('cta').style.transform+=` scale(${s})`;
  }
  $('flash').style.opacity=t>=26.55?.85*(1-p(t,26.55,.3)):0;
  $('c').style.transform=t>=26.55&&t<26.9?`translate(${Math.sin(t*90)*14*(26.9-t)/.35}px,0)`:'';
  const c=VO.find(c=>t>=c[0]&&t<c[1]);$('cap').innerHTML=c?`<span>${c[2]}</span>`:'';
  $('prog').style.width=(t/30*1080)+'px';
};
await document.fonts.load('900 40px M');await document.fonts.load('800 40px M');
window.ready=true;
