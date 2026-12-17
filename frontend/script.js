const $ = (s) => document.querySelector(s);
const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;'
}[c]));
const mob = () => matchMedia('(max-width:759px)').matches;

let P = [];
let cur;
let chatCtl = null;
const ui = {
    hide: false,
    focus: null,
    tab: 'chat',
    edit: false,
    drawer: false,
    o: { chat: false, res: false },
    sec: 'chat'
};

const GUARD = '<script>onerror=(m,s,l)=>parent.postMessage({wj:1,m:String(m),l},"*")<\\/script>';

const tC = (p) => p.ct || 'Chat tentang ' + p.name;
const tR = (p) => p.rt || 'Tool untuk ' + p.name;

async function api(method, url, body, signal) {
    const opt = { method, headers: {} };
    if (body !== undefined) {
        opt.headers['Content-Type'] = 'application/json';
        opt.body = JSON.stringify(body);
    }
    if (signal) opt.signal = signal;
    const res = await fetch(url, opt);
    let data = null;
    try {
        data = await res.json();
    } catch (_) {}
    if (!res.ok) throw new Error((data && data.error) || 'Permintaan gagal (' + res.status + ').');
    return data;
}

function initProject(d) {
    return {
        id: d.id,
        name: d.name,
        ct: d.ct || '',
        rt: d.rt || '',
        msgs: d.msgs || [],
        draft: d.draft || null,
        code: d.code || null,
        ver: d.ver || [],
        log: d.log || [],
        fresh: !!d.fresh,
        key: d.key || 0,
        pv: 'ready',
        err: null,
        busy: false,
        applying: false
    };
}

function mergeProject(p, d) {
    p.name = d.name;
    p.ct = d.ct || '';
    p.rt = d.rt || '';
    p.msgs = d.msgs || [];
    p.draft = d.draft || null;
    p.code = d.code || null;
    p.ver = d.ver || [];
    p.log = d.log || [];
    p.fresh = !!d.fresh;
    p.key = d.key || 0;
}

function replaceProjects(list) {
    const old = new Map(P.map((p) => [p.id, p]));
    P = list.map((d) => {
        const p = old.get(d.id);
        if (p) {
            mergeProject(p, d);
            return p;
        }
        return initProject(d);
    });
}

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
        e.onclick = async () => {
            if (!b.f) {
                closeM();
                return;
            }
            const r = await b.f();
            if (r !== false) closeM();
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
    if (!cur) return;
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
    const p = cur;
    st = setTimeout(async () => {
        if (!P.includes(p)) return;
        if (!navigator.onLine) {
            if (cur === p) setSave('Failed, error: tidak ada koneksi');
            return;
        }
        try {
            await api('POST', '/api/projects/' + p.id + '/save');
            if (cur === p) setSave('Saved');
        } catch (_) {
            if (cur === p) setSave('Failed, error: tidak ada koneksi');
        }
    }, 600);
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
async function send() {
    const p = cur;
    const v = $('#in').value.trim();
    if (!v || p.busy) return;
    $('#in').value = '';
    p.msgs.push({ r: 'u', t: v });
    p.busy = true;
    view();
    chatCtl = new AbortController();
    try {
        const d = await api('POST', '/api/projects/' + p.id + '/messages', { text: v }, chatCtl.signal);
        mergeProject(p, d.project);
        p.busy = false;
        if (p === cur) {
            view();
            autosave();
        }
    } catch (e) {
        p.busy = false;
        if (e.name !== 'AbortError') {
            p.msgs.push({ r: 'c', t: 'Gagal mengirim pesan.' });
            if (p === cur) {
                view();
                inline('send', e.message || 'Gagal mengirim pesan ke server.', null);
            }
        } else if (p === cur) {
            view();
        }
    } finally {
        chatCtl = null;
    }
}

async function stop() {
    const p = cur;
    if (chatCtl) chatCtl.abort();
    p.busy = false;
    view();
    try {
        const d = await api('POST', '/api/projects/' + p.id + '/stop');
        mergeProject(p, d.project);
        if (p === cur) view();
    } catch (_) {
        p.msgs.push({ r: 'c', t: 'Proses dihentikan.' });
        if (p === cur) view();
    }
}

async function apply() {
    const p = cur;
    if (!p.draft || p.applying) return;
    p.applying = true;
    p.err = null;
    if (p.code) p.pv = 'loading';
    view();
    try {
        const d = await api('POST', '/api/projects/' + p.id + '/apply');
        mergeProject(p, d.project);
        p.applying = false;
        if (!d.ok) {
            p.pv = 'ready';
            if (p === cur) {
                view();
                inline('apply', d.error || 'Gagal menerapkan perubahan.', d.retry ? apply : null);
            }
            return;
        }
        p.pv = 'loading';
        if (p === cur) {
            view();
            autosave();
            toast('Perubahan diterapkan');
        }
    } catch (e) {
        p.applying = false;
        p.pv = 'ready';
        if (p === cur) {
            view();
            inline('apply', e.message || 'Gagal menerapkan perubahan: tidak ada koneksi.', apply);
        }
    }
}

$('#fr').onload = () => setTimeout(() => {
    if (cur.pv === 'loading') {
        cur.pv = 'ready';
        view();
    }
}, 60);

addEventListener('message', (e) => {
    if (e.source !== $('#fr').contentWindow || !e.data || !e.data.wj) return;
    const p = cur;
    if (!p) return;
    p.pv = 'error';
    p.err = {
        msg: 'Kode preview mengalami kesalahan saat dijalankan: ' + e.data.m,
        code: 'JS_RUNTIME_ERROR, baris ' + e.data.l
    };
    view();
    api('POST', '/api/projects/' + p.id + '/preview-error', { message: e.data.m, line: e.data.l }).then((d) => {
        mergeProject(p, d.project);
        if (p === cur) view();
    }).catch(() => {});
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
                f: async () => {
                    try {
                        const d = await api('POST', '/api/projects/' + cur.id + '/discard-draft');
                        mergeProject(cur, d.project);
                        await fn();
                    } catch (e) {
                        inline('guard', e.message || 'Gagal membuang draft.', null);
                        return false;
                    }
                }
            }
        ]);
    } else {
        fn();
    }
}

