const $ = (s) => document.querySelector(s);
const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;'
}[c]));
const mob = () => matchMedia('(max-width:759px)').matches;

let nid = 0;
let P = [];
let cur;
const ui = {
    hide: false,
    focus: null,
    tab: 'chat',
    edit: false,
    drawer: false,
    o: { chat: false, res: false },
    sec: 'chat'
};

const mk = (n) => ({
    id: ++nid,
    name: n,
    msgs: [],
    draft: null,
    code: null,
    ver: [],
    log: [],
    pv: 'ready',
    err: null,
    busy: false,
    applying: false,
    fresh: true,
    key: 0
});

const GUARD = '<script>onerror=(m,s,l)=>parent.postMessage({wj:1,m:String(m),l},"*")<\\/script>';

function tpl(k, t) {
    t = esc(t);
    const s = '<style>body{font:16px system-ui;margin:0;padding:24px;color:#17171a}input,button{font:inherit;padding:8px 10px;margin:4px 0}button{background:#17171a;color:#fff;border:0;border-radius:8px}.c{max-width:420px;margin:auto}li{padding:6px 0;border-bottom:1px solid #eee}</style>';
    return s + ({
        Kalkulator: `<div class=c><h2>${t}</h2><input id=a type=number placeholder="Angka pertama"><br><input id=b type=number placeholder="Angka kedua"><br><button onclick="r.textContent='Hasil: '+(+a.value + +b.value)">Hitung</button><p id=r></p></div>`,
        Tracker: `<div class=c><h2>${t}</h2><input id=i placeholder="Tambah item"> <button onclick="if(i.value){var e=document.createElement('li');e.textContent=i.value;l.appendChild(e);i.value=''}">Tambah</button><ul id=l></ul></div>`,
        Website: `<div class=c><h1>${t}</h1><p>Halaman sederhana dari permintaanmu.</p><button>Mulai</button></div>`
    })[k];
}

const tC = (p) => p.ct || 'Chat tentang ' + p.name;
const tR = (p) => p.rt || 'Tool untuk ' + p.name;

const p1 = mk('Karya baru');
const p2 = mk('Kalkulator tagihan');
p2.fresh = false;
p2.code = tpl('Kalkulator', 'Kalkulator tagihan');
p2.msgs = [
    { r: 'u', t: 'Buat kalkulator tagihan' },
    { r: 'a', t: 'Kalkulator sudah diterapkan.' }
];
p2.ver = [{ n: 1, time: '14 Des 2026, 09.10', sum: 'Buat kalkulator tagihan' }];
p2.log = ['[sistem] Versi 1 diterapkan'];
P = [p1, p2];
cur = p1;

const lg = (p, t) => p.log.push('[' + new Date().toLocaleTimeString('id-ID') + '] ' + t);

/* notifikasi */
function toast(t) {
    const d = document.createElement('div');
    d.className = 't';
    d.setAttribute('role', 'status');
    d.textContent = t;
    $('#nt').append(d);
    setTimeout(() => d.remove(), 3200);
}

function inline(k, t, retry) {
    const o = document.querySelector('[data-k="' + k + '"]');
    if (o) o.remove();
    const d = document.createElement('div');
    d.className = 'in';
    d.dataset.k = k;
    d.setAttribute('role', 'alert');
    d.innerHTML = '<span>⚠ ' + esc(t) + '</span>' + (retry ? '<button class="btn" data-r>Retry</button>' : '') + '<button class="ib" aria-label="Tutup" data-x>✕</button>';
    d.onclick = (e) => {
        if (e.target.dataset.r !== undefined) {
            d.remove();
            retry();
        }
        if (e.target.dataset.x !== undefined) d.remove();
    };
    $('#nt').append(d);
}

let modalOpener = null;
let popTrigger = null;

