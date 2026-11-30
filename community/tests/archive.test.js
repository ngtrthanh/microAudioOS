import {test} from "node:test";
import assert from "node:assert/strict";
import {readFileSync,readdirSync} from "node:fs";
import worker from "../worker.js";
const files = readdirSync(new URL("../public/",import.meta.url)).sort();
const home = readFileSync(new URL("../public/index.html",import.meta.url),"utf8");
test("only research archive assets, no promotion or submission UI",()=>{
 assert.deepEqual(files,["_headers","archive.css","community","index.html"]);
 assert.doesNotMatch(home,/\/releases\/download\/|<form|<script|data-copy|<audio/i);
 assert.match(home,/Không boot/); assert.match(home,/Không đạt/);
 assert.match(home,/Gate 0B/);
});
test("archive routes and all legacy APIs are closed",async()=>{
 const calls=[]; const env={ASSETS:{fetch:r=>{calls.push(new URL(r.url).pathname);return new Response("asset")}}};
 for(const path of ["/","/archive.css","/community/","/community/lego.js"]) assert.equal((await worker.fetch(new Request("https://archive.example"+path),env)).status,200);
 for(const path of ["/lab/","/flash","/flash/index.html"]) {const r=await worker.fetch(new Request("https://archive.example"+path),env);assert.equal(r.status,302);assert.equal(r.headers.get("Location"),"/");}
 for(const path of ["/api","/api/topics","/api/admin/inbox","/audio/manifest.json","/app.js","/onboard.js"]) assert.equal((await worker.fetch(new Request("https://archive.example"+path),env)).status,410);
 for(const method of ["POST","PUT","DELETE"]) assert.equal((await worker.fetch(new Request("https://archive.example/api/pledges",{method}),env)).status,410);
 assert.deepEqual(calls,["/","/archive.css","/community/","/community/lego.js"]);
});

import {blueprint} from "../public/community/lego.js";
const community = readFileSync(new URL("../public/community/index.html",import.meta.url),"utf8");
const registry = JSON.parse(readFileSync(new URL("../work-units.json",import.meta.url),"utf8"));
test("static community tab, real registry, no intake or release promotion",()=>{
 assert.match(home,/href="\/community\//);
 assert.match(community,/issues\/23/);
 assert.doesNotMatch(community,/\/releases\/download\/|<form|https?:\/\/[^" ]+\.js"/i);
 assert.equal(registry.units.length,12);
 assert.equal(new Set(registry.units.map(u=>u.id)).size,12);
 for(const u of registry.units){assert.ok(community.includes(u.id));assert.equal(u.status,"open_for_proposal");assert.ok(u.acceptance);assert.ok(u.maintainer_review_required);}
});
test("builder never certifies a combination and flags unsafe/incompatible choices",()=>{
 const s={platform:"pi",player:"mpd",library:"local",transport:"usb",mode:"pure",dsp:"off",measurement:"analog",equipment:"test DAC"};
 const good=blueprint(s);assert.equal(good.status,"draft_unverified");assert.equal(good.qualified,false);assert.equal(good.integration_notes.length,0);
 const bad=blueprint({...s,dsp:"camilla",transport:"raat"});assert.equal(bad.qualified,false);assert.ok(bad.integration_notes.some(x=>x.includes("Pure Fidelity")));assert.ok(bad.integration_notes.some(x=>x.includes("RAAT")));
 assert.ok(blueprint({...s,player:"squeeze"}).integration_notes.some(x=>x.includes("Lyrion")));
 assert.ok(blueprint({...s,library:"navidrome"}).integration_notes.some(x=>x.includes("adapter")));
});
