import {test} from "node:test";
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
const read=p=>readFileSync(new URL("../public/"+p,import.meta.url),"utf8");
const home=read("index.html"),lab=read("lab/index.html");
const images={"mAOS-A-cm4-arm64.img.xz":"2b984c95d58bf8a17be86b6c127c0da8646bbff79e1bbd71b910a1e7012ede6a","mAOS-B-pi4-arm64.img.xz":"1d06101f453e297ae9be9c418524ba424c29956a52852c38c3697d70551c2e88","mAOS-B-pi5-arm64.img.xz":"0041b906f313061a22bd3e600b9b55f46257209c6e89188e5ee2b38c4eea90ba"};
test("landing page offers each release image with its checksum",()=>{for(const [f,h] of Object.entries(images)){assert.ok(home.includes("/releases/download/flash-2026.11.29-rc2/"+f));assert.ok(home.includes(h))}assert.match(home,/chưa chạy thử trên phần cứng/);assert.match(home,/maos-reset-login/);assert.match(home,/mạng lab tin cậy/);assert.match(home,/HTTP không mã hoá/);assert.doesNotMatch(home,/rc1|RC1|a611f38/)});
test("pages respect the CSP: no inline script, style or handlers",()=>{for(const p of [home,lab,read("flash/index.html")]){assert.doesNotMatch(p,/<style|\sstyle=|\son[a-z]+=/i);assert.doesNotMatch(p,/<script(?![^>]*\ssrc=)/i)}});
test("every id used by app.js and copy buttons exists",()=>{const js=read("app.js");for(const [,id] of js.matchAll(/\$\("([A-Za-z]+)"\)/g))assert.ok(lab.includes(`id="${id}"`),id);for(const [,id] of home.matchAll(/data-copy="([^"]+)"/g))assert.ok(home.includes(`id="${id}"`),id)});
