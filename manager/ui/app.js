"use strict";
const $=id=>document.getElementById(id);
const player=$("player");
const names={Shuffle:"shuffle",Clock:"radio_clock",Resume:"remember_position",Lyrics:"lyrics",Cover:"cover_art"};
let state={},tracks=[],selected,activeTab=true,busy=false,quitting=false,syncing=false,lines=[],alertTimer,artVersion=0;
function msg(id,value){
 const el=$(id);
 el.textContent=value||"";
 el.hidden=!value;
}
function fail(e){
 const s=e.message||String(e);
 if($("artDialog").open){msg("artError",s);return}
 if($("prefs").open){msg("configError",s);return}
 msg("error",s);
 clearTimeout(alertTimer);
 alertTimer=setTimeout(()=>msg("error",""),9000);
}
function result(s,warn=false){
 $("result").classList.toggle("warn",warn);msg("result",s);
}
function task(fn){
 return async function(ev){
  if(busy||quitting)return;
  busy=true;
  msg("error","");
  document.body.setAttribute("aria-busy","true");
  const el=ev?.currentTarget;
  if(el?.tagName==="BUTTON")el.disabled=true;
  try{await fn(ev)}catch(e){fail(e)}
  finally{
    busy=false;
    document.body.removeAttribute("aria-busy");
    if(el?.tagName==="BUTTON")el.disabled=false;
  }
 };
}
async function request(url,body){
 let opt={cache:"no-store"};
 if(body!==undefined){
  const path=btoa(String.fromCharCode(...new TextEncoder().encode(state.Dir||"")));
  opt={...opt,method:"POST",headers:{"X-Tide":"manager","X-Runner":path},body};
 }
 let res;
 try{res=await fetch(url,opt)}
 catch{throw Error("无法连接本机管理器。请重新打开 TideFM.exe，并使用新打开的页面。")}
 if(!(res.headers.get("content-type")||"").includes("application/json"))throw Error("会话已结束。请重新打开 TideFM.exe。");
 const data=await res.json();
 if(!res.ok||data.error)throw Error(data.error||"操作未完成");
 return data;
}
function post(url,body=""){return request(url,body)}
function child(parent,tag,s,cls){
 const e=document.createElement(tag);
 if(cls)e.className=cls;
 if(s!==undefined)e.textContent=s;
 parent.appendChild(e);return e;
}
function ready(s){return s.Installed&&!s.Other&&!s.Error&&s.Settings&&Object.keys(s.Settings).length>0}
function diagnostic(){
 const d=state.Diag,s=state.Settings;
 $("station").textContent=s.station_name||"Custom";
 $("at").textContent=d.At?"最近一次日志 · "+d.At:"等待 radio.log";
 const events=$("signals");
 events.replaceChildren();
 const signal=(key,value,ok)=>{
  const row=child(events,"div");child(row,"div",key);child(row,"span",value,ok?"ok":"");
 };
 signal("扫描到的歌曲",d.Count<0?"暂无记录":d.Count+" 首",d.Count>0);
 signal("读取本地曲目",d.Local?"有记录":"暂无记录",!!d.Local);
 signal("接入游戏音频",d.Attached?"已接入":"未确认",d.Attached);
 signal("原生电台播放",d.Native?"有记录":"暂无记录",d.Native);
 msg("local",d.Local?"最近曲目 · "+d.Local:"");
 msg("warning",d.Warning);
 msg("hint",(d.Hint||"").replaceAll("Custom",()=>s.station_name||"Custom"));
 let note=[];
 if(s.game_sound!=="1"||s.mode!=="wheel"||s.show_custom==="0")note.push("已有配置未启用完整原生轮盘模式。退出游戏，打开电台设置并保存即可启用。");
 if(s.separate_stations==="1")note.push("已启用独立电台，请直接在轮盘中寻找本地音乐台。");
 if(s.now_playing!=="2"||s.cover_art==="0")note.push("想在每首歌开始时看到封面？在电台设置里选择「每首歌都显示」并勾选「显示封面」。");
 if(!tracks.some(t=>t.On&&!t.Issue))note.push("先添加一首音乐，再进故事模式。上车打开电台轮盘，选择 "+(s.station_name||"Custom")+"。");
 msg("note",note.join("\n"));
}
function draw(){
 const dir=state.Dir;
 $("runner").hidden=!dir;
 $("path").textContent=dir||"";
 $("host").textContent=state.Active?"检测到 Vodka 正在运行":(state.Vise?"已找到 VISE 文件":"本机管理器");
 const ok=ready(state);
 $("studio").hidden=$("settings").hidden=!ok;
 $("welcome").hidden=$("steps").hidden=!!ok;
 if(ok){
  diagnostic();
  $("stationNameShown").textContent=state.Settings.station_name||"Custom";
  return;
 }
 $("pick").hidden=!!dir;
 $("check").hidden=!dir;$("install").hidden=!dir||!!state.Error||state.Active;
 if(!dir)return;
 $("heading").textContent=state.Error?"请检查启动器":state.Active?"请先关闭游戏":state.Other?"检测到其他版本":state.Installed?"补齐电台文件":"准备好安装电台了";
 $("lead").textContent=state.Error||(state.Active?"退出所有正在运行的 Vodka，再点击重新检查。":state.Other?"继续前会备份并替换现有的电台插件，保留已有音乐与配置。":"已找到 VISE 文件。将安装 Tide FM 0.3.0 中文插件，保留现有歌曲和配置，不修改启动器或 VISE。");
 $("install").textContent=state.Other?"备份并替换插件":state.Installed?"修复电台":"安装电台";
 $("prereq").textContent="推荐 VISE 0.9.5　·　目标游戏版本 1.0.2.1";
}
async function update(full=false){
 const s=await request("state");
 if(state.Dir&&state.Dir!==s.Dir&&!full){location.reload();return}
 const changed=ready(s)!==ready(state)||state.Dir!==s.Dir;
 state=s;
 if(changed){stop();tracks=[];activeTab=true;$("search").value="";result("")}
 if(ready(state)&&(full||changed)){await scan();await refreshStationArt()}
 draw();
}
async function heartbeat(){
 if(busy||syncing||quitting||document.hidden||$("prefs").open||$("summary").open||$("artDialog").open)return;
 syncing=true;try{await update()}catch(e){fail(e)}finally{syncing=false}
}
async function pick(){
 const r=await post("pick");
 if(!r.cancel)await update(true);
}
$("pick").onclick=$("change").onclick=task(pick);
$("check").onclick=task(()=>update(true));
$("install").onclick=task(async()=>{
 if(state.Other&&!confirm("将备份当前 gta6-custom-radio.asi 并换成 Tide FM 0.3.0 中文插件。原有配置会保留。确认继续？"))return;
 await post("install"+(state.Other?"?replace=1":""));await update(true);
 result("安装完成。上车选择 "+(state.Settings.station_name||"Custom")+"。升级保留了原配置，可在电台设置里选择每首歌都显示播放卡片。");
});
$("repair").onclick=task(async()=>{
 if(!confirm("将补齐缺失的组件，保留已有文件和设置。继续修复？"))return;
 await post("install");await update(true);result("检查完成，已有文件保持不变。");
});
$("open").onclick=task(()=>post("open"));
$("refresh").onclick=task(()=>update());
$("scan").onclick=task(async()=>{await update(true);result("已重新扫描音乐目录。")});
$("exit").onclick=task(async()=>{
 stop();await post("exit");quitting=true;
 const main=document.querySelector("main");main.replaceChildren();
 child(main,"h2","已退出本机管理器").style.marginTop="60px";
 child(main,"p","可以关闭此页面。游戏里的电台会独立运行。");
 $("exit").hidden=$("settings").hidden=$("host").hidden=true;
});
function showTab(on){activeTab=on;render()}
$("on").onclick=()=>showTab(true);$("off").onclick=()=>showTab(false);
$("search").oninput=()=>render();
function fmt(s){
 let n=Math.floor(s||0);
 return Math.floor(n/60)+":"+String(n%60).padStart(2,"0");
}
function render(){
 const box=$("tracks");box.replaceChildren();
 const active=tracks.filter(t=>t.On),inactive=tracks.length-active.length;
 $("total").textContent=active.length+" 首 · "+fmt(active.reduce((a,t)=>a+t.Seconds,0));
 $("on").textContent="轮播中 "+active.length;
 $("off").textContent="已移出 "+inactive;
 $("on").setAttribute("aria-pressed",activeTab);
 $("off").setAttribute("aria-pressed",!activeTab);
 const query=$("search").value.trim().toLowerCase();
 const list=tracks.filter(t=>t.On===activeTab&&[t.Title,t.Artist,t.File].join(" ").toLowerCase().includes(query));
 if(!list.length){
  const empty=child(box,"div",query?"没有匹配的曲目":activeTab?"还没有加入歌曲":"还没有移出的歌曲","empty");
  child(empty,"small",query?"换一个关键词再试。":activeTab?"可以从 6 秒的「海岸试音」开始，添加后点击 ▶ 试听。":"从轮播中移出的歌会留在这里，可以随时重新加入。");
 }
 for(const t of list){
  const current=selected?.ID===t.ID,playing=current&&!player.paused;
  const row=child(box,"div",undefined,"row"+(current?" active":""));
  const play=child(row,"button",playing?"Ⅱ":"▶","preview");
  play.title=(playing?"暂停":"试听")+" "+t.Title;
  play.setAttribute("aria-label",play.title);
  play.disabled=!!t.Issue;
  play.onclick=()=>choose(t,true).catch(fail);
  const name=child(row,"button",undefined,"select");name.title=t.File;
  child(name,"strong",t.Title||t.File);
  child(name,"small",t.Issue||[t.Artist,t.Format,t.LRC?"LRC":"",t.Cover?"封面":t.Embedded?"内嵌封面":"",!t.Owned?"手动添加":""].filter(Boolean).join(" · "),t.Issue?"bad":"");
  name.onclick=()=>choose(t,false).catch(fail);
  child(row,"span",t.Issue?"—":fmt(t.Seconds),"duration");
  if(t.Owned){
   const move=child(row,"button",t.On?"移出":"加入","quiet");
   move.title=t.On?"保留文件，移出轮播":"重新加入轮播";
   move.onclick=task(async()=>{
     if(selected?.ID===t.ID)stop();
     await post("toggle?id="+t.ID);await scan();
     result(t.On?"已移出轮播，保留了音乐副本。":"已加入轮播。");
   });
  }
 }
}
async function scan(target){
 tracks=await request("tracks");
 const curr=tracks.find(t=>t.ID===(target||selected?.ID));
 if(curr)await choose(curr,false);else if(selected)stop();
 render();diagnostic();
}
function stop(){
 selected=undefined;player.pause();player.removeAttribute("src");player.load();
 $("song").textContent="选择一首歌开始试听";
 $("artist").textContent="试听和游戏内播放相互独立。";
 updateTrackArt();
 $("extras").hidden=player.hidden=true;
 lines=[];msg("line","");
}
async function choose(t,toggle){
 if(t.Issue){fail(Error(t.Issue));return}
 const change=t.ID!==selected?.ID||t.Time!==selected?.Time;
 if(change)stop();
 selected=t;
 $("song").textContent=t.Title;
 $("artist").textContent=[t.Artist,t.File].filter(Boolean).join(" · ");
 updateTrackArt();
 $("extras").hidden=!t.Owned;
 $("coverPick").textContent=t.Cover?"更换封面":"添加封面";
 $("lrcPick").textContent=t.LRC?"更换歌词":"添加歌词";
 player.hidden=false;
 if(change)player.src="audio?id="+t.ID;
 if(toggle){
  if(player.paused)await player.play();else player.pause();
 }
 render();
 if(t.LRC){
  const res=await fetch("lyrics?id="+t.ID);
  if(!res.ok)return;
  const text=await res.text();if(selected!==t)return;
  lines=[];
  for(const line of text.split(/\r?\n/)){
    const words=line.replace(/\[[^\]]+\]/g,"").trim();
    for(const stamp of line.matchAll(/\[(\d{1,3}):(\d\d)(?:\.(\d{1,3}))?\]/g)){
     lines.push([Number(stamp[1])*60+Number(stamp[2])+Number("0."+(stamp[3]||0)),words]);
    }
  }
  lines.sort((a,b)=>a[0]-b[0]);lyric();
 }else{lines=[];msg("line","")}
}
function lyric(){
 if(!lines.length)return;
 const n=lines.findLastIndex(p=>p[0]<=player.currentTime);
 msg("line",n<0?"♪":lines[n][1]||"♪");
}
player.ontimeupdate=lyric;
player.onplay=player.onpause=()=>render();
player.onerror=()=>{if(player.hasAttribute("src"))fail(Error("浏览器未能试听该文件，请检查音频编码。游戏使用独立解码器。"))};
$("sample").onclick=task(async()=>{
 const {id}=await post("sample");activeTab=true;$("search").value="";await scan(id);
 result("试音曲已加入。先试听，再暂停网页播放，进游戏上车选 "+(state.Settings.station_name||"Custom")+"。");
});
$("drop").onclick=$("add").onclick=()=>{if(!busy)$("files").click()};
const upload=task(async files=>{
 const items=Array.from(files);
 if(!items.length)return;
 let count=0,skipped=[],firstId;
 for(const [i,file] of items.entries()){
  result("正在导入 "+(i+1)+" / "+items.length+"　"+file.name);
  try{
   if(!/\.(mp3|flac|wav|ogg)$/i.test(file.name))throw Error("不支持此文件类型");
   if(file.size>512*1024*1024)throw Error("单曲超过 512 MB");
   const r=await post("upload?name="+encodeURIComponent(file.name),file);count++;firstId??=r.id;
  }catch(e){skipped.push(file.name+"　"+e.message)}
 }
 if(count){activeTab=true;$("search").value=""}
 await scan(selected?.ID||firstId);
 result("已导入 "+count+" 首"+(skipped.length?"，跳过 "+skipped.length+" 首\n"+skipped.join("\n"):"。上车选择 "+(state.Settings.station_name||"Custom")+" 即可收听。"),!!skipped.length);
});
$("files").onchange=ev=>{const items=[...ev.target.files];ev.target.value="";upload(items)};
for(const name of ["dragover","drop"])window.addEventListener(name,e=>e.preventDefault());
$("drop").ondragover=()=>$("drop").classList.add("over");
$("drop").ondragleave=()=>$("drop").classList.remove("over");
$("drop").ondrop=e=>{$("drop").classList.remove("over");upload(e.dataTransfer.files)};
for(const [btn,id,kind] of [["coverPick","image","cover"],["lrcPick","text","lyrics"]]){
 $(btn).onclick=()=>{if(!busy)$(id).click()};
 $(id).onchange=task(async ev=>{
  const file=ev.target.files[0];ev.target.value="";
  if(!file||!selected)return;
  const target=selected.ID;
  await post("attach?id="+target+"&kind="+kind,file);artVersion++;
  await scan(target);
  result(kind==="cover"?"封面已保存。同目录图片优先于内嵌封面，重启游戏生效。":"已保存歌词并写入本地缓存。试听时可预览，游戏内显示还取决于歌词设置和标签匹配。");
 });
}
$("Volume").oninput=()=>$("vol").textContent=$("Volume").value+"%";
$("settings").onclick=()=>{
 if(busy)return;
 const m=state.Settings;
 $("Name").value=m.station_name||"Custom";$("Volume").value=m.volume||90;$("Volume").oninput();
 $("Card").value=m.now_playing||"2";
 $("Duration").value=Math.min(10,Math.max(1,Math.round(Number(m.now_playing_seconds)||6)));
 $("Ads").value=m.ad_breaks||0;
 for(const [key,name] of Object.entries(names))$(key).checked=m[name]==="1";
 msg("configError","");$("prefs").showModal();
};
$("cancel").onclick=()=>$("prefs").close();
$("config").onsubmit=ev=>{
 ev.preventDefault();
 task(async()=>{
  const data={Name:$("Name").value,Volume:Number($("Volume").value),Ads:Number($("Ads").value),Card:Number($("Card").value),Duration:Number($("Duration").value)};
  for(const key of Object.keys(names))data[key]=$(key).checked;
  await post("config",JSON.stringify(data));
  $("prefs").close();await update();result("电台设置已保存。下次启动游戏时生效。");
 })();
};
setInterval(heartbeat,7000);
document.addEventListener("visibilitychange",heartbeat);


