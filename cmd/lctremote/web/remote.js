const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];
const params=new URLSearchParams(location.search);
const isMobile=/Android|iPhone|iPad|Mobile/i.test(navigator.userAgent)||params.get('client')==='mobile';
const clientType=params.get('client')||(isMobile?'mobile':'desktop');
let token='',seq=0,connected=false,permissions={control:false,clipboard:false,files:false,pointerOverlay:true};
let sessionMode='pointer',inputMode='direct',frameW=1,frameH=1,frameCounter=0,frameWindow=performance.now();
let fitScale=1,viewScale=1,panX=0,panY=0,hasFrame=false;
let pendingMove=null,moveBusy=false,lastTap=null,activeGesture=null,longPressTimer=null,longPressFired=false;
const pointers=new Map();

function nativeCall(name,...args){try{window.LCTNative?.[name]?.(...args)}catch{}}
function haptic(ms=18){nativeCall('haptic',ms);try{navigator.vibrate?.(ms)}catch{}}
function sleep(ms){return new Promise(r=>setTimeout(r,ms))}
function clamp(v,min,max){return Math.max(min,Math.min(max,v))}
function distance(a,b){return Math.hypot(a.x-b.x,a.y-b.y)}
function midpoint(a,b){return{x:(a.x+b.x)/2,y:(a.y+b.y)/2}}
function showGesture(message){const el=$('#gestureToast');el.textContent=message;el.classList.add('show');clearTimeout(el._t);el._t=setTimeout(()=>el.classList.remove('show'),1100)}
function setStatus(text,online=false){$('#remoteStatus').textContent=text;$('#sessionTitle').classList.toggle('online',online)}
async function req(path,opts={}){const headers={...(opts.headers||{})};if(token)headers['X-Session-Token']=token;if(opts.body&&!headers['Content-Type']&&!(opts.body instanceof FormData))headers['Content-Type']='application/json';const start=performance.now();const r=await fetch(path,{cache:'no-store',...opts,headers});const elapsed=Math.round(performance.now()-start);$('#latency').textContent=`${elapsed} ms`;if(!r.ok)throw new Error((await r.text()).trim()||r.statusText);return r}

function prefill(){if(params.get('name'))$('#name').value=params.get('name');else if(clientType==='desktop')$('#name').value='Windows desktop';else if(isMobile)$('#name').value='My phone';if(params.get('quality'))$('#quality').value=params.get('quality');if(params.get('pairPin'))$('#remotePin').value=params.get('pairPin')}
prefill();

async function connectSession(){const btn=$('#connectBtn');btn.disabled=true;$('#connectError').textContent='';setStatus('Waiting for host approval…');try{const r=await req('/api/remote/connect',{method:'POST',body:JSON.stringify({pin:$('#remotePin').value.trim(),name:$('#name').value.trim(),quality:$('#quality').value,clientType})});const j=await r.json();token=j.token;permissions=j.permissions;sessionMode=j.mode||'pointer';connected=true;$('#connectMain').classList.add('hidden');$('#sessionUI').classList.remove('hidden');$('#topDisconnect').classList.remove('hidden');setStatus('Connected',true);document.body.classList.add('session-active');nativeCall('sessionState','active');updateTools();setSessionModeUI(sessionMode);fitCanvas();frameLoop();statusLoop()}catch(e){setStatus('Not connected');$('#connectError').textContent=e.message}finally{btn.disabled=false}}
$('#connectBtn').onclick=connectSession;
if(params.get('autoPair')==='1'&&params.get('pairPin'))setTimeout(connectSession,350);