function modal(t, body, btns) {
    modalOpener = $('#pop').contains(document.activeElement) ? popTrigger : document.activeElement;
    $('#mt').textContent = t;
    $('#mb').innerHTML = body;
    const f = $('#mf');
    f.innerHTML = '';
    btns.forEach((b) => {
        const e = document.createElement('button');
        e.className = 'btn ' + (b.c || '');
        e.textContent = b.t;
        e.onclick = () => {
            if (!b.f || b.f() !== false) closeM();
        };
        f.append(e);
    });
    $('#md').hidden = false;
    (($('#mb input') || f.lastChild) || { focus() {} }).focus();
}

const closeM = () => {
    if ($('#md').hidden) return;
    $('#md').hidden = true;
    if (modalOpener && modalOpener.isConnected) modalOpener.focus();
    modalOpener = null;
};
$('#md').onclick = (e) => {
    if (e.target.id === 'md') closeM();
};
addEventListener('keydown', (e) => {
    if (e.key === 'Tab' && !$('#md').hidden) {
        const items = [...$('#md').querySelectorAll('button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])')].filter((el) => !el.disabled && el.offsetParent !== null);
        if (items.length) {
            const first = items[0];
            const last = items[items.length - 1];
            if (e.shiftKey && (document.activeElement === first || !$('#md').contains(document.activeElement))) {
                e.preventDefault();
                last.focus();
            } else if (!e.shiftKey && (document.activeElement === last || !$('#md').contains(document.activeElement))) {
                e.preventDefault();
                first.focus();
            }
        }
    }
    if (e.key === 'Escape') {
        closeM();
        $('#pop').hidden = true;
        $('#sp').hidden = true;
    }
});

function pop(el, items) {
    popTrigger = el;
    const r = el.getBoundingClientRect();
    const o = $('#pop');
    o.innerHTML = '';
    items.forEach((i) => {
        const b = document.createElement('button');
        b.className = 'mi';
        b.textContent = i.t;
        b.onclick = () => {
            i.f();
            o.hidden = true;
        };
        o.append(b);
    });
    o.hidden = false;
    o.style.top = r.bottom + 4 + 'px';
    o.style.left = Math.max(8, Math.min(r.right - 170, innerWidth - 178)) + 'px';
}

document.addEventListener('click', (e) => {
    if (!e.target.closest('#pop,[data-menu],#pm')) $('#pop').hidden = true;
}, true);

