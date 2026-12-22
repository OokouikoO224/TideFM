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
async function request(url,body,signal){
 const requestedLanguage=language;
 let opt={cache:"no-store",headers:languageHeader(),signal};
 if(body!==undefined){
  const path=btoa(String.fromCharCode(...new TextEncoder().encode(state.Dir||"")));
  opt={...opt,method:"POST",headers:{...opt.headers,"X-Tide":"manager","X-Runner":path},body};
 }
 let res;
 try{res=await fetch(url,opt)}
 catch(e){if(signal?.aborted)throw e;throw Error(tr("无法连接本机管理器。请重新打开 TideFM.exe，并使用新打开的页面。","Cannot reach the manager. Reopen TideFM.exe and use the new browser tab."))}
 if(!(res.headers.get("content-type")||"").includes("application/json"))throw Error(tr("会话已结束。请重新打开 TideFM.exe。","This session has ended. Reopen TideFM.exe."));
 const data=await res.json();
 // An in-flight read may finish after a switch. Reissue reads only, never writes.
 if(body===undefined&&requestedLanguage!==language&&url!=="api/language")return request(url);
 if(!res.ok||data.error)throw Error(data.error||tr("操作未完成","The operation did not finish."));
 return data;
}
function post(url,body=""){return request(url,body)}
function child(parent,tag,s,cls){
 const e=document.createElement(tag);
 if(cls)e.className=cls;
 if(s!==undefined)e.textContent=s;
 parent.appendChild(e);return e;
}
function ready(s){return s.Installed&&s.MenuReady&&!s.Other&&!s.Error&&s.Settings&&Object.keys(s.Settings).length>0}
function diagnostic(){
 const d=state.Diag,s=state.Settings;
 $("station").textContent=s.station_name||"Custom";
 $("at").textContent=d.At?tr("最近一次日志 · ","Latest log · ")+d.At:tr("等待 radio.log","Waiting for radio.log");
 const events=$("signals");
 events.replaceChildren();
 const signal=(key,value,ok)=>{
  const row=child(events,"div");child(row,"div",key);child(row,"span",value,ok?"ok":"");
 };
 signal(tr("扫描到的歌曲","Tracks found"),d.Count<0?tr("暂无记录","No record"):trackCount(d.Count),d.Count>0);
 signal(tr("读取本地曲目","Local track read"),d.Local?tr("有记录","Recorded"):tr("暂无记录","No record"),!!d.Local);
 signal(tr("接入游戏音频","Game audio"),d.Attached?tr("已接入","Connected"):tr("未确认","Unconfirmed"),d.Attached);
 signal(tr("原生电台播放","Native radio playback"),d.Native?tr("有记录","Recorded"):tr("暂无记录","No record"),d.Native);
 msg("local",d.Local?tr("最近曲目 · ","Last track · ")+d.Local:"");
 msg("warning",d.Warning);
 msg("hint",(d.Hint||"").replaceAll("Custom",()=>s.station_name||"Custom"));
 let note=[];
 if(s.game_sound!=="1"||s.mode!=="wheel"||s.show_custom==="0")note.push(tr("已有配置未启用完整原生轮盘模式。退出游戏，打开电台设置并保存即可启用。","The native radio wheel is not fully enabled. Close the game, open Station settings and save."));
 if(s.separate_stations==="1")note.push(tr("已启用独立电台，请直接在轮盘中寻找本地音乐台。","Separate stations are enabled. Look for the local music station on the radio wheel."));
 if(s.now_playing!=="2"||s.cover_art==="0")note.push(tr("想在每首歌开始时看到封面？在电台设置里选择「每首歌都显示」并勾选「显示封面」。","To see artwork at the start of each track, open Station settings, choose Every track and check Show artwork."));
 if(!tracks.some(t=>t.On&&!t.Issue))note.push(tr("先添加一首音乐，再进故事模式。上车打开电台轮盘，选择 ","Add a track, then enter Story Mode, open the radio wheel in a vehicle and select ")+(s.station_name||"Custom")+tr("。","."));
 msg("note",note.join("\n"));
}
function draw(){
 const dir=state.Dir;
 $("runner").hidden=!dir;
 $("path").textContent=dir||"";
 $("host").textContent=state.Active?tr("检测到 Vodka 正在运行","Vodka is running"):(state.Vise?tr("已找到 VISE 文件","VISE detected"):tr("本机管理器","Local manager"));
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
 $("heading").textContent=state.Error?tr("请检查启动器","Check your launcher"):state.Active?tr("请先关闭游戏","Close the game first"):state.Other?tr("检测到其他版本","Another version found"):state.Installed?tr("补齐电台文件","Restore missing files"):tr("准备好安装电台了","Ready to install");
 $("lead").textContent=state.Error||(state.Active?tr("退出所有正在运行的 Vodka，再点击重新检查。","Close all Vodka processes, then click Check again."):
  state.Other?tr("将备份并替换现有的电台插件，同时安装独立的 F7 菜单程序。已有音乐与配置会保留。","Tide FM will back up and replace the existing plugin and install a separate F7 menu program. Your music and settings will stay intact."):
  state.Installed&&!state.MenuReady?tr("缺少 F7 菜单程序。点击「修复电台」即可补齐，原有歌曲和配置会保留。","The F7 menu program is missing. Click Repair station to restore it and keep your music and settings."):
  tr("已找到 VISE 文件。Tide FM 0.3.3 会安装双语插件和独立的 F7 菜单程序，保留现有歌曲和配置。","VISE detected. Tide FM 0.3.3 will install the bilingual plugin and a separate F7 menu program. Your music and settings will stay intact."));
 $("install").textContent=state.Other?tr("备份并替换插件","Back up and replace plugin"):state.Installed?tr("修复电台","Repair station"):tr("安装电台","Install station");
 $("prereq").textContent=tr("推荐 VISE 0.9.5　·　目标游戏版本 1.0.2.1","Recommended VISE 0.9.5 · Target game version 1.0.2.1");
}
async function update(full=false){
 const s=await request("state");
 if(state.Dir&&state.Dir!==s.Dir&&!full){location.reload();return}
 const changed=ready(s)!==ready(state)||state.Dir!==s.Dir;
 state=s;
 if(changed){resetCoverJob();stop();tracks=[];activeTab=true;$("search").value="";result("")}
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
 if(state.Other&&!confirm(tr("将备份当前 gta6-custom-radio.asi，换成本版附带的双语插件，并安装 F7 菜单程序 tidefm-menu-032.exe。原有配置会保留。确认继续？","Back up gta6-custom-radio.asi, replace it with the bundled bilingual plugin and install the F7 menu program tidefm-menu-032.exe? Your existing configuration will be preserved.")))return;
 await post("install"+(state.Other?"?replace=1":""));await update(true);
 result(tr("安装完成。上车选择 ","Installed. In your vehicle, select ")+(state.Settings.station_name||"Custom")+tr("。升级保留了原配置，可在电台设置里选择每首歌都显示播放卡片。",". Existing settings were preserved. Choose Every track in Station settings for the Now Playing card."));
});
$("repair").onclick=task(async()=>{
 if(!confirm(tr("将补齐缺失的组件，保留已有文件和设置。继续修复？","Restore missing files? Your existing files and settings will be preserved.")))return;
 await post("install");await update(true);result(tr("检查完成，已有文件保持不变。","Check complete. Existing files are unchanged."));
});
$("open").onclick=task(()=>post("open"));
$("refresh").onclick=task(()=>update());
$("scan").onclick=task(async()=>{await update(true);result(tr("已重新扫描音乐目录。","Music folder rescanned."))});
$("exit").onclick=task(async()=>{
 resetCoverJob();stop();await post("exit");quitting=true;
 const main=document.querySelector("main");main.replaceChildren();
 child(main,"h2",tr("已退出本机管理器","Manager closed")).style.marginTop="60px";
 child(main,"p",tr("可以关闭此页面。游戏里的电台会独立运行。","You can close this tab. The in-game radio runs independently."));
 toolbar.hidden=$("exit").hidden=$("settings").hidden=$("host").hidden=true;
});
function showTab(on){activeTab=on;render()}
$("on").onclick=()=>showTab(true);$("off").onclick=()=>showTab(false);
$("search").oninput=()=>render();
function fmt(s){
 let n=Math.floor(s||0);
 return Math.floor(n/60)+":"+String(n%60).padStart(2,"0");
}
function render(){
 updateCoverButton();
 const box=$("tracks");box.replaceChildren();
 const active=tracks.filter(t=>t.On),inactive=tracks.length-active.length;
 $("total").textContent=trackCount(active.length)+" · "+fmt(active.reduce((a,t)=>a+t.Seconds,0));
 $("on").textContent=tr("轮播中 ","In rotation ")+active.length;
 $("off").textContent=tr("已移出 ","Removed ")+inactive;
 $("on").setAttribute("aria-pressed",activeTab);
 $("off").setAttribute("aria-pressed",!activeTab);
 const query=$("search").value.trim().toLowerCase();
 const list=tracks.filter(t=>t.On===activeTab&&[t.Title,t.Artist,t.File].join(" ").toLowerCase().includes(query));
 if(!list.length){
  const empty=child(box,"div",query?tr("没有匹配的曲目","No matching tracks"):activeTab?tr("还没有加入歌曲","Your library is empty"):tr("还没有移出的歌曲","No removed tracks"),"empty");
  child(empty,"small",query?tr("换一个关键词再试。","Try another search."):activeTab?tr("可以从 6 秒的「海岸试音」开始，添加后点击 ▶ 试听。","Start with the six-second test track. Click ▶ to hear a preview."):tr("从轮播中移出的歌会留在这里，可以随时重新加入。","Tracks removed from rotation stay here. Add them back at any time."));
 }
 for(const t of list){
  const current=selected?.ID===t.ID,playing=current&&!player.paused;
  const row=child(box,"div",undefined,"row"+(current?" active":""));
  const play=child(row,"button","","preview");
  play.classList.toggle("playing",playing);
  play.title=(playing?tr("暂停","Pause"):tr("试听","Preview"))+" "+t.Title;
  play.setAttribute("aria-label",play.title);
  play.disabled=!!t.Issue;
  play.onclick=()=>choose(t,true).catch(fail);
  const name=child(row,"button",undefined,"select");name.title=t.File;
  child(name,"strong",t.Title||t.File);
  if(t.Issue)child(name,"small",t.Issue,"bad");
  else{
   const info=child(name,"small",undefined,"trackInfo");
   child(info,"span",[t.Artist,t.Format,t.LRC?"LRC":"",!t.Owned?tr("手动添加","Manual import"):""].filter(Boolean).join(" · "));
   paintCoverSource(child(info,"span",undefined,"coverSource"),t);
  }
  name.onclick=()=>choose(t,false).catch(fail);
  child(row,"span",t.Issue?"—":fmt(t.Seconds),"duration");
  if(t.Owned){
   const move=child(row,"button",t.On?tr("移出","Remove"):tr("加入","Restore"),"quiet");
   move.title=t.On?tr("保留文件，移出轮播","Remove from rotation and keep the file"):tr("重新加入轮播","Return to rotation");
   move.onclick=task(async()=>{
     if(selected?.ID===t.ID)stop();
     await post("toggle?id="+t.ID);await scan();
     result(t.On?tr("已移出轮播，保留了音乐副本。","Removed from rotation. The audio file was kept."):tr("已加入轮播。","Added back to rotation."));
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
function previewLabels(){
 paintCoverSource($("previewSource"),selected);
 if(!selected){
  $("song").textContent=tr("选择一首歌开始试听","Select a track to preview");
  $("artist").textContent=tr("试听和游戏内播放相互独立。","Preview audio is separate from in-game playback.");
  return;
 }
 $("coverPick").textContent=selected.Cover?tr("更换封面","Replace cover"):tr("添加封面","Add cover");
 $("lrcPick").textContent=selected.LRC?tr("更换歌词","Replace lyrics"):tr("添加歌词","Add lyrics");
}
function stop(){
 selected=undefined;player.pause();player.removeAttribute("src");player.load();
 previewLabels();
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
 previewLabels();
 player.hidden=false;
 if(change)player.src="audio?id="+t.ID;
 if(toggle){
  if(player.paused)await player.play();else player.pause();
 }
 render();
 if(t.LRC){
  const res=await fetch("lyrics?id="+t.ID,{headers:languageHeader()});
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
player.onerror=()=>{if(player.hasAttribute("src"))fail(Error(tr("浏览器未能试听该文件，请检查音频编码。游戏使用独立解码器。","This browser could not preview the file. Check the encoding. The game uses a separate decoder.")))};
$("sample").onclick=task(async()=>{
 const {id}=await post("sample");activeTab=true;$("search").value="";await scan(id);
 result(tr("试音曲已加入。先试听，再暂停网页播放，进游戏上车选 ","Test track added. Stop the preview before entering the game, then tune in to ")+(state.Settings.station_name||"Custom")+tr("。","."));
});
$("drop").onclick=$("add").onclick=()=>{if(!busy)$("files").click()};
const upload=task(async files=>{
 const items=Array.from(files);
 if(!items.length)return;
 const imported=[],skipped=[];
 for(const [i,file] of items.entries()){
  result(tr("正在导入 ","Importing ")+(i+1)+" / "+items.length+"　"+file.name);
  try{
   if(!/\.(mp3|flac|wav|ogg)$/i.test(file.name))throw Error(tr("不支持此文件类型","Unsupported file type"));
   if(file.size>512*1024*1024)throw Error(tr("单曲超过 512 MB","Track exceeds 512 MB"));
   const r=await post("upload?name="+encodeURIComponent(file.name),file);imported.push(r.id);
  }catch(e){skipped.push(file.name+"　"+e.message)}
 }
 const count=imported.length;
 if(count&&!selected){activeTab=true;$("search").value=""}
 await scan(selected?.ID||imported[0]);
 result(tr("已导入 ","Imported ")+trackCount(count)+(skipped.length?tr("，跳过 ",", skipped ")+trackCount(skipped.length)+"\n"+skipped.join("\n"):tr("。上车选择 ",". In your vehicle, select ")+(state.Settings.station_name||"Custom")+tr(" 即可收听。",".")),!!skipped.length);
 if(count)queueCovers(imported);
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
  result(kind==="cover"?tr("封面已保存。同目录图片优先于内嵌封面，重启游戏生效。","Cover saved. A cover in the track folder takes priority over embedded art. Restart the game to apply it."):tr("已保存歌词并写入本地缓存。试听时可预览，游戏内显示还取决于歌词设置和标签匹配。","Lyrics saved to the local cache. Preview them here. In-game display depends on your lyrics settings and matching tags."));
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
 const invalid=[["Name",tr("请输入电台名称。","Enter a station name.")],
  ["Ads",tr("广告概率须为 0 到 100 的整数。","Enter a whole number from 0 to 100 for ad break chance.")],
  ["Duration",tr("停留时间须为 1 到 10 的整数。","Enter a whole number from 1 to 10 for display time.")]]
  .find(([id])=>!$(id).validity.valid);
 if(invalid){$(invalid[0]).focus();msg("configError",invalid[1]);return}
 task(async()=>{
  const data={Name:$("Name").value,Volume:Number($("Volume").value),Ads:Number($("Ads").value),Card:Number($("Card").value),Duration:Number($("Duration").value)};
  for(const key of Object.keys(names))data[key]=$(key).checked;
  await post("config",JSON.stringify(data));
  $("prefs").close();await update();result(tr("电台设置已保存。下次启动游戏时生效。","Station settings saved. They apply the next time you launch the game."));
 })();
};
setInterval(heartbeat,7000);
document.addEventListener("visibilitychange",heartbeat);


$("report").onclick=task(async()=>{
 await update(true);
 if(!ready(state))return;
 showSummary();
 $("summary").showModal();
});
function showSummary(){
 const s=state.Settings,d=state.Diag,yes=b=>b?tr("是","Yes"):tr("未确认","Unconfirmed");
 $("reportText").value=[
  "Tide FM 0.3.3 · Custom Radio "+state.Version,
  tr("F7 菜单程序校验通过　","F7 menu program verified　")+yes(state.MenuReady),
  tr("VISE 文件存在　","VISE files found　")+yes(state.Vise),
  tr("Vodka 进程运行　","Vodka running　")+yes(state.Active),
  tr("轮播中 / 文件预检异常　","In rotation / Failed file checks　")+tracks.filter(t=>t.On).length+" / "+tracks.filter(t=>t.On&&t.Issue).length,
  tr("原生轮盘模式　","Native wheel mode　")+yes(s.game_sound==="1"&&s.mode==="wheel"&&s.show_custom==="1"),
  tr("音量　","Volume　")+(Number.isFinite(Number(s.volume))?Number(s.volume):tr("未知","Unknown")),
  tr("最近日志　","Latest log　")+(d.At||tr("未找到","Not found")),
  tr("游戏扫描曲目　","Tracks scanned by game　")+(d.Count<0?tr("未知","Unknown"):d.Count),
  tr("读取本地曲目　","Local track read　")+yes(d.Local),
  tr("接入游戏音频　","Game audio connected　")+yes(d.Attached),
  tr("原生播放记录　","Native playback recorded　")+yes(d.Native),
  d.Warning||"",d.Hint||""
 ].filter(Boolean).join("\n");
 $("copy").textContent=tr("复制摘要","Copy summary");
}
$("copy").onclick=async()=>{
 try{await navigator.clipboard.writeText($("reportText").value);$("copy").textContent=tr("已复制","Copied")}
 catch{$("reportText").select();$("copy").textContent=tr("请按 Ctrl+C","Press Ctrl+C")}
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
 const r=await fetch(url,{headers:languageHeader()});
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
 renderStationArt(badge,stationSrc?tr("当前封面","Current artwork"):tr("请选择封面","Choose artwork"));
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
 if(f.size>4194304)throw Error(tr("台标图片最大为 4 MB","Station artwork must be 4 MB or smaller."));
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
 $("artDialog").close();result(tr("电台封面已保存，重启游戏后生效。","Station artwork saved. Restart the game to apply it."));
});

// Change labels in place. Keep the media element, artwork preview, search,
// unsaved settings and current tab intact, even in a nested modal.
function relabel(){
 localizeLabels();
 renderCoverSources();
 paintCoverJob();
 for(const id of ["configError","artError","error"])msg(id,"");
 if(!busy)result("");
 previewLabels();
 draw();
 if(ready(state)){
  render();
  if($("summary").open)showSummary();
 }
 if($("artDialog").open&&stationChoice!=="upload"){
  const choice=presetButtons.find(b=>b.dataset.preset===stationChoice);
  $("artChoice").textContent=choice?choice.textContent:
   stationSrc?tr("当前封面","Current artwork"):tr("请选择封面","Choose artwork");
 }
}
async function refreshLocalizedDetails(){
 // Server messages depend on the request locale. No need to rescan healthy
 // libraries, re-open audio files or cause a change to the active launcher.
 const current=await request("state");
 if(quitting||current.Dir!==state.Dir||ready(current)!==ready(state))return;
 state=current;
 draw();
 if(!ready(state))return;
 if($("summary").open)showSummary();
 if(tracks.some(t=>t.Issue)){
  const before=tracks;
  const fresh=await request("tracks");
  if(quitting||before!==tracks)return;
  const issues=new Map(fresh.map(t=>[t.ID,t.Issue]));
  for(const track of tracks)if(track.Issue&&issues.has(track.ID))track.Issue=issues.get(track.ID);
  render();
 }
}
// The local server uses a new port each launch. Save to its per-user
// preferences, serializing rapid clicks so the last choice always wins.
let writes=Promise.resolve();
function switchLanguage(next){
 if(quitting)return;
 if(next!==language){
  language=next;
  relabel();
  refreshLocalizedDetails().catch(e=>{if(!quitting)fail(e)});
 }
 writes=writes.then(()=>post("api/language",JSON.stringify({language:next}))).catch(e=>{
  if(!quitting&&language===next)fail(e);
 });
}
for(const b of document.querySelectorAll("[data-language]")){
 b.onclick=()=>switchLanguage(b.dataset.language);
}
async function startManager(){
 try{
  const saved=await request("api/language");
  if(["zh-CN","en"].includes(saved.language))language=saved.language;
 }catch(e){fail(e)}
 localizeLabels();
 previewLabels();
 await initCoverTools();
 try{await update(true)}
 catch(e){draw();fail(e)}
 finally{document.body.classList.remove("booting")}
}
startManager();