function updateTools(){const canControl=!!permissions.control;$$('[data-session-mode="control"],[data-mobile-session-mode="control"]').forEach(x=>x.disabled=!canControl);$$('#leftClick,#rightClick,#keyboardBtn,[data-key],#mobileKeyboard').forEach(x=>x.disabled=sessionMode!=='control'||!canControl);$('#clipBtn').disabled=!permissions.clipboard;$('#fileInput').disabled=!permissions.files;$('#sheetFileInput').disabled=!permissions.files;if(!canControl&&sessionMode==='control')setSessionMode('pointer',false)}
function setSessionModeUI(mode){sessionMode=mode;$$('[data-session-mode],[data-mobile-session-mode]').forEach(x=>x.classList.toggle('active',(x.dataset.sessionMode||x.dataset.mobileSessionMode)===mode));$('#modeNotice').innerHTML=mode==='pointer'?'<strong>Pointer mode</strong> · your cursor is separate from the host cursor':'<strong>Control mode</strong> · mouse and keyboard input are active';updateTools()}
async function setSessionMode(mode,notify=true){if(mode==='control'&&!permissions.control){showGesture('Host has disabled control');return}try{await req('/api/remote/mode',{method:'POST',body:JSON.stringify({mode})});setSessionModeUI(mode);haptic();if(notify)showGesture(mode==='pointer'?'Separate pointer enabled':'Control enabled')}catch(e){showGesture(e.message)}}
function setInputMode(mode){inputMode=mode;$$('[data-input-mode],[data-mobile-input-mode]').forEach(x=>x.classList.toggle('active',(x.dataset.inputMode||x.dataset.mobileInputMode)===mode));showGesture(mode==='direct'?'Direct touch: tap where you want':'Trackpad: move relatively');haptic()}

async function statusLoop(){while(connected){try{const r=await req('/api/remote/status');const j=await r.json();permissions=j.permissions||permissions;renderParticipants(j.participants||[]);if(j.session?.mode&&j.session.mode!==sessionMode)setSessionModeUI(j.session.mode);$('#remoteFps').textContent=`${j.captureFps||0} FPS`;updateTools();if(!j.active)throw new Error('Host stopped receiving')}catch(e){if(connected){endSession(e.message);break}}await sleep(1500)}}
function renderParticipants(items){const bar=$('#participantBar');const visible=items.filter(x=>x.visible);bar.innerHTML=visible.map(x=>`<div class="participant-chip"><i style="background:${escapeHtml(x.color)}">${escapeHtml((x.label||'R')[0].toUpperCase())}</i><span>${escapeHtml(x.label)} · ${escapeHtml(x.mode)}</span></div>`).join('')}
function escapeHtml(s){return String(s??'').replace(/[&<>'"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;',"'":'&#39;','"':'&quot;'}[c]))}

async function frameLoop(){const canvas=$('#screen'),ctx=canvas.getContext('2d',{alpha:false,desynchronized:true});while(connected){try{const r=await req(`/api/remote/frame?after=${seq}`);if(r.status===204)continue;seq=Number(r.headers.get('X-Frame-Seq')||seq);frameW=Number(r.headers.get('X-Frame-Width')||1);frameH=Number(r.headers.get('X-Frame-Height')||1);const bmp=await createImageBitmap(await r.blob());const first=!hasFrame;if(canvas.width!==bmp.width||canvas.height!==bmp.height){canvas.width=bmp.width;canvas.height=bmp.height;frameW=bmp.width;frameH=bmp.height}ctx.drawImage(bmp,0,0);bmp.close();hasFrame=true;$('#viewerPlaceholder').classList.add('hidden');frameCounter++;const now=performance.now();if(now-frameWindow>=1000){$('#remoteFps').textContent=`${frameCounter} FPS`;frameCounter=0;frameWindow=now}if(first)fitCanvas()}catch(e){if(connected)await sleep(350)}}}

function stageRect(){return $('#viewerStage').getBoundingClientRect()}
function applyCanvasTransform(){const c=$('#screen');c.style.transform=`translate(${panX}px,${panY}px) scale(${viewScale})`}
function fitCanvas(){if(!hasFrame)return;const r=stageRect();fitScale=Math.min(r.width/frameW,r.height/frameH);viewScale=fitScale;panX=(r.width-frameW*viewScale)/2;panY=(r.height-frameH*viewScale)/2;applyCanvasTransform();showGesture('Fit to screen')}
function zoomAt(factor,cx=null,cy=null){if(!hasFrame)return;const r=stageRect();cx??=r.width/2;cy??=r.height/2;const old=viewScale,newScale=clamp(old*factor,fitScale*.7,Math.max(fitScale*5,2.5));const localX=(cx-panX)/old,localY=(cy-panY)/old;viewScale=newScale;panX=cx-localX*newScale;panY=cy-localY*newScale;applyCanvasTransform()}
$('#zoomIn').onclick=()=>zoomAt(1.2);$('#zoomOut').onclick=()=>zoomAt(1/1.2);$('#fitScreen').onclick=fitCanvas;window.addEventListener('resize',()=>{if(viewScale<=fitScale*1.05)fitCanvas()});