/* render */
function view() {
    const p = cur;
    const ws = $('#ws');
    ws.className = [
        p.code ? 'has-pv' : '',
        ui.hide ? 'pv-hide' : '',
        ui.focus ? 'f-' + ui.focus : '',
        !ui.focus && mob() ? 't-' + ui.tab : ''
    ].join(' ');
    $('#app').classList.toggle('fo', !!ui.focus);
    $('#fx').hidden = !ui.focus;
    $('#vh').hidden = false;
    document.querySelectorAll('#tabs button').forEach((b) => {
        const on = b.dataset.t === ui.tab;
        b.classList.toggle('on', on);
        b.setAttribute('aria-selected', on);
    });
    $('#pname').textContent = ui.sec === 'res' ? tR(p) : tC(p);

    const row = (x, s, t) => `<div class="pi ch ${x === p && ui.sec === s ? 'on' : ''}" data-id="${x.id}" data-s="${s}"><button class="pn" data-open>${esc(t)}</button><button class="ib" data-menu aria-label="Menu ${esc(t)}">⋯</button></div>`;
    const sec = (s, t, items) => `<button class="sh" data-sec="${s}" aria-expanded="${ui.o[s]}"><span class="ar">▸</span>${t}</button>` + (ui.o[s] ? (items || '<div class="em">Belum ada hasil.</div>') : '');

    $('#plist').innerHTML = sec('chat', 'Chat', P.map((x) => row(x, 'chat', tC(x))).join('')) + sec('res', 'Hasil', P.filter((x) => x.code).map((x) => row(x, 'res', tR(x))).join(''));

    const box = $('#msgs');
    box.innerHTML = (!p.msgs.length && !p.busy ? '<div class="empty"><b>Apa yang ingin kamu buat?</b><span>Jelaskan kebutuhanmu. AI akan memilih bentuk yang paling sesuai.</span></div>' : '') +
        p.msgs.map((m) => `<div class="m ${m.r}">${esc(m.t)}</div>`).join('') +
        (p.busy ? '<div class="m a ld"><i></i><i></i><i></i><span>AI sedang memproses</span><button class="btn" id="stop">Stop</button></div>' : '');
    box.scrollTop = box.scrollHeight;

    $('#dobar').hidden = !(p.draft && !p.busy);
    $('#do').disabled = p.applying;
    $('#do').textContent = p.applying ? 'Menerapkan...' : 'Lakukan';
    $('#send').disabled = p.busy;

    const fr = $('#fr');
    const k = p.id + '-' + p.key;
    if (fr.dataset.k !== k) {
        fr.dataset.k = k;
        ui.edit = false;
        fr.srcdoc = p.code ? GUARD + p.code : '';
    }

    $('#ld').hidden = p.pv !== 'loading';
    $('#er').hidden = p.pv !== 'error';
    if (p.err) $('#er').innerHTML = `<div><b>⚠ Preview gagal dimuat</b><p>${esc(p.err.msg)}</p><code>${esc(p.err.code)}</code></div>`;
    $('#term').textContent = p.log.join('\n') || 'Belum ada log.';
    $('#term').scrollTop = 1e6;
    $('#edit').textContent = ui.edit ? 'Selesai' : 'Edit';
    $('#psave').disabled = !ui.edit;
    $('#edit').disabled = p.pv !== 'ready';
}

function setSave(t) {
    const s = $('#sv');
    s.textContent = t;
    s.className = t.startsWith('Failed') ? 'bad' : '';
}

let st;
function autosave() {
    setSave('Saving...');
    clearTimeout(st);
    st = setTimeout(() => setSave(navigator.onLine ? 'Saved' : 'Failed, error: tidak ada koneksi'), 600);
}

addEventListener('offline', () => {
    inline('net', 'Koneksi terputus.', autosave);
    setSave('Failed, error: tidak ada koneksi');
});
addEventListener('online', () => {
    document.querySelector('[data-k=net]')?.remove();
    toast('Koneksi kembali');
    autosave();
});

/* chat & AI tiruan */
function reply(p, v) {
    if (/\?\s*$|^(apa|kenapa|bagaimana|apakah|jelaskan)\b/i.test(v)) return {
        r: 'a',
        t: 'Itu pertanyaan, jadi saya hanya menjawab tanpa mengubah karya. Jika ingin saya membuat atau mengubah sesuatu, jelaskan hasil yang diinginkan.'
    };
    const k = /kalkulator|hitung/i.test(v) ? 'Kalkulator' : /tracker|catat|lacak/i.test(v) ? 'Tracker' : 'Website';
    let h = tpl(k, p.name);
    if (/bug/i.test(v)) h += '<script>undefinedFunction()<\\/script>';
    p.draft = { html: h, prompt: v, fail: /error/i.test(v) };
    return {
        r: 'a',
        t: `Saya pilih ${k === 'Website' ? 'website sederhana' : k.toLowerCase()} untuk kebutuhan ini. Alternatifnya, bisa dibuat sebagai dashboard ringkas.\n\nHasil ini masih draft. Tekan Lakukan untuk menerapkannya.\n\nSaya juga punya ide menambahkan ekspor ke tampilan cetak. Mau disimpan sebagai catatan, dikerjakan, atau diabaikan?`
    };
}

