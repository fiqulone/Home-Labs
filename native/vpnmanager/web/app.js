const P={home:'M4 11l8-7 8 7M6 10v10h12V10',devices:'M3 5h13v10H3zM7 19h5M18 9h3v11h-3z',chart:'M4 4v16h16M8 15l3-4 3 2 5-6',clock:'M12 7v5l3 2M12 3a9 9 0 100 18 9 9 0 000-18z',server:'M4 4h16v6H4zM4 14h16v6H4zM8 7h.01M8 17h.01',down:'M12 4v11M7 11l5 5 5-5M5 20h14',trash:'M5 7h14M9 7V4h6v3M7 7l1 13h8l1-13',gear:'M4 7h10M18 7h2M4 17h4M12 17h8M16 5v4M10 15v4',qr:'M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h2v2M20 14v2M14 20h6v-2',power:'M12 3v9M7 6.500a8 8 0 1010 0',plus:'M12 5v14M5 12h14',sync:'M20 11a8 8 0 00-14-4L4 9M4 4v5h5M4 13a8 8 0 0014 4l2-2M20 20v-5h-5'};
const icon=n=>`<svg class="i" viewBox="0 0 24 24" aria-hidden="true"><path d="${P[n]}"/></svg>`;
const MENU=[['ringkasan','Ringkasan','home'],['perangkat','Pengguna','devices'],['pemakaian','Pemakaian','chart'],['riwayat','Riwayat','clock'],['server','Server','server'],['pengaturan','Setelan','gear'],['bantuan','Bantuan','devices']];
const RANGES=[['24h','24 jam'],['7d','7 hari'],['30d','30 hari']];
const $=id=>document.getElementById(id);
const view=$('view'),app=document.querySelector('.app');
let snap=null,range='7d',proto='all',series={},history_=null,notice='',shown='';
const PROTOS=[['all','Semua',''],['wg','WireGuard','wireguard'],['ov','OpenVPN','openvpn']];
const protoKeys=()=>proto==='wg'?['wgDown','wgUp']:proto==='ov'?['ovDown','ovUp']:['down','up'];

const esc=s=>String(s).replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';');
const fmt=b=>{const u=['B','KB','MB','GB','TB'];let i=0;while(b>=1000&&i<4){b/=1000;i++}return b.toLocaleString('id-ID',{maximumFractionDigits:i>2?1:0})+' '+u[i]};
const sum=(a,k)=>a.reduce((x,y)=>x+y[k],0);
const ago=t=>{if(!t)return'Belum pernah';const s=Math.max(0,snap.now-t);return s<60?s+' detik lalu':s<3600?Math.floor(s/60)+' menit lalu':s<86400?Math.floor(s/3600)+' jam lalu':Math.floor(s/86400)+' hari lalu'};
const menu=()=>snap&&!snap.admin?[['ringkasan','Ringkasan','home'],['perangkat','Perangkat saya','devices'],['config','QR dan config','qr'],['data','Penggunaan data','chart'],['keamanan','Keamanan akun','gear'],['bantuan','Bantuan','devices']]:MENU;
const current=()=>menu().some(m=>m[0]===location.hash.slice(1))?location.hash.slice(1):'ringkasan';
const amountFields=(pre='')=>`<label class="amount">Jumlah kuota<input type="number" name="${pre}quota" min="0" step="any" placeholder="10"></label><label class="unit amount">Satuan<select name="${pre}unit"><option>MB</option><option selected>GB</option><option>TB</option></select></label>`;
const choice=(name,label,list)=>`<label class="kind">${label}<select name="${name}">${list.map(([v,l])=>`<option value="${v}">${l}</option>`).join('')}</select></label>`;
const usageOf=(used,quota)=>quota?`${fmt(used)} dari ${fmt(quota)}`:`${fmt(used)}, unlimited`;
const barOf=(used,quota)=>quota?`<span class="meter"><i style="width:${Math.min(100,used/quota*100)}%"></i></span>`:'';
const usage=p=>usageOf(p.used,p.quota);
const bar=p=>barOf(p.used,p.quota);
const quotaLines=p=>`<span class="sub">WireGuard: ${usage(p)}</span>${bar(p)}`+((p.ovpn||p.ovQuota)?`<span class="sub">OpenVPN: ${usageOf(p.ovUsed,p.ovQuota)}</span>${barOf(p.ovUsed,p.ovQuota)}`:'');
const conf=p=>'/api/peers/conf?key='+encodeURIComponent(p.key);