function canvasPoint(clientX,clientY,allowOutside=false){const r=$('#screen').getBoundingClientRect();if(!allowOutside&&(clientX<r.left||clientX>r.right||clientY<r.top||clientY>r.bottom))return null;return{x:clamp((clientX-r.left)/r.width,0,1),y:clamp((clientY-r.top)/r.height,0,1)}}
function rawSend(evt){if(!connected)return Promise.resolve();return req('/api/remote/input',{method:'POST',body:JSON.stringify(evt)}).catch(e=>{if(!/switch to Control/.test(e.message))showGesture(e.message)})}
function queueMove(evt){pendingMove=evt;if(moveBusy)return;moveBusy=true;(async()=>{while(pendingMove&&connected){const current=pendingMove;pendingMove=null;await rawSend(current);await sleep(isMobile?22:16)}moveBusy=false})()}
async function flushMove(){while(moveBusy||pendingMove)await sleep(5)}
async function button(button,down){await flushMove();return rawSend({type:'button',button,down})}
async function click(buttonName='left',count=1){if(sessionMode==='pointer'){await rawSend({type:'pulse'});haptic();return}for(let i=0;i<count;i++){await button(buttonName,true);await sleep(28);await button(buttonName,false);if(i+1<count)await sleep(55)}haptic()}
function sendKey(key){if(sessionMode!=='control')return showGesture('Switch to Control mode for keyboard input');rawSend({type:'key',key:Number(key),down:true}).then(()=>rawSend({type:'key',key:Number(key),down:false}));haptic()}

const stage=$('#viewerStage');
stage.addEventListener('contextmenu',e=>{e.preventDefault();const p=canvasPoint(e.clientX,e.clientY);if(p){queueMove({type:'move_abs',...p});sessionMode==='pointer'?rawSend({type:'pulse'}):click('right')}});
stage.addEventListener('wheel',e=>{if(!connected)return;e.preventDefault();if(e.ctrlKey){zoomAt(e.deltaY<0?1.12:1/1.12,e.clientX-stageRect().left,e.clientY-stageRect().top);return}if(sessionMode==='control')rawSend({type:'wheel',delta:e.deltaY>0?-120:120})},{passive:false});

stage.addEventListener('pointerdown',e=>{if(!connected||!hasFrame)return;stage.setPointerCapture(e.pointerId);const point={x:e.clientX,y:e.clientY};pointers.set(e.pointerId,point);clearTimeout(longPressTimer);longPressFired=false;
  if(pointers.size===2){cancelSingleGesture();const [a,b]=[...pointers.values()];activeGesture={type:'multi',startDist:distance(a,b),startScale:viewScale,startPanX:panX,startPanY:panY,startMid:midpoint(a,b),lastMid:midpoint(a,b),lastAvgY:(a.y+b.y)/2};return}
  if(pointers.size>2)return;
  const norm=canvasPoint(e.clientX,e.clientY);if(!norm)return;
  activeGesture={type:'single',id:e.pointerId,start:{...point},last:{...point},normStart:norm,startTime:performance.now(),moved:false,dragging:false};
  if(inputMode==='direct'&&sessionMode==='pointer')queueMove({type:'move_abs',...norm});
  longPressTimer=setTimeout(async()=>{if(!activeGesture||activeGesture.type!=='single'||activeGesture.moved)return;longPressFired=true;const pressPoint=canvasPoint(activeGesture.last.x,activeGesture.last.y)||activeGesture.normStart;await flushMove();await rawSend({type:'move_abs',...pressPoint});if(sessionMode==='pointer')await rawSend({type:'pulse'});else await click('right');showGesture(sessionMode==='pointer'?'Pointer highlighted':'Right click');haptic(28)},620);
});

