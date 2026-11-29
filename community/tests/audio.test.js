import {test} from "node:test";
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {execFileSync} from "node:child_process";
import {createHash} from "node:crypto";
test("generated reference assets valid and below Pages file limit",()=>{
 execFileSync(process.execPath,[new URL("../scripts/generate-audio.mjs",import.meta.url).pathname]);
 const dir=new URL("../public/",import.meta.url),manifest=JSON.parse(readFileSync(new URL("audio/manifest.json",dir),"utf8"));
 assert.equal(manifest.tracks.length,4);
 for(const t of manifest.tracks){const b=readFileSync(new URL(t.path.slice(1),dir));assert.equal(b.toString("ascii",0,4),"RIFF");assert.equal(b.readUInt32LE(4)+8,b.length);assert.equal(b.readUInt16LE(22),2);assert.equal(b.readUInt32LE(24),44100);assert.equal(b.readUInt16LE(34),16);assert.equal(b.readUInt32LE(40),b.length-44);assert.equal(b.length,44+t.seconds*44100*4);assert.ok(b.length<25*1024*1024);assert.equal(createHash("sha256").update(b).digest("hex"),t.sha256)}
});
