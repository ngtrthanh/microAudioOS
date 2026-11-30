import {test} from "node:test";
import assert from "node:assert/strict";
import {readFileSync,readdirSync} from "node:fs";
import worker from "../worker.js";
const files = readdirSync(new URL("../public/",import.meta.url)).sort();
const home = readFileSync(new URL("../public/index.html",import.meta.url),"utf8");
test("only research archive assets, no promotion or submission UI",()=>{
 assert.deepEqual(files,["_headers","archive.css","index.html"]);
 assert.doesNotMatch(home,/\/releases\/download\/|<form|<script|data-copy|<audio/i);
 assert.match(home,/Không boot/); assert.match(home,/Không đạt/);
 assert.match(home,/Gate 0B/);
});
test("archive routes and all legacy APIs are closed",async()=>{
 const calls=[]; const env={ASSETS:{fetch:r=>{calls.push(new URL(r.url).pathname);return new Response("asset")}}};
 for(const path of ["/","/archive.css"]) assert.equal((await worker.fetch(new Request("https://archive.example"+path),env)).status,200);
 for(const path of ["/lab/","/flash","/flash/index.html"]) {const r=await worker.fetch(new Request("https://archive.example"+path),env);assert.equal(r.status,302);assert.equal(r.headers.get("Location"),"/");}
 for(const path of ["/api","/api/topics","/api/admin/inbox","/audio/manifest.json","/app.js","/onboard.js"]) assert.equal((await worker.fetch(new Request("https://archive.example"+path),env)).status,410);
 for(const method of ["POST","PUT","DELETE"]) assert.equal((await worker.fetch(new Request("https://archive.example/api/pledges",{method}),env)).status,410);
 assert.deepEqual(calls,["/","/archive.css"]);
});