function send() {
    const p = cur;
    const v = $('#in').value.trim();
    if (!v || p.busy) return;
    $('#in').value = '';
    if (p.fresh) {
        p.name = v.slice(0, 28);
        p.fresh = false;
    }
    p.msgs.push({ r: 'u', t: v });
    p.busy = true;
    lg(p, 'Permintaan dikirim ke AI');
    view();
    autosave();
    p.timer = setTimeout(() => {
        p.busy = false;
        p.msgs.push(reply(p, v));
        lg(p, p.draft ? 'Draft dibuat (belum diterapkan)' : 'Jawaban diterima');
        view();
        autosave();
    }, 1400);
}

function stop() {
    const p = cur;
    clearTimeout(p.timer);
    p.busy = false;
    p.msgs.push({ r: 'c', t: 'Proses dihentikan.' });
    lg(p, 'Proses dihentikan pengguna');
    view();
}

function apply() {
    const p = cur;
    if (!p.draft || p.applying) return;
    p.applying = true;
    p.err = null;
    lg(p, 'Menerapkan draft...');
    if (p.code) p.pv = 'loading';
    view();
    setTimeout(() => {
        if (p.draft.fail && !p.draft.tried) {
            p.draft.tried = 1;
            p.applying = false;
            p.pv = 'ready';
            lg(p, 'Gagal menerapkan: layanan tidak merespons');
            view();
            if (p === cur) inline('apply', 'Gagal menerapkan perubahan: layanan tidak merespons.', apply);
            return;
        }
        p.code = p.draft.html;
        p.key++;
        p.pv = 'loading';
        p.ver.push({
            n: p.ver.length + 1,
            time: new Date().toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }),
            sum: p.draft.prompt
        });
        p.draft = null;
        p.applying = false;
        lg(p, 'Versi ' + p.ver.length + ' diterapkan');
        view();
        autosave();
        if (p === cur) toast('Perubahan diterapkan');
    }, 1000);
}

$('#fr').onload = () => setTimeout(() => {
    if (cur.pv === 'loading') {
        cur.pv = 'ready';
        view();
    }
}, 60);

addEventListener('message', (e) => {
    if (e.source !== $('#fr').contentWindow || !e.data || !e.data.wj) return;
    cur.pv = 'error';
    cur.err = {
        msg: 'Kode preview mengalami kesalahan saat dijalankan: ' + e.data.m,
        code: 'JS_RUNTIME_ERROR, baris ' + e.data.l
    };
    lg(cur, 'Error: ' + e.data.m);
    view();
});

$('#send').onclick = send;
$('#do').onclick = apply;
$('#in').onkeydown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        send();
    }
};
$('#msgs').onclick = (e) => {
    if (e.target.id === 'stop') stop();
};

/* proyek */
function guard(fn) {
    if (cur.draft) {
        modal('Pindah proyek?', '<p>Draft yang belum diterapkan akan hilang. Kode terakhir yang sudah diterapkan tetap aman.</p>', [
            { t: 'Batal' },
            {
                t: 'Buang draft dan pindah',
                c: 'pri',
                f: () => {
                    cur.draft = null;
                    fn();
                }
            }
        ]);
    } else {
        fn();
    }
}

function open(p) {
    clearTimeout(cur.timer);
    cur.busy = false;
    cur = p;
    ui.focus = null;
    ui.tab = 'chat';
    ui.drawer = false;
    side();
    view();
}

function side() {
    $('#side').classList.toggle('open', ui.drawer);
    $('#ov').classList.toggle('show', ui.drawer);
}

$('#plist').onclick = (e) => {
    const sh = e.target.closest('[data-sec]');
    if (sh) {
        ui.o[sh.dataset.sec] = !ui.o[sh.dataset.sec];
        view();
        return;
    }
    const row = e.target.closest('.pi');
    if (!row) return;
    const p = P.find((x) => x.id == +row.dataset.id);
    const s = row.dataset.s;
    if (e.target.closest('[data-open]')) {
        const go = () => {
            if (p !== cur) open(p);
            ui.sec = s;
            ui.focus = null;
            ui.drawer = false;
            side();
            if (s === 'res') {
                ui.tab = 'prev';
                ui.hide = false;
            } else {
                ui.tab = 'chat';
            }
            view();
        };
        if (p !== cur) guard(go);
        else go();
    }
    if (e.target.closest('[data-menu]')) {
        pop(e.target.closest('[data-menu]'), [
            { t: 'Rename', f: () => rename(p, s) },
            { t: 'Delete', f: () => del(p, s) }
        ]);
    }
};

