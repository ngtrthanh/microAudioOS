import {test} from "node:test";
import assert from "node:assert/strict";
import {DatabaseSync} from "node:sqlite";
import {readFileSync} from "node:fs";
import {onRequest} from "../functions/api/[[path]].js";
function fixture(){
 const sqlite=new DatabaseSync(":memory:");sqlite.exec(readFileSync(new URL("../migrations/0001_init.sql",import.meta.url),"utf8"));
 const db={prepare(sql){return{bind(...args){const s=sqlite.prepare(sql);return{all:async()=>({results:s.all(...args)}),first:async()=>s.get(...args)||null,run:async()=>{const r=s.run(...args);return{meta:{changes:Number(r.changes),last_row_id:Number(r.lastInsertRowid)}}}}}}},async batch(ss){sqlite.exec("BEGIN");try{const r=[];for(const s of ss)r.push(await s.run());sqlite.exec("COMMIT");return r}catch(e){sqlite.exec("ROLLBACK");throw e}}};
 const env={DB:db,ADMIN_TOKEN:"a".repeat(64),PUBLIC_ORIGIN:"https://audio.hpradar.com",TURNSTILE_SITE_KEY:"test",TURNSTILE_SECRET:"test"};
 async function call(path,data,admin=false,origin=env.PUBLIC_ORIGIN){const headers={};if(admin)headers.Authorization="Bearer "+env.ADMIN_TOKEN;if(data!==undefined){headers["Content-Type"]="application/json";headers.Origin=origin}const r=await onRequest({request:new Request(env.PUBLIC_ORIGIN+"/api/"+path,{method:data===undefined?"GET":"POST",headers,body:data===undefined?undefined:JSON.stringify(data)}),env});return{status:r.status,data:await r.json()}}
 return{sqlite,env,call}
}
test("moderated topics, private pledges, conditional approval, audit and research export",async()=>{
 const {call,sqlite}=fixture();const original=globalThis.fetch;
 globalThis.fetch=async()=>Response.json({success:true,hostname:"audio.hpradar.com",action:"submit"});
 try{
 assert.equal((await call("admin/inbox")).status,401);
 const t=await call("posts",{author:"A",category:"research",title:"Test idea",body:"Test a profile with same DAC.",challenge:"token"});assert.equal(t.status,201);assert.equal((await call("topics")).data.topics.length,0);
 assert.equal((await call("posts",{author:"A",parentId:t.data.id,body:"Reply pending",challenge:"token"})).status,404);
 assert.equal((await call("admin/decide",{entity:"posts",id:t.data.id,from:"pending",to:"approved"},true)).status,200);
 assert.equal((await call("admin/decide",{entity:"posts",id:t.data.id,from:"pending",to:"approved"},true)).status,409);
 const q=await call("posts",{author:"B",parentId:t.data.id,body:"Reply to idea",challenge:"token"});assert.equal(q.status,201);
 assert.equal((await call("thread?id="+t.data.id)).data.replies.length,0);
 assert.equal((await call("admin/decide",{entity:"posts",id:q.data.id,from:"pending",to:"approved"},true)).status,200);
 assert.equal((await call("thread?id="+t.data.id)).data.replies.length,1);
 const p=await call("pledges",{author:"B",kind:"funds",amount:200000,details:"Test contribution",contact:"PRIVATE",challenge:"token"});assert.equal(p.status,201);
 assert.equal((await call("ledger")).data.totals.length,0);
 await call("admin/decide",{entity:"pledges",id:p.data.id,from:"pending",to:"approved"},true);
 assert.equal((await call("ledger")).data.totals[0].amount,200000);
 await call("admin/decide",{entity:"pledges",id:p.data.id,from:"approved",to:"fulfilled"},true);
 assert.equal((await call("ledger")).data.totals[0].status,"fulfilled");
 assert.equal((await call("admin/research",{id:t.data.id,from:"new",stage:"testing",note:"Human decision"},true)).status,200);
 const packet=await call("admin/export",undefined,true);assert.equal(packet.data.topics[0].stage,"testing");assert.ok(!JSON.stringify(packet).includes("PRIVATE"));
 assert.equal((await call("admin/decide",{entity:"posts",id:t.data.id,from:"approved",to:"rejected"},true)).status,200);
 assert.equal((await call("thread?id="+t.data.id)).status,404);assert.equal(sqlite.prepare("SELECT count(*) n FROM audit").get().n,6);
 }finally{globalThis.fetch=original;sqlite.close()}
});
test("fail closed without authorization, wrong origin, invalid captcha or oversized body",async()=>{
 const {call,sqlite,env}=fixture();const original=globalThis.fetch;
 try{const d={author:"A",category:"research",title:"Test idea",body:"Test body",challenge:"token"};
 assert.equal((await call("posts",d,false,"https://evil.example")).status,403);
 globalThis.fetch=async()=>Response.json({success:true,hostname:"evil.example",action:"submit"});assert.equal((await call("posts",d)).status,403);
 assert.equal((await call("posts",{...d,body:"x".repeat(20000)})).status,413);
 assert.equal((await call("pledges",{author:"A",kind:"funds",amount:-1,details:"bad amount",contact:"x",challenge:"x"})).status,400);
 delete env.TURNSTILE_SECRET;assert.equal((await call("posts",d)).status,503);
 assert.equal(sqlite.prepare("SELECT count(*) n FROM posts").get().n,0);
 }finally{globalThis.fetch=original;sqlite.close()}
});
