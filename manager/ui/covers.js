"use strict";

// The scoped manager API uses opaque track IDs. Only the Go provider can
// contact the catalogs, after rechecking the local files and user preference.
let coverJob=null;
let coverPreference=Promise.resolve();
let savedOnline=false,checkingLibrary=false;

function coverService(name){
 return name==="NetEase Cloud Music"?tr("网易云音乐",name):name;
}
function paintCoverSource(badge,t){
 badge.hidden=!t;
 if(!t)return;
 const kind=t.CoverSource||(t.Cover?"manual":t.Embedded?"embedded":"fallback");
 badge.dataset.source=kind;
 badge.textContent={
  manual:tr("手动封面","Manual cover"),
  embedded:tr("内嵌封面","Embedded art"),
  online:coverService(t.Provider)||tr("联网封面","Online art"),
  fallback:tr("电台台标","Station logo")
 }[kind];
 badge.title=kind==="online"?[badge.textContent,t.Match].filter(Boolean).join(" · "):badge.textContent;
}
function updateCoverButton(){
 $("fillCovers").disabled=checkingLibrary||!!coverJob?.running;
 $("fillCovers").title=tr("检查轮播中和已移出的歌曲，保留手动封面。","Check songs in rotation and removed songs. Keep manual covers.");
 $("change").disabled=checkingLibrary||!!coverJob?.running;
}
// The manager supplies names and stable IDs. Only enabled IDs are saved,
// in order. Disabling lookup leaves the source selection intact.
let coverSources=[],sourceRevision=0;
function enabledCovers(){
 return coverSources.filter(s=>s.Enabled);
}
function renderCoverSources(){
 const list=$("sourceList");
 const enabled=enabledCovers();
 $("coverSources").hidden=!enabled.length;
 $("sourceOrder").textContent=enabled.map(s=>coverService(s.Name)).join("  →  ");
 const focus=document.activeElement;
 const owner=focus.closest(".sourceRow")?.dataset.id;
 list.replaceChildren();
 for(const [index,src] of coverSources.entries()){
  const row=child(list,"div",undefined,"sourceRow");
  row.dataset.id=src.ID;
  const label=child(row,"label");
  const box=child(label,"input");
  box.type="checkbox";
  box.checked=src.Enabled;
  box.disabled=src.Enabled&&enabled.length===1;
  box.onchange=()=>{
   src.Enabled=box.checked;
   // Stable partition keeps enabled sources in the order the user chose.
   coverSources.sort((a,b)=>Number(b.Enabled)-Number(a.Enabled));
   changeSources();
  };
  const name=coverService(src.Name);
  child(label,"span",name);
  if(src.ID==="musicbrainz")label.title=tr("封面由 Cover Art Archive 提供","Artwork from Cover Art Archive");
  let move;
  if(src.Enabled){
   child(row,"span",tr("顺序 "+(index+1),"Priority "+(index+1)),"priority");
   move=child(row,"button",index?tr("上移","Move up"):tr("首选","First"));
   move.type="button";
   move.disabled=index===0;
   move.setAttribute("aria-label",index?tr("上移 "+name,"Move "+name+" up"):tr("优先搜索 "+name,"Search "+name+" first"));
   move.onclick=()=>{
    [coverSources[index-1],coverSources[index]]=[src,coverSources[index-1]];
    changeSources();
   };
  }
  if(src.ID===owner){
   const target=focus.tagName==="BUTTON"&&move&&!move.disabled?move:box;
   if(!target.disabled)target.focus({preventScroll:true});
  }
 }
}
function changeSources(){
 sourceRevision++;
 if(coverJob?.running)$("cancelCovers").click();
 renderCoverSources();
 saveCoverPreferences();
}
function saveCoverPreferences(){
 const toggle=$("onlineCovers");
 const input={Online:toggle.checked,Sources:enabledCovers().map(s=>s.ID)};
 const pending=coverPreference.then(async()=>{
  const prefs=await post("covers",JSON.stringify(input));
  savedOnline=prefs.Online===true;
  if(!quitting&&pending===coverPreference){
   toggle.checked=savedOnline;
   coverSources=prefs.Sources;
   renderCoverSources();
  }
 }).catch(e=>{
  savedOnline=false;
  if(quitting||pending!==coverPreference)return;
  toggle.checked=false;
  fail(e);
 });
 coverPreference=pending;
}
async function initCoverTools(){
 const toggle=$("onlineCovers");
 try{
  const prefs=await request("covers");
  coverSources=prefs.Sources||[];
  renderCoverSources();
  toggle.disabled=!enabledCovers().length;
  savedOnline=!toggle.disabled&&prefs.Online===true;
  toggle.checked=savedOnline;
 }catch(e){fail(e)} // On read failure, keep lookup off.
 toggle.onchange=()=>{
  if(!toggle.checked&&coverJob?.running){
   coverJob.online=false;
   if(coverJob.fetchOnline)coverJob.controller?.abort();
  }
  saveCoverPreferences();
 };
 $("fillCovers").onclick=async()=>{
  if(busy||checkingLibrary||coverJob?.running)return;
  checkingLibrary=true;
  resetCoverJob();
  try{
   // Re-read the library first. A user can remove an image or edit tags
   // outside the manager at any time, even while a preview is playing.
   const dir=state.Dir,revision=sourceRevision;
   const latest=await request("tracks");
   if(quitting||revision!==sourceRevision||dir!==state.Dir||!ready(state))return;
   tracks=latest;
   const current=selected&&tracks.find(t=>t.ID===selected.ID);
   if(current){
    selected=current;
    $("song").textContent=current.Title;
    $("artist").textContent=[current.Artist,current.File].filter(Boolean).join(" · ");
    $("extras").hidden=!current.Owned;
    artVersion++;
    previewLabels();
    updateTrackArt();
   }
   render();
   diagnostic();
   queueCovers();
  }catch(e){if(!quitting)fail(e)}
  finally{
   checkingLibrary=false;
   if(!quitting)paintCoverJob();
  }
 };
 $("cancelCovers").onclick=()=>{
  if(!coverJob?.running)return;
  coverJob.cancelled=true;
  coverJob.controller?.abort();
  paintCoverJob();
 };
}
function resetCoverJob(){
 if(coverJob){
  coverJob.cancelled=true;
  coverJob.controller?.abort();
  coverJob=null;
 }
 paintCoverJob();
}
function paintCoverJob(){
 const job=coverJob;
 $("coverJob").hidden=!job&&!checkingLibrary;
 updateCoverButton();
 if(checkingLibrary&&!job){
  $("coverAction").textContent=tr("正在检查曲库…","Checking library…");
  $("coverProgress").removeAttribute("value");
  $("coverProgress").hidden=false;
  $("cancelCovers").hidden=true;
  $("coverStatus").textContent="";
 }
 if(!job)return;
 const c=job.counts;
 const found=c.embedded+c.online;
 const status=job.running?
   (job.cancelled?tr("正在取消…","Cancelling…"):tr("正在补全封面","Filling covers")):
   (job.cancelled?tr("已取消","Cancelled"):tr("封面检查完成","Cover check complete"));
 $("coverAction").textContent=status+" · "+job.done+" / "+job.queue.length;
 $("coverProgress").max=Math.max(1,job.queue.length);
 $("coverProgress").value=job.done;
 $("coverProgress").hidden=!job.running;
 $("cancelCovers").hidden=!job.running;
 $("cancelCovers").disabled=job.cancelled;
 const summary=[
  tr("已补全 ","Found ")+found,
  tr("已有 ","Existing ")+c.existing,
  tr("跳过 ","Skipped ")+c.skipped,
  tr("未匹配 ","No match ")+c.missing,
  tr("网络错误 ","Network errors ")+c.offline
 ];
 if(c.error)summary.push(tr("其他错误 ","Other errors ")+c.error);
 $("coverStatus").textContent=job.queue.length?summary.join(" · "):
  tr("请先用管理器导入歌曲。","Import tracks using the manager first.");
 $("coverStatus").classList.toggle("warn",!!(c.error||c.offline));
}