$('#nw').onclick = () => guard(() => {
    const p = mk('Karya baru');
    P.unshift(p);
    ui.o.chat = true;
    ui.sec = 'chat';
    open(p);
});

function rename(p, s) {
    const k = s === 'res' ? 'rt' : 'ct';
    const cu = s === 'res' ? tR(p) : tC(p);
    modal(
        'Ubah judul',
        `<input id="rn" maxlength="50" value="${esc(cu)}" aria-label="Judul"><p id="re" class="err" role="alert"></p><p class="hint">Maksimal 50 karakter, tidak boleh kosong.</p>`,
        [
            { t: 'Batal' },
            {
                t: 'Simpan',
                c: 'pri',
                f: () => {
                    const v = $('#rn').value.trim();
                    const e = $('#re');
                    if (!v) {
                        e.textContent = 'Judul tidak boleh kosong.';
                        return false;
                    }
                    if (v.length > 50) {
                        e.textContent = 'Judul maksimal 50 karakter (sekarang ' + v.length + ').';
                        return false;
                    }
                    p[k] = v;
                    view();
                    autosave();
                    toast('Judul diubah');
                }
            }
        ]
    );
}

function del(p, s) {
    modal(
        'Hapus proyek?',
        `<p>Proyek “${esc(s === 'res' ? tR(p) : tC(p))}” akan dihapus utuh, termasuk chat, tool hasilnya, dan versinya. Tindakan ini tidak bisa dibatalkan.</p>`,
        [
            { t: 'Batal' },
            {
                t: 'Hapus',
                c: 'dng',
                f: () => {
                    P = P.filter((x) => x !== p);
                    if (!P.length) P = [mk('Karya baru')];
                    if (p === cur) {
                        clearTimeout(p.timer);
                        cur = P[0];
                    }
                    view();
                    autosave();
                    toast('Proyek dihapus');
                }
            }
        ]
    );
}

$('#hb').onclick = () => {
    if (mob()) {
        ui.drawer = !ui.drawer;
        side();
    } else {
        $('#app').classList.toggle('noside');
    }
};
$('#ov').onclick = () => {
    ui.drawer = false;
    side();
};

/* search & settings */
function sres() {
    const q = $('#sq').value.toLowerCase();
    const r = P.filter((p) => [p.name, tC(p), tR(p)].some((t) => t.toLowerCase().includes(q)));
    $('#sr').innerHTML = r.length
        ? r.map((p) => `<button class="mi" data-i="${p.id}">${esc(tC(p))}</button>`).join('')
        : '<p class="sempty">Tidak ada proyek yang cocok.</p>';
}

$('#sb').onclick = () => {
    $('#sp').hidden = !$('#sp').hidden;
    if (!$('#sp').hidden) {
        $('#sq').value = '';
        sres();
        $('#sq').focus();
    }
};
$('#sq').oninput = sres;
document.addEventListener('click', (e) => {
    if (!$('#sp').hidden && !e.target.closest('#sp,#sb')) $('#sp').hidden = true;
});
$('#sr').onclick = (e) => {
    const b = e.target.closest('[data-i]');
    if (!b) return;
    const p = P.find((x) => x.id == +b.dataset.i);
    $('#sp').hidden = true;
    ui.sec = 'chat';
    ui.o.chat = true;
    if (p !== cur) guard(() => open(p));
    else view();
};
$('#sg').onclick = () => modal(
    'Settings',
    '<p class="mut">Isi Settings belum ditentukan, termasuk cakupan pencarian tambahan.</p>',
    [{ t: 'Tutup', c: 'pri' }]
);