$("report").onclick=task(async()=>{
 await update(true);
 if(!ready(state))return;
 const s=state.Settings,d=state.Diag,yes=b=>b?"是":"未确认";
 $("reportText").value=[
  "Tide FM 0.3.0 · Custom Radio "+state.Version,
  "VISE 文件存在　"+yes(state.Vise),
  "Vodka 进程运行　"+yes(state.Active),
  "轮播中 / 文件预检异常　"+tracks.filter(t=>t.On).length+" / "+tracks.filter(t=>t.On&&t.Issue).length,
  "原生轮盘模式　"+yes(s.game_sound==="1"&&s.mode==="wheel"&&s.show_custom==="1"),
  "音量　"+(Number.isFinite(Number(s.volume))?Number(s.volume):"未知"),
  "最近日志　"+(d.At||"未找到"),
  "游戏扫描曲目　"+(d.Count<0?"未知":d.Count),
  "读取本地曲目　"+yes(d.Local),
  "接入游戏音频　"+yes(d.Attached),
  "原生播放记录　"+yes(d.Native),
  d.Warning||"",d.Hint||""
 ].filter(Boolean).join("\n");
 $("copy").textContent="复制摘要";$("summary").showModal();
});
$("copy").onclick=async()=>{
 try{await navigator.clipboard.writeText($("reportText").value);$("copy").textContent="已复制"}
 catch{$("reportText").select();$("copy").textContent="请按 Ctrl+C"}
};
$("closeSummary").onclick=()=>$("summary").close();