stage.addEventListener('pointermove',e=>{if(!pointers.has(e.pointerId))return;pointers.set(e.pointerId,{x:e.clientX,y:e.clientY});
  if(pointers.size>=2){clearTimeout(longPressTimer);const [a,b]=[...pointers.values()];if(!activeGesture||activeGesture.type!=='multi')return;const dist=distance(a,b),mid=midpoint(a,b),ratio=dist/Math.max(1,activeGesture.startDist);const stageR=stageRect();if(Math.abs(ratio-1)>.035||viewScale>fitScale*1.04){const old=viewScale;const desired=clamp(activeGesture.startScale*ratio,fitScale*.7,Math.max(fitScale*5,2.5));const localX=(activeGesture.startMid.x-stageR.left-activeGesture.startPanX)/activeGesture.startScale;const localY=(activeGesture.startMid.y-stageR.top-activeGesture.startPanY)/activeGesture.startScale;viewScale=desired;panX=mid.x-stageR.left-localX*desired;panY=mid.y-stageR.top-localY*desired;applyCanvasTransform()}else if(sessionMode==='control'){const avgY=(a.y+b.y)/2,dy=avgY-activeGesture.lastAvgY;if(Math.abs(dy)>7){rawSend({type:'wheel',delta:dy>0?-120:120});activeGesture.lastAvgY=avgY}}activeGesture.lastMid=mid;return}
  if(!activeGesture||activeGesture.type!=='single'||activeGesture.id!==e.pointerId)return;const g=activeGesture,dx=e.clientX-g.last.x,dy=e.clientY-g.last.y,total=Math.hypot(e.clientX-g.start.x,e.clientY-g.start.y);const moveThreshold=isMobile?18:5,dragThreshold=isMobile?26:8;if(total>moveThreshold){g.moved=true;clearTimeout(longPressTimer)}
  if(inputMode==='trackpad'){if(dx||dy)queueMove({type:'move_rel',dx:Math.round(dx*(isMobile?1.45:1.2)),dy:Math.round(dy*(isMobile?1.45:1.2))})}
  else{const norm=canvasPoint(e.clientX,e.clientY,true);if(norm){if(sessionMode==='control'){if(!g.dragging&&total>dragThreshold){g.dragging=true;(async()=>{await flushMove();await rawSend({type:'move_abs',...g.normStart});await button('left',true);queueMove({type:'move_abs',...norm})})()}else if(g.dragging)queueMove({type:'move_abs',...norm})}else queueMove({type:'move_abs',...norm})}}
  g.last={x:e.clientX,y:e.clientY};
});

stage.addEventListener('pointerup',async e=>{const had=pointers.has(e.pointerId);pointers.delete(e.pointerId);clearTimeout(longPressTimer);if(!had)return;if(pointers.size){if(pointers.size===1){const [remaining]=[...pointers.entries()];activeGesture={type:'single',id:remaining[0],start:{...remaining[1]},last:{...remaining[1]},normStart:canvasPoint(remaining[1].x,remaining[1].y,true)||{x:.5,y:.5},startTime:performance.now(),moved:true,dragging:false}}return}
  const g=activeGesture;activeGesture=null;if(!g||g.type!=='single'||longPressFired)return;if(g.dragging){await flushMove();await button('left',false);return}const duration=performance.now()-g.startTime;if(!g.moved&&duration<560){const now={time:performance.now(),x:e.clientX,y:e.clientY};const double=lastTap&&now.time-lastTap.time<360&&Math.hypot(now.x-lastTap.x,now.y-lastTap.y)<36;lastTap=double?null:now;const releasePoint=canvasPoint(e.clientX,e.clientY)||g.normStart;await flushMove();await rawSend({type:'move_abs',...releasePoint});if(sessionMode==='pointer'){await rawSend({type:'pulse'});showGesture('Pointer highlighted')}else await click('left',double?2:1)}});
stage.addEventListener('pointercancel',e=>{pointers.delete(e.pointerId);clearTimeout(longPressTimer);if(activeGesture?.dragging&&sessionMode==='control')button('left',false);activeGesture=null});
function cancelSingleGesture(){clearTimeout(longPressTimer);if(activeGesture?.dragging&&sessionMode==='control')button('left',false);activeGesture=null}

$$('[data-session-mode]').forEach(b=>b.onclick=()=>setSessionMode(b.dataset.sessionMode));$$('[data-mobile-session-mode]').forEach(b=>b.onclick=()=>setSessionMode(b.dataset.mobileSessionMode));
$$('[data-input-mode]').forEach(b=>b.onclick=()=>setInputMode(b.dataset.inputMode));$$('[data-mobile-input-mode]').forEach(b=>b.onclick=()=>setInputMode(b.dataset.mobileInputMode));
$('#leftClick').onclick=()=>click('left');$('#rightClick').onclick=()=>click('right');$('#sheetLeft').onclick=()=>click('left');$('#sheetRight').onclick=()=>click('right');
$$('[data-key]').forEach(b=>b.onclick=()=>sendKey(b.dataset.key));