/* fokus, tab, preview */
const foc = (m) => {
    ui.focus = m;
    view();
};
$('#fc').onclick = () => foc('chat');
$('#fp').onclick = () => foc('prev');
$('#fx').onclick = () => foc(null);
$('#tabs').onclick = (e) => {
    if (e.target.dataset.t) {
        ui.tab = e.target.dataset.t;
        view();
    }
};
$('#ph').onclick = () => {
    ui.hide = true;
    view();
};

let hx = null;
const hnd = $('#hnd');
hnd.onclick = () => {
    ui.hide = false;
    view();
};
hnd.onpointerdown = (e) => {
    hx = e.clientX;
    hnd.setPointerCapture(e.pointerId);
};
hnd.onpointerup = (e) => {
    if (hx !== null && hx - e.clientX > 20) {
        ui.hide = false;
        view();
    }
    hx = null;
};

function saveEdit() {
    const p = cur;
    if (!ui.edit) return;
    ui.edit = false;
    try {
        $('#fr').contentDocument.designMode = 'off';
    } catch (_) {}
    p.msgs.push({ r: 'c', t: 'Perubahan tata letak Preview disimpan dan dikirim ke AI sebagai konteks.' });
    lg(p, 'Perubahan tata letak dikirim ke AI');
    view();
    toast('Perubahan tata letak disimpan');
}

$('#edit').onclick = () => {
    ui.edit = !ui.edit;
    try {
        $('#fr').contentDocument.designMode = ui.edit ? 'on' : 'off';
    } catch (_) {}
    view();
};
$('#psave').onclick = saveEdit;
$('#pm').onclick = (e) => pop(e.currentTarget, [
    { t: 'Lihat Source Code', f: () => modal('Source Code', `<pre>${esc(cur.code || '')}</pre>`, [{ t: 'Tutup', c: 'pri' }]) },
    { t: 'Review', f: () => toast('Perilaku Review belum ditentukan') },
    { t: 'Simpan', f: () => ui.edit ? saveEdit() : toast('Aktifkan Edit lebih dulu untuk menyimpan perubahan tata letak') }
]);

$('#vh').onclick = () => {
    const v = cur.ver;
    modal(
        'Riwayat versi',
        v.length
            ? [...v].reverse().map((x) => `<div class="v"><button aria-expanded="false"><span class="ar">▸</span> Versi ${x.n}</button><div class="d" hidden>${esc(x.time)}<br>${esc(x.sum)}</div></div>`).join('')
            : '<p class="mut">Belum ada versi yang diterapkan.</p>',
        [{ t: 'Tutup', c: 'pri' }]
    );
    $('#mb').onclick = (e) => {
        const b = e.target.closest('.v>button');
        if (!b) return;
        const o = b.getAttribute('aria-expanded') === 'true';
        b.setAttribute('aria-expanded', !o);
        b.nextElementSibling.hidden = o;
    };
};

/* divider */
const dv = $('#div');
const setW = (x) => {
    const r = $('#panes').getBoundingClientRect();
    $('#chatPane').style.flex = '0 0 ' + Math.max(280, Math.min(x, r.width - 300)) + 'px';
};
dv.onpointerdown = (e) => {
    dv.setPointerCapture(e.pointerId);
    dv.onpointermove = (m) => setW(m.clientX - $('#panes').getBoundingClientRect().left);
};
dv.onpointerup = () => (dv.onpointermove = null);
dv.onkeydown = (e) => {
    const w = $('#chatPane').offsetWidth;
    if (e.key === 'ArrowLeft') setW(w - 24);
    if (e.key === 'ArrowRight') setW(w + 24);
};

addEventListener('resize', () => {
    if (!mob()) {
        ui.drawer = false;
        side();
    }
    view();
});

setSave('Saved');
view();