// The station logo is independent from images that belong to a single song.
const presetButtons=[...document.querySelectorAll("#artDialog [data-preset]")];
let stationSrc="",stationChoice="",stationUpload=null;
function updateTrackArt(){
 const artwork=(selected?.Cover||selected?.Embedded)?(selected.Cover?"cover":"album")+"?id="+selected.ID+"&v="+artVersion:stationSrc;
 $("cover").style.backgroundImage=artwork?'url("'+artwork+'")':"";
 $("cover").classList.toggle("recordArt",!!artwork);
 $("coverLabel").hidden=!!artwork;
}
async function refreshStationArt(){
 const url="station-art?v="+Date.now();
 const r=await fetch(url);
 stationSrc=r.status===200?url:"";
 $("stationBadge").src=stationSrc||"mark.svg";
 updateTrackArt();
}
function renderStationArt(image,label,preset="",upload=null){
 const ctx=$("stationCanvas").getContext("2d");
 ctx.clearRect(0,0,256,256);
 ctx.drawImage(image,0,0,256,256);
 stationChoice=preset;
 stationUpload=upload;
 msg("artError","");
 $("artChoice").textContent=label;
 $("saveStation").disabled=!preset;
 for(const b of presetButtons)b.setAttribute("aria-pressed",b.dataset.preset===preset);
}
$("stationCover").onclick=$("editStationArt").onclick=task(async()=>{
 const badge=$("stationBadge");
 await badge.decode();
 $("stationArtLabel").textContent=state.Settings.station_name||"Custom";
 renderStationArt(badge,stationSrc?"当前封面":"请选择封面");
 $("artDialog").showModal();
});
for(const b of presetButtons)b.onclick=task(async()=>{
 const img=b.querySelector("img");await img.decode();
 renderStationArt(img,b.textContent,b.dataset.preset);
});
$("pickStationArt").onclick=()=>{if(!busy)$("stationFile").click()};
$("stationFile").onchange=task(async ev=>{
 const f=ev.target.files[0];
 ev.target.value="";
 if(!f)return;
 if(f.size>4194304)throw Error("台标图片最大为 4 MB");
 // Preview the exact pixels produced by the bounded server-side image decoder.
 const result=await post("art?preset=upload&preview=1",f);
 const blob=new Blob([Uint8Array.from(atob(result.png),c=>c.charCodeAt(0))],{type:"image/png"});
 const img=await createImageBitmap(blob);
 renderStationArt(img,f.name,"upload",blob);img.close();
});
$("cancelStation").onclick=()=>{if(!busy)$("artDialog").close()};
$("artDialog").oncancel=e=>{if(busy)e.preventDefault()};
$("artDialog").onclose=()=>{stationUpload=null};
$("saveStation").onclick=task(async()=>{
 if(!stationChoice)return;
 await post("art?preset="+encodeURIComponent(stationChoice),stationUpload||"");
 await refreshStationArt();
 $("artDialog").close();result("电台封面已保存，重启游戏后生效。");
});
update(true).catch(fail);
