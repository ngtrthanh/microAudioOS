// Local-only planning prototype. Nothing here installs software or controls devices.
export function blueprint(s) {
  const warnings = [];
  const choices = ["platform","player","library","transport","mode","dsp","measurement"];
  const allowed = {platform:["existing","pi","alpine","picore","roonhost"],player:["mpd","roon","squeeze","native"],library:["local","navidrome","roonlib","lyrion","upnp"],transport:["usb","network","raat"],mode:["pure","reference","personal"],dsp:["off","camilla"],measurement:["digital","analog","blind"]};
  for (const key of choices) if (!allowed[key].includes(s[key])) warnings.push("Lựa chọn không hợp lệ: "+key);
  if (s.player==="mpd" && s.library!=="local") warnings.push("MPD không tự động tích hợp thư viện đã chọn; cần adapter/nguồn file được kiểm chứng.");
  if (s.player==="mpd" && s.transport!=="usb") warnings.push("MPD cần cấu hình output hoặc bridge riêng cho đường mạng; chưa xác minh.");
  if (s.player==="roon" && s.library!=="roonlib") warnings.push("Roon cần Roon Server và thư viện Roon; các nguồn khác cần hỗ trợ chính thức.");
  if (s.player==="roon" && s.platform!=="roonhost") warnings.push("Cần Roon Server có license và host tương thích; lựa chọn OS không thay thế server.");
  if (s.player==="roon" && s.transport!=="raat") warnings.push("Xác minh output Roon được hỗ trợ; không giả định UPnP/USB ALSA tự tương thích.");
  if (s.player==="squeeze" && s.library!=="lyrion") warnings.push("Squeezelite cần server SlimProto/Lyrion tương thích; chưa có adapter thư viện được chọn.");
  if (s.player==="squeeze" && s.transport!=="usb") warnings.push("Cần xác minh endpoint và output của Squeezelite.");
  if (s.player==="native" && (s.library!=="upnp" || s.transport!=="network")) warnings.push("Network DAC cần renderer và media server/control point tương thích; chọn UPnP nếu thiết bị hỗ trợ.");
  if (s.transport==="raat" && s.player!=="roon") warnings.push("RAAT yêu cầu hệ sinh thái Roon tương thích; API SDK không cấp quyền triển khai RAAT.");
  if (s.mode==="pure" && s.dsp!=="off") warnings.push("Xung đột: Pure Fidelity yêu cầu tắt DSP.");
  if (s.dsp==="camilla" && (s.mode==="pure" || s.player!=="mpd" || s.transport!=="usb")) warnings.push("CamillaDSP là ứng viên riêng; cần đường audio/adapter, headroom và cấu hình phù hợp. Không tự bật.");
  if (s.mode!=="pure" && s.dsp==="off") warnings.push("Adaptive không DSP chỉ nghiên cứu policy vận hành hoặc preference; không giả định thay đổi âm thanh.");
  if (s.platform==="picore" || s.platform==="alpine") warnings.push("Cần kiểm chứng package, driver, boot, persistence trên board cụ thể.");
  if (s.measurement==="digital") warnings.push("Digital integrity không chứng minh cải thiện tín hiệu analog hoặc khả năng nghe thấy.");
  const blocks=Object.fromEntries(choices.map(k=>[k,s[k]]));
  return {schema_version:"0.1",status:"draft_unverified",components:blocks,equipment:String(s.equipment||"").slice(0,120),integration_notes:warnings,required_checks:["Pin versions and review licenses","Verify boot, DAC discovery, library scan, play/stop","Verify actual output format and DSP state","Measure and compare under matched conditions"],qualified:false};
}

export const presets = Object.freeze({
 existing:{platform:"existing",player:"mpd",library:"local",transport:"usb"},
 native:{platform:"existing",player:"native",library:"upnp",transport:"network"},
 roon:{platform:"roonhost",player:"roon",library:"roonlib",transport:"raat"},
 squeeze:{platform:"existing",player:"squeeze",library:"lyrion",transport:"usb"}
});
export function workPrompt(id){
 if(!/^WU-(0[1-9]|1[0-2])$/.test(id))throw Error("Unknown work unit");
 return "Help me contribute to Audio Research Community.\nRepo: https://github.com/ngtrthanh/microAudioOS\nWork unit: WORK_UNIT_ID\nRead AGENTS.md and community/work-units.json. Use my authorized tools and agreed budget. First prepare a short scope for issue #23; execute only after maintainer acknowledgement. Reuse existing components, work in isolation, test and record actual evidence, license and limitations. Submit a human-reviewed report or small PR. No secrets, private data, deployment or automatic merge. Stop at scope/budget.".replace("WORK_UNIT_ID",id);
}
export function readableBlueprint(m){
 return ["Hi-Fi blueprint — DRAFT / UNVERIFIED","Equipment: "+(m.equipment||"not specified"),...Object.entries(m.components).map(([key,value])=>key+": "+value),"Integration notes:",...m.integration_notes.map(x=>"- "+x),"Required checks:",...m.required_checks.map(x=>"- "+x)].join("\n");
}
if(typeof document!=="undefined"){
 const get=id=>document.getElementById(id);
 const ids=["platform","player","library","transport","mode","dsp","measurement","equipment"];
 const label=id=>{const s=get(id);return s.options[s.selectedIndex].textContent;};
 let current;
 function render(){
   current=blueprint(Object.fromEntries(ids.map(id=>[id,get(id).value])));
   get("chain").textContent=[label("library"),label("player"),...(get("dsp").value==="off"?[]:[label("dsp")]),label("transport")].join(" → ");
   get("builder-state").textContent="Bản thiết kế chưa kiểm chứng. "+(current.integration_notes.length?"Cần xem xét các điều kiện dưới đây.":"Không phát hiện xung đột theo bộ quy tắc mẫu.");
   get("warnings").replaceChildren(...current.integration_notes.map(x=>{const li=document.createElement("li");li.textContent=x;return li;}));
   get("manifest").value=JSON.stringify(current,null,2);
   get("copy-result").textContent="";
 }
 function applyPreset(){
   const p=presets[get("preset").value];
   if(!p){get("advanced").open=true;return render();}
   for(const [id,value] of Object.entries(p))get(id).value=value;
   get("dsp").value="off";render();
 }
 for(const id of ids)get(id).addEventListener("input",()=>{
   if(["platform","player","library","transport","dsp","measurement"].includes(id))get("preset").value="custom";
   render();
 });
 get("preset").addEventListener("change",applyPreset);
 function task(){
   const id=get("task").value;
   get("task-prompt").value=workPrompt(id);
   get("join-task").href="https://github.com/ngtrthanh/microAudioOS/issues/23";
   get("task-copy-result").textContent="";
 }
 async function copy(text,result,details,fallback){
   try{await navigator.clipboard.writeText(text);get(result).textContent="Đã sao chép.";}
   catch{get(details).open=true;get(fallback).focus();get(fallback).select();get(result).textContent="Sao chép thủ công phần văn bản đã chọn.";}
 }
 get("copy-blueprint").addEventListener("click",()=>copy(readableBlueprint(current),"copy-result","blueprint-details","manifest"));
 get("task").addEventListener("change",task);
 get("copy-task").addEventListener("click",()=>copy(get("task-prompt").value,"task-copy-result","task-details","task-prompt"));
 applyPreset();task();
}
