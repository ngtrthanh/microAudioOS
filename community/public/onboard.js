const modes=["dual","solo"];
function setMode(m){if(!modes.includes(m))m="dual";document.body.dataset.mode=m;document.querySelectorAll("[data-set]").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.set===m)));try{localStorage.setItem("maos-mode",m)}catch{}}
let mode="dual",skin="";
try{mode=localStorage.getItem("maos-mode")||"dual";skin=localStorage.getItem("maos-skin")||""}catch{}
if(/^(onyx|silver|midnight|studio|vintage)$/.test(skin))document.documentElement.dataset.skin=skin;
setMode(mode);
document.querySelectorAll("[data-set]").forEach(b=>b.onclick=()=>setMode(b.dataset.set));
document.querySelectorAll("[data-copy]").forEach(b=>b.onclick=async()=>{const n=document.getElementById(b.dataset.copy);try{await navigator.clipboard.writeText(n.textContent);b.textContent="Đã chép ✓"}catch{getSelection().selectAllChildren(n);b.textContent="Giữ để chép"}setTimeout(()=>b.textContent="Chép",2000)});
