"use strict";
// Only translate explicit UI labels. User content, paths and track tags must
// never be used as translation keys, including when they match a button.
let language=/^zh(?:-|$)/i.test(navigator.language)?"zh-CN":"en";
const tr=(zh,en)=>language==="en"?en:zh;
const trackCount=n=>tr(n+" 首",n+(n===1?" track":" tracks"));
const languageHeader=()=>({"X-TideFM-Language":language});

// Modal dialogs make the page toolbar inert, so provide the same control
// inside them. Cloning the selector must not duplicate the header IDs.
const toolbar=document.querySelector("header .languages");
for(const dialog of document.querySelectorAll("dialog")){
 const control=toolbar.cloneNode(true);
 for(const button of control.querySelectorAll("button"))button.removeAttribute("id");
 dialog.prepend(control);
}
const translations=[];
for(const [name,attr] of [["data-en",null],["data-en-label","aria-label"],["data-en-title","title"],["data-en-placeholder","placeholder"]]){
 for(const node of document.querySelectorAll("["+name+"]")){
  const zh=attr?node.getAttribute(attr):node.textContent, en=node.getAttribute(name);
  translations.push(()=>{
   if(attr)node.setAttribute(attr,tr(zh,en));
   else node.textContent=tr(zh,en);
  });
 }
}
function localizeLabels(){
 document.documentElement.lang=language;
 for(const translate of translations)translate();
 for(const button of document.querySelectorAll("[data-language]")){
  button.setAttribute("aria-pressed",button.dataset.language===language);
 }
}
