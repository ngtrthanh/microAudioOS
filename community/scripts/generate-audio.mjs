// Original synthetic reference signals, not copyrighted commercial recordings.
// Generate at build time; no Workers CPU, D1 audio blobs, R2 or external media dependency.
import {mkdir,writeFile} from "node:fs/promises";
import {createHash} from "node:crypto";
import {fileURLToPath} from "node:url";
import {join} from "node:path";
const dir=fileURLToPath(new URL("../public/audio/",import.meta.url));
await mkdir(dir,{recursive:true});
const tracks=[];
const tau=2*Math.PI;
function envelope(t,d){return Math.max(0,Math.min(1,t/.04,(d-t)/.04))}
function clip(x){return Math.round(Math.max(-1,Math.min(1,x))*32767)}
async function wav(id,title,description,duration,signal){
 const rate=44100,n=Math.round(rate*duration),b=Buffer.alloc(44+n*4);
 b.write("RIFF",0);b.writeUInt32LE(b.length-8,4);b.write("WAVEfmt ",8);b.writeUInt32LE(16,16);b.writeUInt16LE(1,20);b.writeUInt16LE(2,22);b.writeUInt32LE(rate,24);b.writeUInt32LE(rate*4,28);b.writeUInt16LE(4,32);b.writeUInt16LE(16,34);b.write("data",36);b.writeUInt32LE(n*4,40);
 for(let i=0;i<n;i++){const t=i/rate,[l,r]=signal(t,duration);const env=envelope(t,duration);b.writeInt16LE(clip(l*env),44+i*4);b.writeInt16LE(clip(r*env),46+i*4)}
 const file=id+".wav";await writeFile(join(dir,file),b);
 tracks.push({id,title,description,seconds:duration,format:"PCM stereo · 16-bit / 44.1 kHz",path:"/audio/"+file,bytes:b.length,sha256:createHash("sha256").update(b).digest("hex")});
}
await wav("stereo","01 · Left / Right","440 Hz, trái 0–2 s, phải 2–4 s. Kiểm tra định tuyến kênh; tín hiệu có fade ngắn.",4,t=>{const a=.08*Math.sin(tau*440*t)*Math.min(1,Math.abs(t-2)/.04);return t<2?[a,0]:[0,a]});
await wav("tone1k","02 · 1 kHz reference","Sine 1 kHz, biên độ đỉnh khoảng −24 dBFS, hai kênh giống nhau, có fade. Không phải chuẩn hiệu chuẩn máy đo.",5,t=>{const a=.0630957*Math.sin(tau*1000*t);return[a,a]});
await wav("bass","03 · Low-frequency reference","40, 80, 160 Hz lần lượt, tín hiệu nhỏ. Không tăng volume để bù cảm giác nghe trầm.",6,t=>{const seg=Math.floor(t/2),x=t%2,f=[40,80,160][Math.min(2,seg)],a=.08*Math.sin(tau*f*x)*envelope(x,2);return[a,a]});
await wav("texture","04 · Original acoustic-like texture","Tín hiệu tổng hợp nguyên gốc, nốt ngân và transient ở nhiều vị trí stereo. Không phải bản thu nhạc cụ thật.",12,t=>{const freqs=[220,261.6256,329.6276,391.9954,440,329.6276,261.6256,293.6648];let l=0,r=0;for(let k=0;k<16;k++){const x=t-k*.65;if(x<0||x>2.5)continue;const f=freqs[k%freqs.length],e=Math.min(1,x/.012)*Math.exp(-2.5*x);const s=.045*e*(Math.sin(tau*f*x)+.28*Math.sin(tau*2*f*x)+.1*Math.sin(tau*3*f*x));const p=(k%5)/4;l+=s*Math.sqrt(1-p);r+=s*Math.sqrt(p)}return[l,r]});
await writeFile(join(dir,"manifest.json"),JSON.stringify({schema:1,license:"Original synthetic test signals; no third-party recordings.",tracks},null,2)+"\n");
console.log("Generated "+tracks.length+" static WAV files, "+tracks.reduce((n,t)=>n+t.bytes,0)+" bytes.");