function open(p) {
    if (chatCtl) {
        chatCtl.abort();
        chatCtl = null;
    }
    if (cur) cur.busy = false;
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

$('#nw').onclick = () => guard(async () => {
    try {
        const d = await api('POST', '/api/projects');
        const p = initProject(d.project);
        P.unshift(p);
        ui.o.chat = true;
        ui.sec = 'chat';
        open(p);
    } catch (e) {
        inline('new', e.message || 'Gagal membuat proyek baru.', null);
    }
});

function rename(p, s) {
    const cu = s === 'res' ? tR(p) : tC(p);
    modal(
        'Ubah judul',
        `<input id="rn" maxlength="50" value="${esc(cu)}" aria-label="Judul"><p id="re" class="err" role="alert"></p><p class="hint">Maksimal 50 karakter, tidak boleh kosong.</p>`,
        [
            { t: 'Batal' },
            {
                t: 'Simpan',
                c: 'pri',
                f: async () => {
                    try {
                        const d = await api('PATCH', '/api/projects/' + p.id + '/title', { section: s, value: $('#rn').value });
                        mergeProject(p, d.project);
                        view();
                        autosave();
                        toast('Judul diubah');
                    } catch (e) {
                        $('#re').textContent = e.message || 'Gagal menyimpan judul.';
                        return false;
                    }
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
                f: async () => {
                    try {
                        const d = await api('DELETE', '/api/projects/' + p.id);
                        if (p === cur && chatCtl) {
                            chatCtl.abort();
                            chatCtl = null;
                        }
                        replaceProjects(d.projects);
                        if (!P.includes(cur)) cur = P[0];
                        view();
                        autosave();
                        toast('Proyek dihapus');
                    } catch (e) {
                        inline('del', e.message || 'Gagal menghapus proyek.', null);
                        return false;
                    }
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

async function saveEdit() {
    const p = cur;
    if (!ui.edit) return;
    ui.edit = false;
    try {
        $('#fr').contentDocument.designMode = 'off';
    } catch (_) {}
    view();
    try {
        const d = await api('POST', '/api/projects/' + p.id + '/layout');
        mergeProject(p, d.project);
        if (p === cur) view();
        toast('Perubahan tata letak disimpan');
    } catch (e) {
        if (p === cur) inline('layout', e.message || 'Gagal menyimpan perubahan tata letak.', null);
    }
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

async function init() {
    try {
        const d = await api('GET', '/api/projects');
        replaceProjects(d.projects || []);
        cur = P[0];
        if (!cur) throw new Error('Tidak ada proyek.');
        setSave('Saved');
        view();
    } catch (e) {
        setSave('Failed, error: tidak ada koneksi');
        inline('load', 'Gagal memuat proyek dari server.', init);
    }
}
init();
