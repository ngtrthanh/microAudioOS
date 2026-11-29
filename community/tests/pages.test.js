import {test} from "node:test";
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
const read=p=>readFileSync(new URL("../public/"+p,import.meta.url),"utf8");
const home=read("index.html"),lab=read("lab/index.html");
const images={"mAOS-A-cm4-arm64.img.xz":"018ad809d99d16d576dcce17136016f09753051a4104077541c05bd8296910e8","mAOS-B-pi4-arm64.img.xz":"3b1e9cf341a40368cc12750d8eeba1ea165bde27ae1164db9c65b96d1c658ad3","mAOS-B-pi5-arm64.img.xz":"b67602616b92462127e65258631b745cf74a95afaab3acabd7a95c84888547e5"};
test("landing page offers each release image with its checksum",()=>{for(const [f,h] of Object.entries(images)){assert.ok(home.includes("/releases/download/flash-2026.11.29-rc1/"+f));assert.ok(home.includes(h))}assert.match(home,/chưa chạy thử trên phần cứng/)});
test("pages respect the CSP: no inline script, style or handlers",()=>{for(const p of [home,lab,read("flash/index.html")]){assert.doesNotMatch(p,/<style|\sstyle=|\son[a-z]+=/i);assert.doesNotMatch(p,/<script(?![^>]*\ssrc=)/i)}});
test("every id used by app.js and copy buttons exists",()=>{const js=read("app.js");for(const [,id] of js.matchAll(/\$\("([A-Za-z]+)"\)/g))assert.ok(lab.includes(`id="${id}"`),id);for(const [,id] of home.matchAll(/data-copy="([^"]+)"/g))assert.ok(home.includes(`id="${id}"`),id)});
