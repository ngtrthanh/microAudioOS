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
if(typeof document!=="undefined"){
  const ids=["platform","player","library","transport","mode","dsp","measurement","equipment"];
  const get=id=>document.getElementById(id);
  function render(){
    const m=blueprint(Object.fromEntries(ids.map(id=>[id,get(id).value])));
    get("builder-state").textContent=m.integration_notes.length?"Cần xem xét các điều kiện dưới đây.":"Không phát hiện xung đột trong bộ quy tắc mẫu; vẫn chưa được xác minh tương thích.";
    get("warnings").replaceChildren(...m.integration_notes.map(x=>{const li=document.createElement("li");li.textContent=x;return li;}));
    get("manifest").value=JSON.stringify(m,null,2);
    get("copy-result").textContent="";
  }
  for(const id of ids) get(id).addEventListener("input",render);
  get("copy-blueprint").addEventListener("click",async()=>{
    try{await navigator.clipboard.writeText(get("manifest").value);get("copy-result").textContent="Đã sao chép.";}
    catch{get("manifest").focus();get("manifest").select();get("copy-result").textContent="Chọn văn bản và sao chép thủ công.";}
  });
  render();
}