// Snapshot the IDs of the whole managed library, including parked tracks.
// Imports also enter this queue, restricted to the newly imported IDs.
function queueCovers(imported){
 const ids=imported?new Set(imported):null;
 const items=tracks.filter(t=>t.Owned&&(!ids||ids.has(t.ID)));
 const online=$("onlineCovers").checked;
 const queue=items.map(t=>({track:t,imported:!!ids}));
 if(coverJob?.running&&!coverJob.cancelled){
  if(ids)coverJob.queue.push(...queue);
  paintCoverJob();
  return;
 }
 const job={
  queue,online,done:0,running:true,cancelled:false,
  counts:{embedded:0,online:0,existing:0,missing:0,skipped:0,offline:0,error:0}
 };
 coverJob=job;
 if(!items.length)job.running=false;
 paintCoverJob();
 if(!items.length)return;
 runCoverQueue(job).catch(e=>{if(coverJob===job&&!quitting)fail(e)}).finally(()=>{
  job.running=false;
  if(coverJob===job&&!quitting)paintCoverJob();
 });
}
async function fillTrack(job,t,imported){
 if(t.Issue)return "skipped";
 const checkEmbedded=!imported&&t.CoverSource==="online"&&!!t.Cover;
 if(t.CoverSource==="manual"||(t.Cover&&!checkEmbedded)){
  // putSong extracts embedded artwork during import, before this pass.
  return imported&&t.CoverSource==="embedded"?"embedded":"existing";
 }
 await coverPreference;
 if(job.cancelled)return;
 const online=!checkEmbedded&&job.online&&savedOnline&&$("onlineCovers").checked&&!t.Embedded;
 if(imported&&!online&&!t.Embedded)return "skipped";
 const controller=new AbortController();
 job.controller=controller;
 job.fetchOnline=online;
 try{
  const url="fill-cover?id="+encodeURIComponent(t.ID)+"&online="+(online?"1":"0");
  const response=await request(url,"",controller.signal);
  if(job.cancelled)return;
  if(checkEmbedded&&response.Status==="online")return "existing";
  if(response.Status==="manual")return "existing";
  if(response.Status==="online"){
   t.Provider=response.Provider;
   t.Match=response.Match;
  }
  return Object.hasOwn(job.counts,response.Status)?response.Status:"error";
 }catch(e){
  if(job.cancelled)return;
  return controller.signal.aborted?"skipped":"error";
 }finally{job.controller=null}
}
async function runCoverQueue(job){
 do{
  while(job.done<job.queue.length&&!job.cancelled){
   const {track,imported}=job.queue[job.done];
   const status=await fillTrack(job,track,imported);
   if(job.cancelled||coverJob!==job)break;
   job.counts[status]++;
   job.done++;
   paintCoverJob();
   // Yield even if all items were already covered, so Cancel stays responsive.
   if(job.done%32===0)await new Promise(resolve=>setTimeout(resolve,0));
  }
  if(coverJob!==job||quitting)return;
  // Refresh just the cover fields. Do not reselect a track, restart its audio,
  // modify the search, or overwrite changes to the playing queue.
  const fresh=await request("tracks");
  if(coverJob!==job||quitting)return;
  const byID=new Map(fresh.map(t=>[t.ID,t]));
  for(const t of tracks){
   const latest=byID.get(t.ID);
   if(!latest||latest.Time!==t.Time)continue;
   t.Cover=latest.Cover;
   t.CoverSource=latest.CoverSource;
   if(latest.Provider!==t.Provider)t.Match="";
   t.Provider=latest.Provider;
   t.Embedded=latest.Embedded;
  }
  artVersion++;
  render();
  previewLabels();
  updateTrackArt();
  // Another import can arrive while the last metadata refresh is in flight.
 }while(!job.cancelled&&job.done<job.queue.length);
}