const hiddenInput=$('#hiddenInput');function openKeyboard(){if(sessionMode!=='control')return showGesture('Switch to Control mode first');hiddenInput.value='';hiddenInput.focus({preventScroll:true});nativeCall('showKeyboard');haptic()}
$('#keyboardBtn').onclick=openKeyboard;$('#mobileKeyboard').onclick=openKeyboard;
hiddenInput.addEventListener('input',()=>{if(hiddenInput.value){rawSend({type:'text',text:hiddenInput.value});hiddenInput.value=''}});hiddenInput.addEventListener('keydown',e=>{if([8,9,13,27,32,37,38,39,40,46].includes(e.keyCode)){e.preventDefault();sendKey(e.keyCode)}});
document.addEventListener('keydown',e=>{if(!connected||document.activeElement===hiddenInput||!$('#clipModal').classList.contains('hidden'))return;if(e.key.length===1){if(sessionMode==='control'){rawSend({type:'text',text:e.key});e.preventDefault()}}else if([8,9,13,27,32,37,38,39,40,46].includes(e.keyCode)){sendKey(e.keyCode);e.preventDefault()}});

function openClipboard(){$('#clipModal').classList.remove('hidden')}function closeClipboard(){$('#clipModal').classList.add('hidden')}
$('#clipBtn').onclick=openClipboard;$('#sheetClip').onclick=()=>{closeMore();openClipboard()};$('#clipClose').onclick=closeClipboard;$('#clipSend').onclick=async()=>{try{await req('/api/remote/clipboard',{method:'POST',body:JSON.stringify({text:$('#clipText').value})});closeClipboard();showGesture('Clipboard sent')}catch(e){showGesture(e.message)}};$('#clipGet').onclick=async()=>{try{const j=await (await req('/api/remote/clipboard')).json();$('#clipText').value=j.text;showGesture('Clipboard loaded')}catch(e){showGesture(e.message)}};
async function uploadFile(file){if(!file)return;const form=new FormData();form.append('file',file);try{setStatus(`Uploading ${file.name}…`,true);await req('/api/remote/upload',{method:'POST',body:form});setStatus('Connected',true);showGesture('File sent to host')}catch(e){showGesture(e.message)}}
$('#fileInput').onchange=e=>{uploadFile(e.target.files[0]);e.target.value=''};$('#sheetFileInput').onchange=e=>{uploadFile(e.target.files[0]);e.target.value='';closeMore()};

function toggleFullscreen(){if(!document.fullscreenElement)document.documentElement.requestFullscreen?.();else document.exitFullscreen?.()}
$('#fullBtn').onclick=toggleFullscreen;$('#sheetFullscreen').onclick=()=>{closeMore();toggleFullscreen()};$('#sheetFit').onclick=()=>{closeMore();fitCanvas()};
const more=$('#moreSheet');function openMore(){more.classList.remove('hidden')}function closeMore(){more.classList.add('hidden')}
$('#mobileMore').onclick=openMore;$('#closeMore').onclick=closeMore;more.onclick=e=>{if(e.target===more)closeMore()};$$('[data-sheet-input]').forEach(b=>b.onclick=()=>{setInputMode(b.dataset.sheetInput);closeMore()});

$('#topDisconnect').onclick=()=>endSession('Disconnected');$('#sheetDisconnect').onclick=()=>{closeMore();endSession('Disconnected')};
async function endSession(message='Disconnected'){if(!connected)return;connected=false;try{await req('/api/remote/disconnect',{method:'POST'})}catch{}token='';setStatus(message);$('#sessionUI').classList.add('hidden');$('#connectMain').classList.remove('hidden');$('#topDisconnect').classList.add('hidden');$('#viewerPlaceholder').classList.remove('hidden');hasFrame=false;pointers.clear();document.body.classList.remove('session-active');nativeCall('sessionState','inactive')}
window.addEventListener('beforeunload',()=>{if(token)navigator.sendBeacon(`/api/remote/disconnect?token=${encodeURIComponent(token)}`)});
