const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];
let state=null,busy=false,lastPairURI='',qrStream=null,qrScanTimer=null,qrFacing='environment';
const RECENT_KEY='texiol.dexk.saved.local.v3';

function escapeHtml(s){return String(s??'').replace(/[&<>'"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;',"'":'&#39;','"':'&quot;'}[c]))}
function toast(message,type='info'){const t=$('#toast');t.textContent=message;t.dataset.type=type;t.classList.add('show');clearTimeout(t._timer);t._timer=setTimeout(()=>t.classList.remove('show'),2200)}
async function api(path,opts={}){const headers={...(opts.headers||{})};if(opts.body&&!headers['Content-Type'])headers['Content-Type']='application/json';const r=await fetch(path,{cache:'no-store',...opts,headers});if(!r.ok)throw new Error((await r.text()).trim()||r.statusText);return r.json()}
function page(name){$$('.nav-item').forEach(x=>x.classList.toggle('active',x.dataset.page===name));$$('.page').forEach(x=>x.classList.toggle('active',x.id===`page-${name}`));window.scrollTo({top:0,behavior:'smooth'});if(name==='connect')setTimeout(()=>$('#connectAddress')?.focus(),160)}
function getRecents(){try{return JSON.parse(localStorage.getItem(RECENT_KEY)||'[]')}catch{return []}}
function saveRecent(target,name='Windows desktop',quality='balanced'){const normalized=normalizeTarget(target);const lanId=lanIdFromTarget(normalized);let items=getRecents().filter(x=>x.target!==normalized&&x.address!==normalized);items.unshift({target:normalized,lanId,name,quality,lastUsed:new Date().toISOString()});items=items.slice(0,12);localStorage.setItem(RECENT_KEY,JSON.stringify(items));renderRecents();refreshRecentPresence()}
function clearRecents(){localStorage.removeItem(RECENT_KEY);renderRecents()}
function relativeTime(value){const d=new Date(value),seconds=Math.max(1,Math.round((Date.now()-d)/1000));if(seconds<60)return 'just now';if(seconds<3600)return `${Math.floor(seconds/60)}m ago`;if(seconds<86400)return `${Math.floor(seconds/3600)}h ago`;return `${Math.floor(seconds/86400)}d ago`}
function lanIdFromTarget(raw){const digits=String(raw||'').replace(/\D/g,'');return digits.length===12&&digits[0]==='3'?digits:''}
function formatLanId(raw){const d=String(raw||'').replace(/\D/g,'');return d.length===12?`${d.slice(0,3)} ${d.slice(3,6)} ${d.slice(6,9)} ${d.slice(9,12)}`:String(raw||'')}
function normalizeTarget(raw){let value=String(raw||'').trim();if(!value)return '';const id=lanIdFromTarget(value);if(id)return id;value=value.replace(/^https?:\/\//i,'').replace(/\/$/,'');if(!/:\d+$/.test(value))value+=':45911';return value}
let idResolveSequence=0;
async function showIdResolution(input,output){const sequence=++idResolveSequence;const raw=String(input?.value||'').trim();const digits=raw.replace(/\D/g,'');output.className='id-resolution';if(!raw){output.textContent='';return}if(digits.length!==12||digits[0]!=='3'){output.textContent=/^\d[\d\s-]*$/.test(raw)?'Enter all 12 Local Device ID digits.':'Direct LAN address will be used.';return}output.textContent='Resolving Local Device ID…';try{const result=await api('/api/host/decode-id?id='+encodeURIComponent(raw));if(sequence!==idResolveSequence)return;output.textContent=`Resolves locally to ${result.ip}:${result.port}`;output.classList.add('valid')}catch(error){if(sequence!==idResolveSequence)return;output.textContent=error.message||'Invalid Local Device ID';output.classList.add('invalid')}}
function parsePairingLink(raw){
  const value=String(raw||'').trim();
  if(!value)throw new Error('Pairing link is empty');
  let url;
  try{url=new URL(value)}catch{throw new Error('This is not a valid pairing link')}
  if(url.protocol!=='dexk:'||url.hostname!=='pair')throw new Error('This is not a Dexk pairing QR');
  const address=url.searchParams.get('a')||'',pin=url.searchParams.get('p')||'',expiry=Number(url.searchParams.get('e')||0),device=url.searchParams.get('id')||url.searchParams.get('d')||'';
  if(!/^[0-9]{8}$/.test(pin))throw new Error('The pairing QR is incomplete');
  if(expiry&&Math.floor(Date.now()/1000)>expiry)throw new Error('This pairing QR has expired');
  const localId=lanIdFromTarget(device);
  const target=localId||normalizeTarget(address);
  if(!target)throw new Error('The pairing QR has no usable local target');
  return {address:target,pin,target:url.searchParams.get('target')||'windows',device:localId};
}
function applyPairingLink(raw){const pair=parsePairingLink(raw);$('#connectAddress').value=pair.address;$('#connectPin').value=pair.pin;$('#connectMessage').textContent=`Ready to connect locally${pair.device?' · '+formatLanId(pair.device):''}.`;page('connect');toast('Local pairing details loaded','success');return pair}
async function pastePairingLink(){try{const raw=await navigator.clipboard.readText();applyPairingLink(raw)}catch(e){toast(e.message||'Clipboard access was blocked','error')}}
function stopQrScanner(){if(qrScanTimer){clearInterval(qrScanTimer);qrScanTimer=null}if(qrStream){qrStream.getTracks().forEach(t=>t.stop());qrStream=null}$('#qrCamera').srcObject=null;$('#qrScannerModal').classList.add('hidden')}
async function startQrScanner(){
  if(!('BarcodeDetector' in window)){toast('This Edge/Chrome version cannot scan QR directly. Use Paste pairing link instead.','error');return}
  let supported=[];try{supported=await BarcodeDetector.getSupportedFormats()}catch{}
  if(!supported.includes('qr_code')){toast('QR scanning is not supported by this browser camera engine','error');return}
  stopQrScanner();$('#qrScannerModal').classList.remove('hidden');$('#qrScannerMessage').textContent='Starting camera…';
  try{
    qrStream=await navigator.mediaDevices.getUserMedia({video:{facingMode:{ideal:qrFacing},width:{ideal:1280},height:{ideal:720}},audio:false});
    const video=$('#qrCamera');video.srcObject=qrStream;await video.play();const detector=new BarcodeDetector({formats:['qr_code']});$('#qrScannerMessage').textContent='Point the camera at the receiver QR.';
    let scanning=false;qrScanTimer=setInterval(async()=>{if(scanning||video.readyState<2)return;scanning=true;try{const codes=await detector.detect(video);if(codes.length){const raw=codes[0].rawValue||'';applyPairingLink(raw);stopQrScanner()}}catch(e){$('#qrScannerMessage').textContent=e.message||'Unable to read this QR'}finally{scanning=false}},250);
  }catch(e){stopQrScanner();toast(e.message||'Camera permission was not granted','error')}
}
async function pasteInto(input){try{const value=await navigator.clipboard.readText();input.value=value.trim();input.focus();toast('Address pasted')}catch{toast('Clipboard access was blocked','error')}}

function permissionRows(p){const rows=[
  ['control','Mouse and keyboard','Allow participants to switch from Pointer to Control mode','⌁'],
  ['pointerOverlay','Collaboration cursors','Show a separate labelled cursor for every participant on the host','✦'],
  ['clipboard','Clipboard text','Send and request text during an approved session','▤'],
  ['files','File receiving','Accept files into the dedicated Downloads folder','▱']
];
return rows.map(([key,title,copy,icon])=>`<label class="setting-row"><span class="setting-icon">${icon}</span><span class="setting-copy"><strong>${title}</strong><small>${copy}</small></span><span class="toggle"><input type="checkbox" data-perm="${key}" ${p[key]?'checked':''}><i></i></span></label>`).join('')}
function capabilityRows(p){const rows=[['control','Mouse and keyboard'],['pointerOverlay','Separate participant cursors'],['clipboard','Clipboard text'],['files','File receiving']];return rows.map(([k,label])=>`<div class="capability"><span class="capability-state ${p[k]?'enabled':'disabled'}">${p[k]?'✓':'—'}</span><div><strong>${label}</strong><small>${p[k]?'Enabled for approved sessions':'Disabled by host'}</small></div></div>`).join('')}
function bindPermissions(){$$('[data-perm]').forEach(el=>el.onchange=savePermissions)}
async function savePermissions(ev){if(!state||busy)return;busy=true;const p={...state.permissions,[ev.target.dataset.perm]:ev.target.checked};try{await api('/api/host/permissions',{method:'POST',body:JSON.stringify(p)});toast('Permissions updated','success')}catch(e){toast(e.message,'error')}finally{busy=false;await refresh()}}
function renderLogs(el,logs,limit=12,filter=null){let rows=(logs||[]).filter(x=>!filter||filter(x)).slice(-limit).reverse();if(!rows.length){el.innerHTML='<div class="empty-state"><span>○</span><strong>No activity yet</strong><p>Session and security events will appear here.</p></div>';return}el.innerHTML=rows.map(x=>`<div class="activity-row"><span class="activity-time">${new Date(x.time).toLocaleTimeString([],{hour:'2-digit',minute:'2-digit',second:'2-digit'})}</span><span class="activity-kind ${escapeHtml(x.level)}">${escapeHtml(x.level)}</span><span class="activity-message">${escapeHtml(x.message)}</span></div>`).join('')}
function renderSessions(){
  const sessions=state?.sessions||[],list=$('#sessionList');
  $('#homeSessionCount').textContent=sessions.length;$('#navSessionCount').textContent=sessions.length;$('#navSessionCount').classList.toggle('hidden',!sessions.length);
  if(!sessions.length){
    list.innerHTML='<div class="empty-session-card"><div class="empty-illustration"><span></span><span></span><span></span></div><h3>No active sessions</h3><p>Approved PC or mobile controllers appear here with their own guide pointer colour. Only one participant can lease the shared Windows cursor at a time.</p><button class="secondary-button" data-go="receive">Open receiving page</button></div>';bindGo();return;
  }
  const owner=state?.controlOwner||{active:false};
  list.innerHTML=sessions.map(s=>{
    const isOwner=owner.active&&owner.sessionId===s.id;
    const cursorTitle=isOwner?'Shared Windows cursor':'Independent guide pointer';
    const cursorCopy=isOwner?'This participant currently owns Windows’ single real system cursor. Other participants remain in Guide Pointer mode.':'This coloured pointer is an overlay. Moving or clicking it does not move the physical Windows cursor.';
    return `<article class="session-card ${isOwner?'control-owner':''}"><div class="session-card-top"><div class="participant-avatar" style="--cursor:${escapeHtml(s.cursorColor||'#6C7CFF')}">${escapeHtml((s.name||'R')[0].toUpperCase())}</div><div class="participant-title"><strong>${escapeHtml(s.name)}</strong><span>${escapeHtml(s.clientType||'browser')} · ${escapeHtml(s.remoteAddress)}</span></div><span class="mode-badge ${isOwner?'control':'pointer'}">${isOwner?'Control owner':'Guide pointer'}</span></div><div class="cursor-preview"><div class="cursor-shape ${isOwner?'halo':''}" style="--cursor:${escapeHtml(s.cursorColor||'#6C7CFF')}"></div><div><strong>${cursorTitle}</strong><small>${cursorCopy}</small></div></div><div class="session-meta"><span><small>Connected</small>${new Date(s.connectedAt).toLocaleTimeString()}</span><span><small>Last activity</small>${relativeTime(s.lastActivity)}</span><span><small>Quality</small>${escapeHtml(s.quality||'balanced')}</span></div><button class="danger-button wide" data-disconnect="${escapeHtml(s.id)}">Disconnect participant</button></article>`;
  }).join('');
}
function renderRecents(){
  const items=getRecents().map(x=>({...x,target:x.target||x.address||''}));
  const strip=$('#recentConnections'),list=$('#recentConnectionList');
  if(strip){
    strip.innerHTML=items.length?items.slice(0,4).map(x=>{
      const id=x.lanId||x.deviceId||lanIdFromTarget(x.target);
      return `<button class="recent-chip" data-recent="${escapeHtml(x.target)}"><span class="recent-dot ${id?'presence-dot':''}" ${id?`data-presence-id="${escapeHtml(id)}"`:''}></span><span>${escapeHtml(id?formatLanId(id):x.target)}</span></button>`;
    }).join(''):'<span class="recent-empty">Saved computers will appear here.</span>';
  }
  if(list){
    list.innerHTML=items.length?items.map(x=>{
      const id=x.lanId||x.deviceId||lanIdFromTarget(x.target);
      const presence=id?`<span class="presence-label" data-presence-label="${escapeHtml(id)}">checking…</span>`:'direct LAN';
      return `<button class="recent-row" data-recent="${escapeHtml(x.target)}" data-name="${escapeHtml(x.name)}" data-quality="${escapeHtml(x.quality)}"><span class="recent-device">${id?'#':'↗'}</span><span><strong>${escapeHtml(id?formatLanId(id):x.target)}</strong><small>${escapeHtml(x.name)} · ${relativeTime(x.lastUsed)} · ${presence}</small></span><span class="recent-open">Open →</span></button>`;
    }).join(''):'<div class="empty-state"><span>↗</span><strong>No saved computers</strong><p>Local Device IDs and direct addresses are stored only in this browser profile.</p></div>';
  }
  document.querySelectorAll('[data-recent]').forEach(el=>{el.onclick=()=>{$('#connectAddress').value=el.dataset.recent||'';if(el.dataset.name)$('#connectName').value=el.dataset.name;if(el.dataset.quality)$('#connectQuality').value=el.dataset.quality;page('connect')}});
}
async function refreshRecentPresence(){const ids=[...new Set(getRecents().map(x=>x.lanId||x.deviceId||lanIdFromTarget(x.target||x.address)).filter(Boolean))];await Promise.all(ids.map(async id=>{let online=false,name='';try{const p=await api('/api/host/presence?id='+encodeURIComponent(id));online=!!p.online;name=p.ip||''}catch{}$$(`[data-presence-id="${id}"]`).forEach(el=>{el.classList.toggle('online',online);el.classList.toggle('offline',!online)});$$(`[data-presence-label="${id}"]`).forEach(el=>{el.textContent=online?`online${name?' · '+name:''}`:'offline / unreachable';el.classList.toggle('online',online);el.classList.toggle('offline',!online)})}))}
function applyHostAppearance(p={}){
  document.documentElement.dataset.theme=p.theme||'midnight';
  document.documentElement.dataset.accent=p.accent||'violet';
}
function renderPreferences(){
  if(!state)return;const p=state.preferences||{};applyHostAppearance(p);
  const select=$('#preferredIp');if(select){const items=state.networkAddresses||[];select.innerHTML=`<option value="">Automatic (recommended)</option>`+items.map(a=>`<option value="${escapeHtml(a.ip)}">${escapeHtml(a.ip)} — ${escapeHtml(a.interface)}${a.primary?' · routed':''}${a.virtual?' · virtual':''}${a.formattedLanId?' · '+escapeHtml(a.formattedLanId):''}</option>`).join('');select.value=p.preferredIp||'';}
  const addresses=state.networkAddresses||[];const chosen=addresses.find(x=>x.ip===state.selectedIp);
  $('#networkRecommendation').textContent=chosen?.primary?'Routed adapter':(p.preferredIp?'Manual':'Auto fallback');
  $('#networkRecommendation').className=`soft-badge ${chosen?.virtual?'warning':'live'}`;
  $('#networkAddressDetails').innerHTML=addresses.length?addresses.map(a=>`<button class="network-address-row ${a.ip===state.selectedIp?'selected':''}" data-alt-ip="${escapeHtml(a.ip)}"><span><strong>${escapeHtml(a.ip)}</strong><small>${escapeHtml(a.interface)} · ${escapeHtml(a.description||'Active IPv4 adapter')}${a.formattedLanId?' · ID '+escapeHtml(a.formattedLanId):''}</small></span><i>${a.primary?'Recommended':a.virtual?'Virtual':'Available'}</i></button>`).join(''):'<div class="empty-state compact"><strong>No active IPv4 adapter</strong></div>';
  const width=$('#captureMaxWidth'),fps=$('#captureFpsSetting'),quality=$('#jpegQuality');
  if(width&&!width.matches(':active'))width.value=p.captureMaxWidth||1920;if(fps&&!fps.matches(':active'))fps.value=p.captureFps||10;if(quality&&!quality.matches(':active'))quality.value=p.jpegQuality||78;
  $('#captureWidthValue').textContent=`${width?.value||p.captureMaxWidth||1920} px`;$('#captureFpsValue').textContent=`${fps?.value||p.captureFps||10} FPS`;$('#jpegQualityValue').textContent=`${quality?.value||p.jpegQuality||78}%`;
  if($('#showControlHalo'))$('#showControlHalo').checked=!!p.showControlHalo;if($('#hostTheme'))$('#hostTheme').value=p.theme||'midnight';if($('#hostAccent'))$('#hostAccent').value=p.accent||'violet';
  if($('#settingsLocalId'))$('#settingsLocalId').textContent=state.formattedLanId||formatLanId(state.lanId);if($('#settingsLocalIdAddress'))$('#settingsLocalIdAddress').textContent=`${state.selectedIp||'No address'} · port 45911 · changes when IP changes`;
}
function preferencePayload(){return {preferredIp:$('#preferredIp')?.value||'',captureMaxWidth:Number($('#captureMaxWidth')?.value||1920),captureFps:Number($('#captureFpsSetting')?.value||10),jpegQuality:Number($('#jpegQuality')?.value||78),showControlHalo:!!$('#showControlHalo')?.checked,theme:$('#hostTheme')?.value||'midnight',accent:$('#hostAccent')?.value||'violet'}}
async function savePreferences(message='Preferences saved'){try{state=await api('/api/host/preferences',{method:'POST',body:JSON.stringify(preferencePayload())});render();toast(message,'success')}catch(e){toast(e.message,'error')}}
function pinCountdown(value){if(!value)return '—';const seconds=Math.max(0,Math.floor((new Date(value).getTime()-Date.now())/1000));if(seconds<=0)return 'rotating…';const m=Math.floor(seconds/60),sec=String(seconds%60).padStart(2,'0');return `${m}:${sec} remaining`}
function render(){if(!state)return;const active=state.active,sessions=state.sessions||[];
  $('#statusPill').className=`status-chip ${active?'live':'paused'}`;$('#statusPill span:last-child').textContent=active?'Ready to receive':'Receiving paused';
  $('#engineState').textContent='Responsive';$('#uptimeHome').textContent=`${Math.floor(state.uptimeSeconds/60)}m uptime`;
  $('#homeFps').textContent=state.captureFps;$('#homeCaptureMs').textContent=state.captureMs;
  $('#homeReceiveBadge').textContent=active?'Receiving':'Paused';$('#homeReceiveBadge').className=`soft-badge ${active?'live':''}`;
  $('#homeReceiveToggle').textContent=active?'Stop receiving':'Start receiving';$('#homeReceiveToggle').className=`${active?'danger-button':'secondary-button'} wide`;
  $('#receiveToggle').textContent=active?'Stop receiving':'Start receiving';$('#receiveToggle').className=active?'danger-button':'primary-button';
  $('#receiveStateText').textContent=active?'Ready for connection':'Paused';$('#receiveStateDetail').textContent=active?'Share the address and one-time PIN. Every request still needs approval.':'Start receiving to create fresh connection credentials.';$('#receivePulse').classList.toggle('live',active);
  $('#address').value=state.directAddress;$('#pin').value=state.pin;$('#deviceId').value=state.formattedLanId||formatLanId(state.lanId);
  const selected=(state.networkAddresses||[]).find(x=>x.ip===state.selectedIp);$('#selectedAdapter').textContent=selected?`${selected.interface}${selected.primary?' · routed':''}${selected.virtual?' · virtual':''}`:'automatic';
  $('#alternateAddresses').innerHTML=(state.networkAddresses||[]).filter(x=>x.ip!==state.selectedIp).map(x=>`<button type="button" class="alternate-address" data-alt-ip="${escapeHtml(x.ip)}">${escapeHtml(x.ip)} · ${escapeHtml(x.interface)}${x.formattedLanId?' · '+escapeHtml(x.formattedLanId):''}</button>`).join('');
  $('#receivedDirectory').textContent=state.receivedDirectory||'—';$('#pinExpiry').textContent=pinCountdown(state.pinExpiresAt);const build=state.build||{};$('#buildChannel').textContent=build.codeSigned?'Trusted signed release':'Unsigned evaluation';$('#buildVersion').textContent=state.version||'1.3.1';$('#settingsBuildChannel').textContent=build.channel||'unknown';$('#settingsBuildCommit').textContent=(build.commit||'development').slice(0,16);$('#signatureBadge').textContent=build.codeSigned?'Signed':'Unsigned';$('#signatureBadge').className=`soft-badge ${build.codeSigned?'live':'warning'}`;
  const qr=$('#pairingQr'),placeholder=$('#qrPlaceholder'),badge=$('#pairingBadge');badge.textContent=active?'Ready to scan':'Paused';badge.className=`soft-badge ${active?'live':''}`;qr.classList.toggle('visible',active);placeholder.classList.toggle('hidden',active);$('#copyPairLink').disabled=!active;$('#downloadPairQr').disabled=!active;if(active&&state.pairURI&&state.pairURI!==lastPairURI){lastPairURI=state.pairURI;qr.src=`/api/host/pair-qr.svg?pin=${encodeURIComponent(state.pin)}&t=${Date.now()}`}if(!active){lastPairURI='';qr.removeAttribute('src')}
  $('#permissionPage').innerHTML=permissionRows(state.permissions);$('#receivePermissionSummary').innerHTML=capabilityRows(state.permissions);bindPermissions();
  $('#diagFps').textContent=state.captureFps;$('#diagMs').textContent=state.captureMs;$('#diagSeq').textContent=Number(state.frameSequence||0).toLocaleString();$('#diagUptime').textContent=`${Math.floor(state.uptimeSeconds/60)}m`;renderPreferences();
  renderSessions();renderLogs($('#homeLog'),state.logs,8);renderLogs($('#fullLog'),state.logs,80);renderLogs($('#fileLog'),state.logs,20,x=>/file/i.test(x.message));
}
async function refresh(){try{state=await api('/api/host/status');render()}catch(e){$('#engineState').textContent='Engine unavailable';toast('Background engine unavailable','error')}}
async function toggleReceiving(){if(busy)return;busy=true;try{state=await api(state?.active?'/api/host/stop':'/api/host/start',{method:'POST'});render();toast(state.active?'Receiving started':'Receiving stopped',state.active?'success':'info')}catch(e){toast(e.message,'error')}finally{busy=false}}
async function launchController(address,name='Windows desktop',quality='balanced',pin=''){const normalized=normalizeTarget(address);if(!normalized){toast('Enter a Local Device ID or remote address','error');return false}try{await api('/api/host/open-controller',{method:'POST',body:JSON.stringify({address:normalized,name,quality,pin:String(pin||'').trim()})});saveRecent(normalized,name,quality);toast('Local controller opened','success');return true}catch(e){toast(e.message,'error');return false}}
function bindGo(){$$('[data-go]').forEach(el=>el.onclick=()=>page(el.dataset.go))}

$$('.nav-item').forEach(b=>b.onclick=()=>page(b.dataset.page));bindGo();
$('#homeReceiveToggle').onclick=toggleReceiving;$('#receiveToggle').onclick=toggleReceiving;
$('#homeConnectBtn').onclick=()=>launchController($('#homeRemoteAddress').value);
$('#launchControllerBtn').onclick=async()=>{const button=$('#launchControllerBtn');button.disabled=true;$('#connectMessage').textContent='Opening a dedicated controller window…';const ok=await launchController($('#connectAddress').value,$('#connectName').value.trim()||'Windows desktop',$('#connectQuality').value,$('#connectPin').value);$('#connectMessage').textContent=ok?'Controller window opened. Enter the remote PIN there.':'';button.disabled=false};
$('#pasteHomeAddress').onclick=async()=>{await pasteInto($('#homeRemoteAddress'));showIdResolution($('#homeRemoteAddress'),$('#homeResolution'))};$('#pasteConnectAddress').onclick=async()=>{await pasteInto($('#connectAddress'));showIdResolution($('#connectAddress'),$('#connectResolution'))};
$('#homeRemoteAddress').addEventListener('input',()=>showIdResolution($('#homeRemoteAddress'),$('#homeResolution')));$('#connectAddress').addEventListener('input',()=>showIdResolution($('#connectAddress'),$('#connectResolution')));
$('#scanConnectQr').onclick=startQrScanner;$('#pastePairLink').onclick=pastePairingLink;$('#clearConnectPin').onclick=()=>{$('#connectPin').value='';$('#connectPin').focus()};$('#closeQrScanner').onclick=stopQrScanner;$('#cancelQrScanner').onclick=stopQrScanner;$('#switchQrCamera').onclick=()=>{qrFacing=qrFacing==='environment'?'user':'environment';startQrScanner()};$('#qrScannerModal').onclick=e=>{if(e.target.id==='qrScannerModal')stopQrScanner()};
$('#clearRecents').onclick=()=>{clearRecents();toast('Recent computers cleared')};
$('#copyPairLink').onclick=async()=>{if(!state?.active||!state?.pairURI)return;try{await navigator.clipboard.writeText(state.pairURI);toast('Pairing link copied','success')}catch{toast('Clipboard access was blocked','error')}};
$('#downloadPairQr').onclick=()=>{if(!state?.active)return;const a=document.createElement('a');a.href=`/api/host/pair-qr.svg?download=1&t=${Date.now()}`;a.download=`Dexk-${state.lanId||'local'}-pairing.svg`;document.body.appendChild(a);a.click();a.remove();toast('QR code saved','success')};
$('#openReceivedFolder').onclick=async()=>{try{await api('/api/host/open-received-folder',{method:'POST'});toast('Received files folder opened','success')}catch(e){toast(e.message,'error')}};
$('#shutdownBtn').onclick=async()=>{if(!confirm("Exit Texiol’s Dexk and close every active session?"))return;try{await api('/api/host/shutdown',{method:'POST'});document.body.innerHTML='<main class="closed-screen"><img class="brand-logo closed-logo" src="/assets/dexk-logo.svg" alt="Dexk"><h1>Dexk engine closed</h1><p>You can close this window.</p></main>'}catch(e){toast(e.message,'error')}};
document.addEventListener('click',async e=>{const alt=e.target.closest('[data-alt-ip]');if(alt){const ip=alt.dataset.altIp;$('#preferredIp').value=ip;await savePreferences(`Using ${ip}`);page('settings');return}const copy=e.target.closest('[data-copy]');if(copy){const el=$('#'+copy.dataset.copy);try{await navigator.clipboard.writeText(el.value);toast('Copied to clipboard','success')}catch{el.select();document.execCommand('copy');toast('Copied to clipboard','success')}}const disconnect=e.target.closest('[data-disconnect]');if(disconnect){try{await api('/api/host/disconnect',{method:'POST',body:JSON.stringify({id:disconnect.dataset.disconnect})});toast('Participant disconnected');refresh()}catch(err){toast(err.message,'error')}}const recent=e.target.closest('[data-recent]');if(recent){const address=recent.dataset.recent;$('#connectAddress').value=address;if(recent.dataset.name)$('#connectName').value=recent.dataset.name;if(recent.dataset.quality)$('#connectQuality').value=recent.dataset.quality;page('connect')}});

const updatePreferenceLabels=()=>{$('#captureWidthValue').textContent=`${$('#captureMaxWidth').value} px`;$('#captureFpsValue').textContent=`${$('#captureFpsSetting').value} FPS`;$('#jpegQualityValue').textContent=`${$('#jpegQuality').value}%`};
['captureMaxWidth','captureFpsSetting','jpegQuality'].forEach(id=>$('#'+id)?.addEventListener('input',updatePreferenceLabels));
$('#preferredIp')?.addEventListener('change',()=>savePreferences('Network adapter preference saved'));
$('#savePerformance')?.addEventListener('click',()=>savePreferences('Capture preferences saved'));
$('#showControlHalo')?.addEventListener('change',()=>savePreferences('Cursor-overlay preference saved'));
$('#saveAppearance')?.addEventListener('click',()=>savePreferences('Appearance applied'));
$('#hostTheme')?.addEventListener('change',()=>applyHostAppearance({theme:$('#hostTheme').value,accent:$('#hostAccent').value}));
$('#hostAccent')?.addEventListener('change',()=>applyHostAppearance({theme:$('#hostTheme').value,accent:$('#hostAccent').value}));

const palette=$('#commandPalette'),commandInput=$('#commandAddress');function openPalette(){palette.classList.remove('hidden');commandInput.value='';setTimeout(()=>commandInput.focus(),30)}function closePalette(){palette.classList.add('hidden')}
$('#commandBtn').onclick=openPalette;palette.onclick=e=>{if(e.target===palette)closePalette()};commandInput.onkeydown=e=>{if(e.key==='Enter'){launchController(commandInput.value);closePalette()}if(e.key==='Escape')closePalette()};
document.addEventListener('keydown',e=>{if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();openPalette()}else if(e.key==='Escape')closePalette()});

renderRecents();refresh();refreshRecentPresence();setInterval(refresh,1200);setInterval(refreshRecentPresence,8000);