async function api(url,body){
const r=await fetch(url,body?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:undefined);
if(r.status===401){location.href='/login';throw new Error('401')}
const d=await r.json();
if(!r.ok)throw new Error(d.error);
return d;
}

function morph(from,to){
const a=[...from.childNodes],b=[...to.childNodes];
b.forEach((n,i)=>{
const o=a[i];
if(!o){from.appendChild(n);return}
if(o.nodeType!==n.nodeType||o.nodeName!==n.nodeName){o.replaceWith(n);return}
if(o.nodeType===3){if(o.data!==n.data)o.data=n.data;return}
for(const x of [...o.attributes])if(!n.hasAttribute(x.name))o.removeAttribute(x.name);
for(const x of [...n.attributes])if(o.getAttribute(x.name)!==x.value)o.setAttribute(x.name,x.value);
if(!o.hasAttribute('data-keep'))morph(o,n);
});
a.slice(b.length).forEach(n=>n.remove());
}
function patch(el,html){const t=el.cloneNode(false);t.innerHTML=html;morph(el,t)}

const skeleton=()=>`<div class="sk4">${'<div class="sk" style="height:96px"></div>'.repeat(4)}</div><div class="sk" style="height:320px"></div><div class="sk" style="height:200px"></div>`;
const stats=l=>`<section class="stats">${l.map(([a,v])=>`<div><span>${a}</span><b>${v}</b></div>`).join('')}</section>`;
function traffic(){
const s=series[range];
if(!s)return'<div class="sk" style="height:380px"></div>';
const[dk,uk]=protoKeys(),d=sum(s,dk),u=sum(s,uk),label=RANGES.find(r=>r[0]===range)[1],pname=PROTOS.find(p=>p[0]===proto)[1],legacy=sum(s,'legacyDown')+sum(s,'legacyUp');
const protoTabs=`<div class="proto-tabs" role="group" aria-label="Pilih protokol">${PROTOS.map(([k,l,img])=>`<button type="button" class="${k}" data-proto="${k}" aria-pressed="${k===proto}">${img?logo(img,''):''}<span>${l}</span></button>`).join('')}</div>`;
const wgT=sum(s,'wgDown')+sum(s,'wgUp'),ovT=sum(s,'ovDown')+sum(s,'ovUp'),rowMax=Math.max(1,wgT,ovT,legacy);
const row=(k,img,name,val)=>`<div class="proto-row ${k}${proto!=='all'&&proto!==k?' dim':''}"><span class="proto-name">${img?logo(img,''):''}${name}</span><span class="proto-val">${fmt(val)}</span><span class="proto-bar"><i style="width:${val?Math.max(2,val/rowMax*100):0}%"></i></span></div>`;
const rows=row('wg','wireguard','WireGuard',wgT)+row('ov','openvpn','OpenVPN',ovT)+(legacy?row('legacy','','Data lama',legacy):'');
return `<section class="traffic"><div class="head"><h2>Trafik</h2><div class="tabs">${RANGES.map(([k,l])=>`<button type="button" data-range="${k}" aria-pressed="${k===range}">${l}</button>`).join('')}</div></div>${protoTabs}<div class="traffic-total"><small>Total ${pname} ${label}</small><b>${fmt(d+u)}</b></div><div class="proto-rows">${rows}</div><div class="traffic-du"><span><i class="du-down">↓</i>Unduh <b>${fmt(d)}</b></span><span><i class="du-up">↑</i>Unggah <b>${fmt(u)}</b></span></div><div class="chart" id="chart" data-keep></div>${legacy?`<p class="traffic-note">Data lama sebelum pemisahan protokol (${fmt(legacy)}) hanya dihitung di pilihan Semua.</p>`:''}</section>`;
}
function draw(){
const box=$('chart'),s=series[range];if(!box||!s)return;
const w=box.clientWidth,h=w<600?150:180,t=8,b=24,n=s.length;
const[dk,uk]=protoKeys(),max=Math.max(1,...s.map(x=>Math.max(x[dk],x[uk]))),mid=t+(h-t-b)/2,half=(h-t-b)/2-4,slot=w/n,bw=Math.min(22,slot*.46);
const len=v=>v?Math.max(2,half*v/max):0,every=Math.ceil(n/(w<500?6:12));
const single={wg:['#E5484D','#FF9D94'],ov:['#F28C28','#FFC98A']}[proto];
const stack=(x,base,dir,parts)=>{
const total=parts.reduce((a,p)=>a+p[0],0),H=len(total);let off=0,out='';
parts.forEach(([v,c])=>{if(!v)return;const sh=Math.max(1.5,H*v/total),y=dir<0?base-off-sh:base+off;out+=`<rect x="${x-bw/2}" y="${y}" width="${bw}" height="${sh}" rx="${Math.min(4,bw/2)}" fill="${c}"></rect>`;off+=sh});
return out};
let g=`<defs><linearGradient id="legacyDownGrad" x1="0" x2="1"><stop offset="0" stop-color="#E5484D"/><stop offset="1" stop-color="#F28C28"/></linearGradient><linearGradient id="legacyUpGrad" x1="0" x2="1"><stop offset="0" stop-color="#FF9D94"/><stop offset="1" stop-color="#FFC98A"/></linearGradient></defs><line x1="0" x2="${w}" y1="${mid}" y2="${mid}" stroke="#4A4180"></line>`;
s.forEach((p,i)=>{
const x=slot*(i+.5);
const tip=proto==='all'?`${p.label}: unduh ${fmt(p.down)} (WireGuard ${fmt(p.wgDown)}, OpenVPN ${fmt(p.ovDown)}${p.legacyDown?`, data lama ${fmt(p.legacyDown)}`:''}), unggah ${fmt(p.up)} (WireGuard ${fmt(p.wgUp)}, OpenVPN ${fmt(p.ovUp)}${p.legacyUp?`, data lama ${fmt(p.legacyUp)}`:''})`:`${p.label}: unduh ${fmt(p[dk])}, unggah ${fmt(p[uk])}`;
const bars=proto==='all'
?stack(x,mid-3,-1,[[p.wgDown,'#E5484D'],[p.ovDown,'#F28C28'],[p.legacyDown,'url(#legacyDownGrad)']])+stack(x,mid+3,1,[[p.wgUp,'#FF9D94'],[p.ovUp,'#FFC98A'],[p.legacyUp,'url(#legacyUpGrad)']])
:`<rect x="${x-bw/2}" y="${mid-3-len(p[dk])}" width="${bw}" height="${len(p[dk])}" rx="5" fill="${single[0]}"></rect><rect x="${x-bw/2}" y="${mid+3}" width="${bw}" height="${len(p[uk])}" rx="5" fill="${single[1]}"></rect>`;
g+=`<g><title>${tip}</title><rect x="${x-slot/2}" y="${t}" width="${slot}" height="${h-t-b}" fill="transparent"></rect>${bars}</g>`;
g+=`<text x="${x}" y="${h-6}" text-anchor="middle">${i%every===0?p.label:''}</text>`;
});
patch(box,`<svg viewBox="0 0 ${w} ${h}" height="${h}" role="img" aria-label="Grafik unduh dan unggah">${g}</svg>`);
}
const stateOf=p=>p.disabled?['off','Nonaktif','off']:(p.over&&(!p.ovpn||p.ovOver))?['over','Ditangguhkan','over']:p.over?['warn','Kuota WG habis',p.online?'on':'idle']:(p.ovpn&&p.ovOver)?['warn','Kuota OV habis',p.online?'on':'idle']:p.online?['on','Online','on']:['idle','Offline','idle'];
function mascot(p){
const k=stateOf(p)[2];
const face={on:'<circle cx="18" cy="24" r="2.6"/><circle cx="30" cy="24" r="2.6"/><path d="M18 31q6 5 12 0" class="l"/>',idle:'<path d="M15 24q3 3 6 0M27 24q3 3 6 0M21 33h6" class="l"/>',over:'<path d="M15 21l6 6M21 21l-6 6M27 21l6 6M33 21l-6 6M18 34q6-5 12 0" class="l"/>',off:'<path d="M15 24h6M27 24h6M19 33h10" class="l"/>'}[k];
return `<svg class="bot ${k}" viewBox="0 0 48 48" aria-hidden="true"><path d="M24 4v7" class="l"/><circle cx="24" cy="4" r="3" class="tip"/><rect x="5" y="11" width="38" height="32" rx="12" class="head-shape"/>${face}</svg>`;
}
const logo=(n,l)=>`<img class="proto" src="/${n}.svg" alt="${l}" title="${l}">`;
const logos=p=>`<span class="proto-badge">${logo('wireguard','')}WireGuard</span>`+(p.ovpn?`<span class="proto-badge">${logo('openvpn','')}OpenVPN</span>`:'');
const dlChip=(href,proto,name,ext,who)=>`<a class="dl ${proto}" href="${href}" download title="Unduh ${name} (${ext})" aria-label="Unduh ${name} (${ext}) ${esc(who)}">${logo(proto,'')}<span>${name} (${ext})</span><span class="dl-ic">${icon('down')}</span></a>`;
const dlWg=p=>dlChip(conf(p),'wireguard','WireGuard','.conf',p.name);
const dlOv=p=>dlChip('/api/ovpn?key='+encodeURIComponent(p.key),'openvpn','OpenVPN','.ovpn',p.name);
const dlCard=(href,proto,name,ext,who)=>`<a class="dlcard ${proto}" href="${href}" download aria-label="Unduh ${name} (${ext}) ${esc(who)}"><span class="dl-logo">${logo(proto,'')}</span><span class="dl-text"><strong>Unduh ${name}</strong><small>File konfigurasi ${ext}</small></span><span class="dl-ic">${icon('down')}</span></a>`;
const ovpnLink=p=>dlCard('/api/ovpn?key='+encodeURIComponent(p.key),'openvpn','OpenVPN','.ovpn',p.name);
const wgLink=p=>dlCard(conf(p),'wireguard','WireGuard','.conf',p.name);
function users(actions){
if(!snap.peers.length)return'<p class="empty">Belum ada user. Tekan Tambah user untuk membuat akun pertama.</p>';
return snap.peers.map(p=>{const[k,label]=stateOf(p);return `<div class="user">${mascot(p)}<div class="who"><div class="name"><strong>${esc(p.name)}</strong><span class="pill ${k}">${label}</span>${logos(p)}</div><span class="sub">${esc(p.ip)}</span>${quotaLines(p)}<span class="sub">${p.online?`↓ ${fmt(p.downRate)}/s · ↑ ${fmt(p.upRate)}/s`:'Terakhir aktif: '+ago(p.handshake).toLowerCase()}</span></div><div class="acts">${p.hasConf?dlWg(p):''}${p.ovpn?dlOv(p):''}${actions&&p.user?`<button type="button" class="dl ghost" data-ovpn="${esc(p.key)}" title="${p.ovpn?'Cabut':'Tambah'} OpenVPN" aria-label="${p.ovpn?'Cabut':'Tambah'} OpenVPN ${esc(p.name)}">${p.ovpn?'Cabut OpenVPN':'+ OpenVPN'}</button>`:''}${actions?`${p.hasConf?`<button type="button" class="ib" data-qr="${esc(p.key)}" aria-label="QR ${esc(p.name)}" title="QR">${icon('qr')}</button>`:''}<button type="button" class="ib" data-edit="${esc(p.key)}" aria-label="Atur ${esc(p.name)}" title="Atur kuota">${icon('gear')}</button><button type="button" class="ib danger" data-toggle="${esc(p.key)}" aria-label="${p.disabled?'Aktifkan':'Nonaktifkan'} ${esc(p.name)}" title="${p.disabled?'Aktifkan':'Nonaktifkan'}">${icon('power')}</button>`:''}</div></div>`}).join('');
}
const note=()=>`<p class="note" role="status">${esc(notice)}</p>`;
const qrTag=key=>`<img class="qr" alt="QR konfigurasi WireGuard" src="/api/peers/qr?key=${encodeURIComponent(key)}">`;
function openModal(title,body){
$('modal-title').textContent=title;
$('modal-body').innerHTML=body+'<p class="error" id="modal-error" role="alert"></p>';
if(!$('modal').open)$('modal').showModal();
amounts($('modal-body').querySelector('form'));
}
const addForm=()=>`<form id="add" autocomplete="off"><label>Nama pengguna<input type="text" name="user" required minlength="3" maxlength="15" pattern="[a-zA-Z0-9_\\-]+" autocapitalize="none"></label><label>Password<input type="password" name="pass" required minlength="10" autocomplete="new-password"></label>${choice('type','Kuota WireGuard',[['limited','Dibatasi'],['unlimited','Unlimited']])}<div class="pair">${amountFields()}</div>${choice('ovType','Kuota OpenVPN',[['limited','Dibatasi'],['unlimited','Unlimited']])}<div class="pair">${amountFields('ov')}</div><label class="check"><input type="checkbox" name="full" checked>Semua internet lewat VPN</label><button class="btn">${icon('plus')}Buat akun</button></form>`;
function editForm(p){
const modes=q=>q?[['add','Tambah kuota'],['set','Atur total baru'],['unlimited','Jadikan unlimited'],['keep','Tidak diubah']]:[['keep','Tetap unlimited'],['set','Batasi kuota']];
return `<form id="edit" autocomplete="off" data-key="${esc(p.key)}"><p class="sub">WireGuard: ${usage(p)}</p>${choice('mode','Kuota WireGuard',modes(p.quota))}<div class="pair">${amountFields()}</div><label class="check"><input type="checkbox" name="clear">Reset pemakaian WireGuard ke 0</label><p class="sub">OpenVPN: ${usageOf(p.ovUsed,p.ovQuota)}</p>${choice('ovMode','Kuota OpenVPN',modes(p.ovQuota))}<div class="pair">${amountFields('ov')}</div><label class="check"><input type="checkbox" name="ovClear">Reset pemakaian OpenVPN ke 0</label>${p.user?'<label>Password baru<input type="password" name="pass" minlength="10" autocomplete="new-password" placeholder="Biarkan kosong"></label>':''}<button class="btn">Simpan</button>${p.deletable?`<button type="button" class="link" data-delete="${esc(p.key)}">Hapus akun</button>`:''}</form>`;
}
const allStats=()=>stats([['Total semua pemakaian',fmt(snap.allDown+snap.allUp)],['Total unduh',fmt(snap.allDown)],['Total unggah',fmt(snap.allUp)],['Pengguna online',snap.peers.filter(p=>p.online).length+' dari '+snap.peers.length]]);
function account(){
const p=snap.peers.find(x=>x.user);if(!p)return skeleton();
return stats([['Status VPN',stateOf(p)[1]],['Perangkat online',snap.peers.filter(x=>x.online).length+' dari '+snap.peers.length],['Data turun',fmt(snap.allDown)],['Data naik',fmt(snap.allUp)]])+`<section class="panel"><div class="head"><h2>${esc(p.name)}</h2><span class="sub">Terakhir online: ${p.online?'sekarang':ago(p.handshake)}</span></div><div class="meta"><span class="sub">IP VPN ${esc(p.ip)}</span>${quotaLines(p)}</div>${p.hasConf||p.ovpn?`<div class="dlrow">${p.hasConf?wgLink(p):''}${p.ovpn?ovpnLink(p):''}</div>`:''}</section>`;
}
const card=(t,h)=>`<section class="panel"><div class="head"><h2>${t}</h2></div>${h}</section>`;
const act=(a,p,l,i,c='')=>`<button type="button" class="ib ${c}" data-dev="${a}" data-key="${esc(p.key)}" aria-label="${l} ${esc(p.name)}" title="${l}">${icon(i)}</button>`;
const nameForm=(a,p)=>`<form id="dev" data-act="${a}" data-key="${p?esc(p.key):''}"><label>Nama perangkat<input type="text" name="name" required minlength="2" maxlength="30" value="${p?esc(p.name):''}"></label><button class="btn">Simpan</button></form>`;
function devices(){
return `<section class="panel"><div class="head"><h2>${snap.peers.length} dari 3 perangkat</h2><button type="button" class="btn" data-dev="add">${icon('plus')}Tambah perangkat</button></div>${notice?note():''}${snap.peers.map(p=>{const[k,l]=stateOf(p);return `<div class="user">${mascot(p)}<div class="who"><div class="name"><strong>${esc(p.name)}</strong><span class="pill ${k}">${l}</span>${logos(p)}</div><span class="sub">${esc(p.ip)} · Terakhir online: ${p.online?'sekarang':ago(p.handshake).toLowerCase()}</span>${quotaLines(p)}</div><div class="acts">${p.hasConf?dlWg(p):''}${p.ovpn?dlOv(p):''}${p.hasConf?`<button type="button" class="ib" data-qr="${esc(p.key)}" title="QR" aria-label="QR ${esc(p.name)}">${icon('qr')}</button>`:''}${act('rename',p,'Ganti nama','gear')}${act('regen',p,'Buat ulang config','sync')}${p.user?'':act('delete',p,'Cabut','trash','danger')}</div></div>`}).join('')}</section>`;
}
async function device(d){
const p=snap.peers.find(x=>x.key===d.key);
if(d.dev==='add'||d.dev==='rename')return openModal(d.dev==='add'?'Tambah perangkat':'Ganti nama',nameForm(d.dev,p));
if(!confirm(d.dev==='regen'?'Buat ulang config '+p.name+'? Config lama langsung putus.':'Cabut '+p.name+'?'))return;
try{await api('/api/devices/'+d.dev,{key:d.key});notice=d.dev==='regen'?'Config baru dibuat. Unduh atau pindai ulang.':'Perangkat dicabut.'}catch(err){notice=err.message}
render();
}
const help=()=>`<div class="helpgrid">
<section class="panel"><div class="head"><h2 class="help-title">${logo('wireguard','')}WireGuard (.conf)</h2></div><ol class="steps"><li>Pasang aplikasi <strong>WireGuard</strong> di HP atau PC.</li><li>Di dashboard buka <strong>QR dan config</strong>, lalu pindai QR atau unduh file <strong>WireGuard (.conf)</strong>.</li><li>Impor file itu ke aplikasi WireGuard, lalu aktifkan tunnel.</li><li>Di PC: buka WireGuard, pilih <strong>Import tunnel(s) from file</strong>, pilih file .conf, lalu <strong>Activate</strong>.</li></ol></section>
<section class="panel"><div class="head"><h2 class="help-title">${logo('openvpn','')}OpenVPN (.ovpn)</h2></div><ol class="steps"><li>Pasang aplikasi <strong>OpenVPN Connect</strong> di HP atau PC.</li><li>Di dashboard buka <strong>QR dan config</strong>, lalu unduh file <strong>OpenVPN (.ovpn)</strong>. Bila tombolnya belum ada, minta admin mengaktifkan OpenVPN.</li><li>Impor file .ovpn ke OpenVPN Connect, lalu sambungkan.</li><li>Di PC: buka OpenVPN Connect, pilih <strong>Upload File</strong>, pilih file .ovpn, lalu <strong>Connect</strong>.</li></ol></section>
</div><section class="panel"><div class="head"><h2>Status dan kuota</h2></div>
<div class="item"><div><strong>Online</strong><div class="sub">Perangkat sedang tersambung.</div></div></div>
<div class="item"><div><strong>Offline</strong><div class="sub">Perangkat belum tersambung atau sudah terputus.</div></div></div>
<div class="item"><div><strong>Kuota WG habis</strong><div class="sub">WireGuard berhenti, OpenVPN tetap bisa dipakai bila kuotanya masih ada.</div></div></div>
<div class="item"><div><strong>Kuota OV habis</strong><div class="sub">OpenVPN berhenti, WireGuard tetap bisa dipakai bila kuotanya masih ada. Setelah kuota OpenVPN ditambah, sambungkan ulang OpenVPN.</div></div></div>
<div class="item"><div><strong>Ditangguhkan</strong><div class="sub">Semua protokol yang aktif kuotanya habis, atau akun dinonaktifkan admin.</div></div></div>
<p class="note">Kuota WireGuard dan OpenVPN terpisah. Pemakaian satu protokol tidak mengurangi kuota protokol lain. Di halaman Penggunaan data, pilih Semua, WireGuard, atau OpenVPN untuk melihat grafik masing-masing.</p></section>`;
const userPages={
perangkat:()=>devices(),
ringkasan:()=>account(),
config:()=>{const p=snap.peers.find(x=>x.user);return !p?skeleton():card('WireGuard',p.hasConf?`${qrTag(p.key)}<div class="dlrow one">${wgLink(p)}</div>`:'<p class="empty">Config tidak tersimpan. Hubungi admin.</p>')+card('OpenVPN',p.ovpn?`<div class="dlrow one">${ovpnLink(p)}</div>`:'<p class="empty">Belum aktif. Minta admin menambahkannya.</p>')},
data:()=>traffic(),
keamanan:()=>card('Ganti password',`<form id="pw"><label>Password lama<input type="password" name="old" required autocomplete="current-password"></label><label>Password baru<input type="password" name="new" required minlength="10" autocomplete="new-password"></label><button class="btn">Simpan</button></form><p class="error" id="pw-error" role="alert"></p>`),
bantuan:()=>help()
};
const pages={
ringkasan:()=>snap.admin?allStats()+traffic()+`<section class="panel"><div class="head"><h2>User</h2></div>${users(false)}</section>`:account(),
perangkat:()=>`<section class="panel"><div class="head"><h2>${snap.peers.length} user</h2><button type="button" class="btn" data-new>${icon('plus')}Tambah user</button></div>${notice?note():''}${users(true)}</section>`,
pemakaian:()=>allStats()+traffic()+`<section class="panel"><div class="head"><h2>Kuota server bulan ini</h2><span class="sub">${fmt(snap.month)} dari ${snap.quota} GB</span></div><div class="meter"><i style="width:${Math.min(100,snap.month/(snap.quota*1e7))}%"></i></div></section>`,
riwayat:()=>!history_?'<div class="sk" style="height:260px"></div>':`<section class="panel">${history_.length?history_.map(e=>`<div class="item"><div><strong>${esc(e.name)}</strong><div class="sub">${e.kind}</div></div><span class="sub">${new Date(e.at*1000).toLocaleString('id-ID',{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'})}</span></div>`).join(''):'<p class="empty">Belum ada riwayat. Catatan muncul saat perangkat tersambung atau terputus.</p>'}</section>`,
server:()=>{const s=snap.system;return stats([['CPU',Math.round(s.cpu)+'%'],['RAM',fmt(s.memUsed)+' / '+fmt(s.memTotal)],['Disk',fmt(s.diskUsed)+' / '+fmt(s.diskTotal)],['Uptime',Math.floor(s.uptime/86400)+' hari '+Math.floor(s.uptime%86400/3600)+' jam']])+`<section class="panel">${[['Antarmuka',snap.iface],['Alamat VPN',snap.addr],['Port UDP',snap.port]].map(([a,v])=>`<div class="item"><span class="sub">${a}</span><strong>${esc(v)}</strong></div>`).join('')}</section>`},
bantuan:()=>help(),
pengaturan:()=>`<section class="panel"><form id="set"><label>Kuota bulanan (GB)<input type="number" id="kuota" min="1" required></label><button class="btn">Simpan</button></form>${note()}</section>`
};

function render(){
const c=current(),fresh=snap&&shown!==c;
patch($('side'),menu().map(([id,l,ic])=>`<a href="#${id}" ${id===c?'aria-current="page"':''}>${icon(ic)}<span>${l}</span></a>`).join(''));
$('title').textContent=menu().find(m=>m[0]===c)[1];
if(!snap){patch(view,skeleton());return}
const set=snap.admin?pages:userPages;
if(fresh){view.innerHTML=set[c]();shown=c;view.classList.remove('enter');void view.offsetWidth;view.classList.add('enter');if(c==='pengaturan')$('kuota').value=snap.quota}
else patch(view,set[c]());
draw();
}
function status(on,text,sub){$('dot').className=on?'dot':'dot off';$('state').textContent=text;$('subtitle').textContent=sub}

async function loadTraffic(){const k=range,d=await api('/api/traffic?range='+k);series[k]=d;render()}
async function loadHistory(){history_=await api('/api/history');render()}
function load(){const c=current();if(snap&&!snap.admin&&c==='riwayat')return;if(c==='ringkasan'||c==='pemakaian'||c==='data')loadTraffic().catch(()=>{});if(c==='riwayat')loadHistory().catch(()=>{})}

let stream,heard=Date.now();
function connect(){
if(stream)stream.close();
heard=Date.now();
stream=new EventSource('/api/stream');
stream.onmessage=e=>{heard=Date.now();snap=JSON.parse(e.data);status(snap.active,snap.active?'Server Online':'Server Offline','Diperbarui '+new Date(snap.now*1000).toLocaleTimeString('id-ID'));render()};
stream.onerror=()=>status(false,'Menyambung ulang','Mencoba menyambung lagi…');
}
function resume(){if(document.hidden)return;connect();load()}
setInterval(()=>{
if(document.hidden||Date.now()-heard<5000)return;
status(false,'Menyambung ulang','Mencoba menyambung lagi…');
api('/api/traffic?range=7d').catch(()=>{});
connect();
},1000);
setInterval(()=>{if(!document.hidden)load()},2000);
document.addEventListener('visibilitychange',resume);
addEventListener('online',resume);
addEventListener('pageshow',e=>{if(e.persisted)resume()});
connect();
const drawer=open=>{app.classList.toggle('open',open);$('menu').setAttribute('aria-expanded',open)};
$('menu').addEventListener('click',()=>drawer(true));
$('scrim').addEventListener('click',()=>drawer(false));
$('side').addEventListener('click',e=>{if(e.target.closest('a'))drawer(false)});
$('logout').addEventListener('click',async()=>{await api('/api/logout',{});location.href='/login'});
addEventListener('keydown',e=>{if(e.key==='Escape')drawer(false)});
function amounts(form){
if(!form)return;
form.querySelectorAll('.kind select').forEach(kind=>{
const off=['unlimited','keep'].includes(kind.value);
const pair=kind.closest('.kind').nextElementSibling;
if(pair)pair.querySelectorAll('.amount').forEach(l=>{l.hidden=off});
});
}
$('modal').addEventListener('change',e=>{if(e.target.closest('.kind'))amounts(e.target.form)});
async function onClick(e){
const t=e.target.closest('button');if(!t)return;
const d=t.dataset;
if(d.dev)return device(d);
if(d.range){range=d.range;render();loadTraffic().catch(()=>{})}
if(d.proto){proto=d.proto;render()}
if('close' in d)$('modal').close();
if('new' in d)openModal('User baru',addForm());
const find=key=>snap.peers.find(x=>x.key===key);
if(d.qr)openModal('QR '+find(d.qr).name,qrTag(d.qr));
if(d.edit){const p=find(d.edit);openModal('Atur '+p.name,editForm(p))}
if(d.ovpn){const p=find(d.ovpn);if(p.ovpn&&!confirm('Cabut OpenVPN '+p.name+'?'))return;
try{await api('/api/peers/ovpn',{key:p.key,on:!p.ovpn});notice='OpenVPN '+p.name+(p.ovpn?' dicabut.':' ditambahkan.')}catch(err){notice=err.message}
return render()}
const key=d.toggle||d.delete;
if(!key)return;
const p=find(key);
if(d.delete&&!confirm('Hapus akun '+p.name+'?'))return;
if(d.toggle&&!p.disabled&&!confirm('Nonaktifkan '+p.name+'?'))return;
try{
await api('/api/peers/'+(d.delete?'delete':'toggle'),{key});
notice=p.name+(d.delete?' dihapus.':p.disabled?' diaktifkan.':' dinonaktifkan.');
if(d.delete)$('modal').close();
}catch(err){
if(d.delete)$('modal-error').textContent=err.message;else notice=err.message;
}
render();
}
view.addEventListener('click',onClick);
$('modal').addEventListener('click',e=>{if(e.target===$('modal'))$('modal').close();else onClick(e)});
async function onSubmit(e){
e.preventDefault();
const form=e.target,f=new FormData(form),button=form.querySelector('.btn');
button.disabled=true;
try{
if(form.id==='dev'){
await api('/api/devices/'+form.dataset.act,{key:form.dataset.key,name:f.get('name').trim()});notice='Perubahan disimpan.';$('modal').close();
}else if(form.id==='pw'){
await api('/api/password',{old:f.get('old'),new:f.get('new')});location.href='/login';
}else if(form.id==='add'){
const user=f.get('user').trim(),r=await api('/api/peers',{user,pass:f.get('pass'),type:f.get('type'),quota:+f.get('quota'),unit:f.get('unit'),ovType:f.get('ovType'),ovQuota:+f.get('ovquota'),ovUnit:f.get('ovunit'),full:f.has('full')});
openModal('Akun '+user+' siap',qrTag(r.key)+`<div class="dlrow one">${wgLink({key:r.key,name:user})}</div>`);
}else if(form.id==='edit'){
await api('/api/peers/edit',{key:form.dataset.key,pass:f.get('pass')||'',mode:f.get('mode'),quota:+f.get('quota'),unit:f.get('unit'),reset:f.has('clear'),ovMode:f.get('ovMode'),ovQuota:+f.get('ovquota'),ovUnit:f.get('ovunit'),ovReset:f.has('ovClear')});
notice='Perubahan disimpan.';$('modal').close();
}else{
const quota=+$('kuota').value;await api('/api/settings',{quota});snap.quota=quota;notice='Kuota disimpan.';
}
}catch(err){
if(form.id==='pw')$('pw-error').textContent=err.message;
else if(form.id==='set')notice=err.message;else $('modal-error').textContent=err.message;
}
button.disabled=false;
render();
}
view.addEventListener('submit',onSubmit);
$('modal').addEventListener('submit',onSubmit);
addEventListener('hashchange',()=>{notice='';$('modal').close();render();load();scrollTo(0,0)});
addEventListener('resize',draw);
render();
load();
