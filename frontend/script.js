const selectElement = function(object, is_class){
    let all_object
    if (!is_class){
        all_object = document.querySelector(object)
    } else {
        all_object = document.querySelectorAll(object)
    }
    return all_object
} // gunakan untuk mendapatkan sebuah element; contoh: selectElement("#id", false)
const mob = () => window.matchMedia("(max-width: 759px)").matches // true jika layar seukuran ponsel; sama dengan breakpoint CSS
const errorMessage = (err) => String(err).replace(/^Error:\s*/, '');
const esc = (s) => String(s).replace(/[&<>\"]/g, (c) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;'
}[c]));

// Salinan di browser hanya supaya tampilan tidak berkedip saat dibuka; yang asli ada di akun.
const themeStorageKey = 'wijak-theme';
const fontStorageKey = 'wijak-font';
let themePreference = 'system';
const systemThemeMedia = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
try {
    themePreference = localStorage.getItem(themeStorageKey) || 'system';
    document.documentElement.dataset.font = localStorage.getItem(fontStorageKey) || 'normal';
} catch (_) {}

function applyTheme(preference) {
    const systemDark = Boolean(systemThemeMedia && systemThemeMedia.matches);
    const theme = preference === 'system' ? (systemDark ? 'dark' : 'light') : preference;
    document.documentElement.dataset.theme = theme;
    document.documentElement.style.colorScheme = theme;
}

// Memakai tema dan ukuran huruf dari akun, lalu mengingatnya di browser ini.
function applyAppearance(theme, fontSize) {
    themePreference = theme;
    applyTheme(theme);
    document.documentElement.dataset.font = fontSize;
    try {
        localStorage.setItem(themeStorageKey, theme);
        localStorage.setItem(fontStorageKey, fontSize);
    } catch (_) {}
}

applyTheme(themePreference);
if (systemThemeMedia) {
    const updateSystemTheme = () => {
        if (themePreference === 'system') applyTheme(themePreference);
    };
    if (systemThemeMedia.addEventListener) systemThemeMedia.addEventListener('change', updateSystemTheme);
    else systemThemeMedia.addListener(updateSystemTheme);
}

window.addEventListener("load", async function(){
    try{
        const request = await fetch("/api/check_session", {
            method: "GET",
            credentials: "same-origin"
        })
        if (!request.ok) {
            throw new Error("Sesi tidak dapat diperiksa.")
        }
        const response = await request.json()
        if (response && response.needsVerification) {
            window.location.href = "./auth/otp/"
            return
        }
        if (!response || !response.hasSession) {
            const refresh = await fetch('/api/refresh', {
                method: 'POST',
                credentials: 'same-origin'
            });
            if (!refresh.ok) throw new Error("Sesi tidak valid atau sudah kedaluwarsa.");
            const check = await fetch('/api/check_session', {
                method: 'GET',
                credentials: 'same-origin'
            });
            const refreshed = await check.json();
            if (!check.ok || !refreshed || !refreshed.hasSession) {
                throw new Error("Sesi tidak dapat diperbarui.");
            }
        }
        document.documentElement.style.setProperty('--visibility', 'visible')
        await loadPage()
    } catch (err){
        console.log(err)
        window.location.href = "./authentication/login/"
    }
    // setTimeout(()=>{
    //     window.addEventListener("DOMContentLoaded", loadPage())
    //     console.log("LOAD FINISH")
    // }, 1000)

})

async function loadPage(){
    console.log("APCB")

    let P = [];
    let cur;
    const ui = {
        hide: false,
        focus: null,
        tab: 'chat',
        drawer: false,
        o: { chat: false, res: false },
        sec: 'chat'
    };

    /* Disisipkan ke Preview: lapor error dan
       penyimpanan sementara karena localStorage/sessionStorage diblokir oleh sandbox. */
    const GUARD = '<script>onerror=(m,s,l)=>parent.postMessage({wj:1,m:String(m),l},"*");' +
        '["localStorage","sessionStorage"].forEach(n=>{const d=new Map();Object.defineProperty(window,n,{value:{' +
        'getItem:k=>d.has(String(k))?d.get(String(k)):null,setItem:(k,v)=>{d.set(String(k),String(v))},' +
        'removeItem:k=>{d.delete(String(k))},clear:()=>d.clear(),key:i=>[...d.keys()][i]??null,get length(){return d.size}}})})<\/script>';

    const tC = (p) => p.ct || 'Chat tentang ' + p.name;
    const tR = (p) => p.rt || 'Tool untuk ' + p.name;

    async function api(method, url, body, signal, canRefresh = true) {
        const opt = { method, headers: {} };
        if (body !== undefined) {
            opt.headers['Content-Type'] = 'application/json';
            opt.body = JSON.stringify(body);
        }
        if (signal) opt.signal = signal;
        const res = await fetch(url, opt);
        if (res.status === 401 && canRefresh && url !== '/api/refresh') {
            const refresh = await fetch('/api/refresh', {
                method: 'POST',
                credentials: 'same-origin'
            });
            if (refresh.ok) return api(method, url, body, signal, false);
        }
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
            projectName: d.projectName || '',
            ct: d.ct || '',
            rt: d.rt || '',
            msgs: d.msgs || [],
            draft: d.draft || null,
            plan: d.plan || null,
            code: d.code || null,
            hasResult: !!d.hasResult || !!d.code,
            ver: d.ver || [],
            log: d.log || [],
            fresh: !!d.fresh,
            key: d.key || 0,
            pv: 'ready',
            err: null,
            busy: false,
            process: d.process || '',
            applying: false
        };
    }

    function mergeProject(p, d) {
        p.name = d.name;
        p.projectName = d.projectName || p.projectName || '';
        p.ct = d.ct || '';
        p.rt = d.rt || '';
        p.msgs = d.msgs || [];
        p.draft = d.draft || null;
        p.plan = d.plan || null;
        p.code = d.code || null;
        p.hasResult = !!d.hasResult || !!d.code;
        p.ver = d.ver || [];
        p.log = d.log || [];
        p.fresh = !!d.fresh;
        p.key = d.key || 0;
        p.process = d.process || '';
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
        selectElement('#nt', false).append(d);
        setTimeout(() => d.remove(), 3200);
    }

    function inline(k, t, retry) {
        const o = document.querySelector('[data-k="' + k + '"]');
        if (o) o.remove();
        const d = document.createElement('div');
        d.className = 'in';
        d.dataset.k = k;
        d.setAttribute('role', 'alert');
        d.innerHTML = '<span>' + esc(t) + '</span>' + (retry ? '<button class="btn" data-r>Retry</button>' : '') + '<button class="ib" aria-label="Tutup" data-x>✕</button>';
        d.onclick = (e) => {
            if (e.target.dataset.r !== undefined) {
                d.remove();
                retry();
            }
            if (e.target.dataset.x !== undefined) d.remove();
        };
        selectElement('#nt', false).append(d);
    }

    let modalOpener = null;
    let popTrigger = null;

    function modal(t, body, btns) {
        modalOpener = selectElement('#pop', false).contains(document.activeElement) ? popTrigger : document.activeElement;
        stashSettings();
        selectElement('#mt', false).textContent = t;
        selectElement('#mb', false).innerHTML = body;
        ['onclick', 'onchange', 'onkeydown'].forEach((name) => (selectElement('#mb', false)[name] = null)); // milik modal sebelumnya
        const f = selectElement('#mf', false);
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
        selectElement('#md', false).hidden = false;
        ((selectElement('#mb input', false) || f.lastChild) || { focus() {} }).focus();
    }

    const closeM = () => {
        if (selectElement('#md', false).hidden) return;
        selectElement('#md', false).hidden = true;
        stashSettings();
        if (modalOpener && modalOpener.isConnected) modalOpener.focus();
        modalOpener = null;
    };
    selectElement('#md', false).onclick = (e) => {
        if (e.target.id === 'md') closeM();
    };
    addEventListener('keydown', (e) => {
        if (e.key === 'Tab' && !selectElement('#md', false).hidden) {
            const items = [...selectElement('#md', false).querySelectorAll('button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])')].filter((el) => !el.disabled && el.offsetParent !== null);
            if (items.length) {
                const first = items[0];
                const last = items[items.length - 1];
                if (e.shiftKey && (document.activeElement === first || !selectElement('#md', false).contains(document.activeElement))) {
                    e.preventDefault();
                    last.focus();
                } else if (!e.shiftKey && (document.activeElement === last || !selectElement('#md', false).contains(document.activeElement))) {
                    e.preventDefault();
                    first.focus();
                }
            }
        }
        if (e.key === 'Escape') {
            closeM();
            selectElement('#pop', false).hidden = true;
            selectElement('#sp', false).hidden = true;
        }
    });

    function pop(el, items) {
        popTrigger = el;
        const r = el.getBoundingClientRect();
        const o = selectElement('#pop', false);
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
        if (!e.target.closest('#pop,[data-menu]')) selectElement('#pop', false).hidden = true;
    }, true);

    /* render */
    function view() {
        if (!cur) return;
        const p = cur;
        const ws = selectElement('#ws', false);
        ws.className = [
            p.code || p.draft || p.pv === 'loading' || p.pv === 'error' ? 'has-pv' : '',
            ui.sec === 'res' ? 'proj' : '',
            ui.focus ? 'f-' + ui.focus : '',
            !ui.focus && mob() ? 't-' + ui.tab : ''
        ].join(' ');
        selectElement('#app', false).classList.toggle('fo', !!ui.focus);
        selectElement('#app', false).classList.toggle('fp', ui.focus === 'prev');
        [['#fc', 'chat', 'Chat'], ['#fp', 'prev', 'Preview']].forEach(([id, mode, name]) => {
            const b = selectElement(id, false);
            const on = ui.focus === mode;
            const label = (on ? 'Keluar fokus ' : 'Fokus ') + name;
            b.textContent = on ? '✕' : '⛶';
            b.title = label;
            b.setAttribute('aria-label', label);
        });
        document.querySelectorAll('#tabs button').forEach((b) => {
            const on = b.dataset.t === ui.tab;
            b.classList.toggle('on', on);
            b.setAttribute('aria-selected', on);
        });
        selectElement('#pname', false).textContent = ui.sec === 'res' ? tR(p) : tC(p);

        const row = (x, s, t) => `<div class="pi ch ${x === p && ui.sec === s ? 'on' : ''}" data-id="${x.id}" data-s="${s}"><button class="pn" data-open>${esc(t)}</button><button class="ib" data-menu aria-label="Menu ${esc(t)}">⋯</button></div>`;
        const sec = (s, t, items) => `<button class="sh" data-sec="${s}" aria-expanded="${ui.o[s]}"><span class="ar">▸</span>${t}</button>` + (ui.o[s] ? (items || '<div class="em">Belum ada hasil.</div>') : '');

        selectElement('#plist', false).innerHTML = sec('chat', 'Chat', P.map((x) => row(x, 'chat', tC(x))).join('')) + sec('res', 'Project', P.filter((x) => x.hasResult).map((x) => row(x, 'res', tR(x))).join(''));

        const box = selectElement('#msgs', false);
        const setup = selectElement('#projectSetup', false);
        setup.hidden = !p.fresh;
        box.hidden = p.fresh;
        selectElement('.cmp', false).hidden = p.fresh;
        if (p.fresh && setup.dataset.id !== String(p.id)) {
            setup.dataset.id = String(p.id);
            selectElement('#projectTitle', false).value = '';
            selectElement('#projectNameInput', false).value = '';
            setup.dataset.nameEdited = 'false';
        }
        const processText = ({
            researcher: 'AI Researcher kami sedang mencari hal yang relevan...',
            coordinator_summarize: 'AI Coordinator kami sedang merangkum hasil riset...',
            code_specialist: 'AI Code Specialist kami sedang menulis dan memeriksa kode...',
            coordinator_review: 'AI Coordinator kami sedang memeriksa kesesuaian kode dengan permintaanmu...'
        })[p.process] || 'AI Coordinator kami sedang berpikir...';
        box.innerHTML = (!p.msgs.length && !p.busy ? '<div class="empty"><b>Apa yang ingin kamu buat?</b><span>Jelaskan kebutuhanmu. AI akan memilih bentuk yang paling sesuai.</span></div>' : '') +
            p.msgs.map((m) => `<div class="m ${m.r}">${esc(m.t)}</div>`).join('') +
            (p.busy ? `<div class="m a ld"><i></i><i></i><i></i><span>${processText}</span></div>` : '');
        box.scrollTop = box.scrollHeight;

        selectElement('#dobar', false).hidden = !(p.draft && !p.busy);
        selectElement('#do', false).disabled = p.applying;
        selectElement('#drop', false).disabled = p.applying;
        selectElement('#do', false).textContent = p.applying ? 'Menyimpan...' : 'Simpan ke Project';
        const sendButton = selectElement('#send', false);
        sendButton.disabled = p.fresh;
        sendButton.textContent = p.busy ? '' : 'Kirim';
        sendButton.classList.toggle('stop', p.busy);
        sendButton.setAttribute('aria-label', p.busy ? 'Hentikan' : 'Kirim');
        selectElement('#in', false).placeholder = 'Jelaskan apa yang ingin kamu buat';
        selectElement('#in', false).disabled = p.busy;

        const fr = selectElement('#fr', false);
        // Draf langsung tampil di Preview; tampilan Project hanya menampilkan yang sudah disimpan.
        const draft = ui.sec === 'res' ? null : p.draft;
        const source = draft ? draft.html : p.code;
        const k = p.id + '-' + p.key + (draft ? '-' + (draft.generated_code_id || draft.html.length) : '');
        if (fr.dataset.k !== k) {
            fr.dataset.k = k;
            fr.srcdoc = source ? GUARD + source : '';
            if (p.pv === 'error' && source) {
                p.pv = 'ready';
                p.err = null;
            }
        }

        selectElement('#ld', false).hidden = p.pv !== 'loading';
        selectElement('#er', false).hidden = p.pv !== 'error';
        if (p.err) selectElement('#er', false).innerHTML = `<div><b>⚠ Preview gagal dimuat</b><p>${esc(p.err.msg)}</p><code>${esc(p.err.code)}</code></div>`;
    }

    async function loadResult(p, force = false) {
        if (!p) return null;
        if (p.resultLoad) return p.resultLoad;
        if (!force && p.code) return p.code;

        p.hasResult = true;
        p.code = null;
        p.key++;
        p.pv = 'loading';
        p.err = null;
        if (p === cur) view();

        p.resultLoad = (async () => {
            try {
                const result = await api('GET', '/api/projects/' + p.id + '/result');
                if (!result.code) throw new Error('Backend tidak mengembalikan kode project.');
                p.code = result.code;
                p.projectName = result.projectName || p.projectName;
                p.hasResult = true;
                p.key++;
                p.pv = 'loading';
                return p.code;
            } catch (err) {
                p.hasResult = false;
                p.pv = 'error';
                p.err = {
                    msg: errorMessage(err) || 'Kode hasil proyek tidak ditemukan.',
                    code: 'RESULT_NOT_FOUND'
                };
                return null;
            } finally {
                p.resultLoad = null;
                if (p === cur) view();
            }
        })();
        return p.resultLoad;
    }

    function setSave(t) {
        const s = selectElement('#sv', false);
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

    /* chat dan status proses AI */
    async function send() {
        const p = cur;
        if (p.fresh) return;
        const v = selectElement('#in', false).value.trim();
        if (!v || p.busy) return;
        selectElement('#in', false).value = '';
        p.msgs.push({ r: 'u', t: v });
        p.busy = true;
        p.process = 'coordinator';
        view();
        const chatCtl = new AbortController();
        p.ctl = chatCtl;
        const processCtl = new AbortController();
        const processPoll = (async () => {
            while (p.busy && !processCtl.signal.aborted) {
                try {
                    const status = await api('GET', '/api/projects/' + p.id + '/process', undefined, processCtl.signal);
                    if (p.busy && status.process && status.process !== p.process) {
                        p.process = status.process;
                        if (p === cur) view();
                    }
                } catch (e) {
                    if (e.name === 'AbortError') break;
                }
                if (p.busy) await new Promise((resolve) => setTimeout(resolve, 500));
            }
        })();
        try {
            const d = await api('POST', '/api/projects/' + p.id + '/chat', { text: v }, chatCtl.signal);
            mergeProject(p, d.project);
            p.busy = false;
            p.process = '';
            if (p === cur) {
                view();
                autosave();
            }
        } catch (e) {
            p.busy = false;
            p.process = '';
            if (e.name !== 'AbortError') {
                p.msgs.push({ r: 'c', t: 'Gagal mengirim pesan.' });
                if (p === cur) {
                    view();
                    inline('send', errorMessage(e) || 'Gagal mengirim pesan ke server.', null);
                }
            } else if (p === cur) {
                view();
            }
        } finally {
            processCtl.abort();
            await processPoll;
            if (p.ctl === chatCtl) p.ctl = null;
            void refreshUsage();
        }
    }

    async function stop() {
        const p = cur;
        if (p.ctl) p.ctl.abort();
        p.busy = false;
        p.process = '';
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

    async function restore(n, p) {
        if (!p || p.applying) return;
        try {
            const d = await api('POST', '/api/projects/' + p.id + '/restore', { version: n });
            mergeProject(p, d.project);
            p.pv = 'loading';
            if (p === cur) {
                view();
                toast('Versi ' + n + ' ditampilkan');
            }
        } catch (e) {
            toast(errorMessage(e) || 'Gagal kembali ke versi itu.');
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
                    inline('apply', d.error || 'Gagal menyimpan ke Project.', d.retry ? apply : null);
                }
                return;
            }
            p.pv = 'loading';
            if (p === cur) {
                view();
                autosave();
                toast('Disimpan ke Project');
            }
        } catch (e) {
            p.applying = false;
            p.pv = 'ready';
            if (p === cur) {
                view();
                inline('apply', errorMessage(e) || 'Gagal menyimpan ke Project: tidak ada koneksi.', apply);
            }
        }
    }

    selectElement('#fr', false).onload = () => setTimeout(() => {
        if (cur.pv === 'loading' && (cur.code || cur.draft)) {
            cur.pv = 'ready';
            view();
        }
    }, 60);

    addEventListener('message', (e) => {
        if (e.source !== selectElement('#fr', false).contentWindow || !e.data || !e.data.wj) return;
        const p = cur;
        if (!p) return;
        p.pv = 'error';
        p.err = {
            msg: 'Kode preview mengalami kesalahan saat dijalankan: ' + e.data.m,
            code: 'JS_RUNTIME_ERROR, baris ' + e.data.l
        };
        view();
        api('POST', '/api/projects/' + p.id + '/preview-error', { massage: e.data.m, line: e.data.l }).then((d) => {
            mergeProject(p, d.project);
            if (p === cur) view();
        }).catch(() => {});
    });

    selectElement('#send', false).onclick = () => (cur.busy ? stop() : send());
    selectElement('#projectTitle', false).oninput = () => {
        const form = selectElement('#projectSetup', false);
        if (form.dataset.nameEdited === 'true') return;
        const words = selectElement('#projectTitle', false).value.normalize('NFKD').toLowerCase()
            .replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
        selectElement('#projectNameInput', false).value = words ? 'project-' + words : '';
    };
    selectElement('#projectNameInput', false).oninput = () => {
        selectElement('#projectSetup', false).dataset.nameEdited = 'true';
    };
    selectElement('#projectSetup', false).onsubmit = async (e) => {
        e.preventDefault();
        const p = cur;
        if (!p || !p.fresh) return;
        const button = selectElement('#projectSetupSave', false);
        button.disabled = true;
        selectElement('#projectSetupError', false).textContent = '';
        try {
            const d = await api('POST', '/api/projects/' + p.id + '/setup', {
                title: selectElement('#projectTitle', false).value,
                project_name: selectElement('#projectNameInput', false).value
            });
            mergeProject(p, d.project);
            view();
            selectElement('#in', false).focus();
            autosave();
        } catch (err) {
            selectElement('#projectSetupError', false).textContent = errorMessage(err) || 'Gagal menyimpan informasi project.';
        } finally {
            button.disabled = false;
        }
    };
    selectElement('#do', false).onclick = apply;
    selectElement('#drop', false).onclick = () => {
        const p = cur;
        modal('Buang draft?', '<p>Draf ini akan dihapus. Kode yang sudah disimpan tetap aman.</p><p id="drope" class="err" role="alert"></p>', [
            { t: 'Batal' },
            {
                t: 'Buang Draft',
                c: 'dng',
                f: async () => {
                    try {
                        await api('POST', '/api/projects/' + p.id + '/discard-draft');
                        p.draft = null;
                        if (p === cur) view();
                    } catch (e) {
                        selectElement('#drope', false).textContent = errorMessage(e) || 'Gagal membuang draft.';
                        return false;
                    }
                }
            }
        ]);
    };
    selectElement('#in', false).onkeydown = (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            send();
        }
    };

    /* proyek */
    function open(p) {
        cur = p;
        ui.focus = null;
        ui.sec = 'chat';
        ui.tab = 'chat';
        ui.drawer = false;
        side();
        view();
        if (p.hasResult && !p.code) void loadResult(p);
    }

    function side() {
        selectElement('#side', false).classList.toggle('open', ui.drawer);
        selectElement('#ov', false).classList.toggle('show', ui.drawer);
    }

    selectElement('#plist', false).onclick = (e) => {
        const sh = e.target.closest('[data-sec]');
        if (sh) {
            ui.o[sh.dataset.sec] = !ui.o[sh.dataset.sec];
            view();
            return;
        }
        const row = e.target.closest('.pi');
        if (!row) return;
        const p = P.find((x) => x.id === row.dataset.id);
        const s = row.dataset.s;
        if (e.target.closest('[data-open]')) {
            const go = async () => {
                if (p !== cur) open(p);
                ui.sec = s;
                ui.drawer = false;
                side();
                if (s === 'res') {
                    ui.focus = null;
                    ui.tab = 'prev';
                    view();
                    await loadResult(p, true);
                } else {
                    ui.focus = null;
                    ui.tab = 'chat';
                    view();
                }
            };
            void go();
        }
        if (e.target.closest('[data-menu]')) {
            const items = [
                { t: s === 'res' ? 'Ubah Project title' : 'Ubah judul Chat', f: () => rename(p, s) }
            ];
            if (s === 'res') {
                items.push(
                    { t: 'Ubah nama project', f: () => rename(p, 'project') },
                    { t: 'Riwayat versi', f: () => showVersions(p) },
                    { t: 'Lihat Source Code', f: () => showSource(p) },
                    { t: 'Ekspor kode', f: () => exportCode(p) }
                );
            }
            items.push({ t: 'Delete', f: () => del(p, s) });
            pop(e.target.closest('[data-menu]'), items);
        }
    };

    selectElement('#nw', false).onclick = async () => {
        try {
            const d = await api('POST', '/api/projects');
            const p = initProject(d.project);
            P.unshift(p);
            ui.o.chat = true;
            ui.sec = 'chat';
            open(p);
        } catch (e) {
            inline('new', errorMessage(e) || 'Gagal membuat proyek baru.', null);
        }
    };

    function rename(p, s) {
        const cu = s === 'project' ? p.projectName : s === 'res' ? tR(p) : tC(p);
        const label = s === 'project' ? 'project-name' : s === 'res' ? 'Project title' : 'judul Chat';
        modal(
            'Ubah ' + label,
            `<input id="rn" maxlength="50" value="${esc(cu)}" aria-label="${esc(label)}"><p id="re" class="err" role="alert"></p><p class="hint">Maksimal 50 karakter, tidak boleh kosong.</p>`,
            [
                { t: 'Batal' },
                {
                    t: 'Simpan',
                    c: 'pri',
                    f: async () => {
                        try {
                            const d = await api('PATCH', '/api/projects/' + p.id + '/title', { section: s, value: selectElement('#rn', false).value });
                            mergeProject(p, d.project);
                            view();
                            autosave();
                            toast('Judul diubah');
                        } catch (e) {
                            selectElement('#re', false).textContent = errorMessage(e) || 'Gagal menyimpan judul.';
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
                            if (p.ctl) p.ctl.abort();
                            replaceProjects(d.projects);
                            if (!P.includes(cur)) cur = P[0];
                            view();
                            autosave();
                            toast('Proyek dihapus');
                        } catch (e) {
                            inline('del', errorMessage(e) || 'Gagal menghapus proyek.', null);
                            return false;
                        }
                    }
                }
            ]
        );
    }

    selectElement('#hb', false).onclick = () => {
        if (mob()) {
            ui.drawer = !ui.drawer;
            side();
        } else {
            selectElement('#app', false).classList.toggle('noside');
        }
    };
    selectElement('#ov', false).onclick = () => {
        ui.drawer = false;
        side();
    };

    /* search & settings */
    function sres() {
        const q = selectElement('#sq', false).value.toLowerCase();
        const r = P.filter((p) => [p.name, tC(p), tR(p)].some((t) => t.toLowerCase().includes(q)));
        selectElement('#sr', false).innerHTML = r.length
            ? r.map((p) => `<button class="mi" data-i="${p.id}">${esc(tC(p))}</button>`).join('')
            : '<p class="sempty">Tidak ada proyek yang cocok.</p>';
    }

    selectElement('#sb', false).onclick = () => {
        selectElement('#sp', false).hidden = !selectElement('#sp', false).hidden;
        if (!selectElement('#sp', false).hidden) {
            selectElement('#sq', false).value = '';
            sres();
            selectElement('#sq', false).focus();
        }
    };
    selectElement('#sq', false).oninput = sres;
    document.addEventListener('click', (e) => {
        if (!selectElement('#sp', false).hidden && !e.target.closest('#sp,#sb')) selectElement('#sp', false).hidden = true;
    });
    selectElement('#sr', false).onclick = (e) => {
        const b = e.target.closest('[data-i]');
        if (!b) return;
        const p = P.find((x) => x.id === b.dataset.i);
        selectElement('#sp', false).hidden = true;
        ui.sec = 'chat';
        ui.o.chat = true;
        if (p !== cur) open(p);
        else view();
    };
    /* ---------- Settings ---------- */
    let settingsData = null; // balasan terakhir GET /api/settings

    // Menyimpan perubahan, lalu memakai nilai yang benar-benar tersimpan di server.
    async function saveSettings(patch) {
        const d = await api('PATCH', '/api/settings', patch);
        if (settingsData) settingsData.settings = d.settings;
        applyAppearance(d.settings.theme, d.settings.font_size);
    }

    // Isi Settings ditulis ke HTML tersembunyi (#setStore), jadi saat dibuka tinggal dipindah.
    const settingsPanels = {};
    ['account', 'appearance', 'ai'].forEach((key) => (settingsPanels[key] = document.getElementById('setData-' + key)));

    function renderSettings(keys = Object.keys(settingsPanels)) {
        if (!settingsData) return;
        keys.forEach((key) => (settingsPanels[key].innerHTML = settingsSections[key](settingsData)));
    }

    function stashSettings() {
        const store = selectElement('#setStore', false);
        Object.values(settingsPanels).forEach((panel) => store.append(panel));
    }

    // Dipanggil saat aplikasi dibuka: tema dan ukuran huruf mengikuti akun, bukan browser.
    async function loadSettings() {
        try {
            settingsData = await api('GET', '/api/settings');
            if (!settingsData.saved && (themePreference !== 'system')) {
                await saveSettings({ theme: themePreference }); // bawa pilihan lama dari browser ini
            } else {
                applyAppearance(settingsData.settings.theme, settingsData.settings.font_size);
            }
            renderSettings();
            return null;
        } catch (e) {
            renderSettings();
            return e; // tetap memakai pilihan terakhir di browser; dicoba lagi saat Settings dibuka
        }
    }

    // Angka pemakaian harian berubah setelah chat; diperbarui di belakang layar.
    async function refreshUsage() {
        if (!settingsData) return;
        try {
            const d = await api('GET', '/api/settings');
            settingsData.usage = d.usage;
            renderSettings(['account']);
        } catch (_) {}
    }

    // Satu bagian: judul di luar, isinya di dalam kotak. id diisi bila judulnya label sebuah isian.
    const settingBox = (title, content, id = '') => `<div class="set-part">${id ? `<label class="set-title" for="${id}">${title}</label>` : `<span class="set-title">${title}</span>`}<div class="set-box">${content}</div></div>`;
    const settingRow = (title, text, control = '', id = '') => settingBox(title, `<div class="set-row"><span class="set-sub">${text}</span>${control}</div>`, id);
    const settingSelect = (id, key, value, options) => `<select id="${id}" class="set-select" data-setting="${key}">${options.map(([v, t]) => `<option value="${v}"${v === value ? ' selected' : ''}>${t}</option>`).join('')}</select>`;

    const resetButton = '<button class="btn dng-line set-reset" type="button" data-act="reset">Kembalikan ke default</button>';

    const settingsSections = {
        account: (d) => {
            const usage = [['chat', 'Chat'], ['code', 'Pembuatan kode'], ['research', 'Riset']].map(([key, label]) => {
                const { used, limit } = d.usage[key];
                return `<div class="set-use"><div><span>${label}</span><span>${used} / ${limit}</span></div><progress max="${limit}" value="${used}" aria-label="Pemakaian ${label}"></progress></div>`;
            }).join('');
            return [
                settingRow('ID akun', `<code title="${esc(d.id)}">${esc(d.id.slice(0, 8))}…${esc(d.id.slice(-4))}</code>`, '<button class="btn" type="button" data-act="copy" aria-label="Salin ID akun">Salin</button>'),
                settingRow('Username', esc(d.username)),
                settingRow('Email', esc(d.email)),
                settingBox('Pemakaian hari ini', usage + '<p class="set-sub">Mulai lagi pukul 00.00 WIB</p>'),
                settingRow('Password', 'Perangkat lain akan keluar setelah diganti', '<button class="btn" type="button" data-act="password">Ganti</button>'),
                settingRow('Keluar dari akun', 'Berlaku di semua perangkat', '<button class="btn dng-line" type="button" data-act="logout">Logout</button>'),
                settingRow('Hapus akun', 'Akun dan semua proyek terhapus permanen', '<button class="btn dng" type="button" data-act="delete">Hapus</button>')
            ].join('');
        },
        appearance: (d) => [
            settingRow('Tema', 'Warna tampilan aplikasi', settingSelect('setTheme', 'theme', d.settings.theme, [['system', 'Ikuti perangkat'], ['light', 'Terang'], ['dark', 'Gelap']]), 'setTheme'),
            settingRow('Ukuran huruf', 'Berlaku di seluruh aplikasi', settingSelect('setFont', 'font_size', d.settings.font_size, [['normal', 'Normal'], ['large', 'Besar']]), 'setFont'),
            resetButton
        ].join(''),
        ai: (d) => [
            settingBox('Nama panggilanmu', `<input id="setName" type="text" maxlength="25" data-setting="user_call_name" value="${esc(d.settings.user_call_name)}" placeholder="Misalnya: Budi"><p class="set-sub">Dipakai AI saat menyapamu</p>`, 'setName'),
            settingBox('Instruksi khusus', `<textarea id="setRules" rows="4" maxlength="1000" data-setting="custom_instructions" placeholder="Misalnya: pakai warna pastel dan bahasa santai">${esc(d.settings.custom_instructions)}</textarea><p class="set-sub">Berlaku untuk semua proyek, maksimal 1.000 karakter</p>`, 'setRules'),
            settingRow('Mode riset', 'Tanpa riset tidak memakai jatah riset', settingSelect('setResearch', 'research_mode', d.settings.research_mode, [['concise', 'Ringkas'], ['deep', 'Mendalam'], ['none', 'Tanpa riset']]), 'setResearch'),
            settingRow('Jelaskan hasil', 'AI menulis penjelasan setelah kode dibuat', `<input id="setExplain" type="checkbox" data-setting="explain_after_creation"${d.settings.explain_after_creation ? ' checked' : ''}>`, 'setExplain'),
            resetButton
        ].join(''),
    };

    async function openSettings(section = 'account') {
        const tabs = [['account', 'Akun'], ['appearance', 'Tampilan'], ['ai', 'AI']];
        modal(
            'Settings',
            `<div class="settings-nav" role="tablist" aria-label="Kategori pengaturan">${tabs.map(([key, label]) =>
                `<button class="btn" type="button" role="tab" id="setTab-${key}" aria-controls="setPanel" data-tab="${key}">${label}</button>`).join('')}
            </div>
            <section id="setPanel" class="settings-panel" role="tabpanel"><p class="mut">Memuat pengaturan...</p></section>
            <p id="setStatus" class="hint" role="status"></p>`,
            [{ t: 'Tutup', c: 'pri set-close' }]
        );
        const body = selectElement('#mb', false);
        const panel = selectElement('#setPanel', false);
        const status = selectElement('#setStatus', false);
        const say = (text, failed = false) => {
            status.textContent = text;
            status.classList.toggle('err', failed);
        };
        const show = (key) => {
            section = key;
            body.querySelectorAll('[data-tab]').forEach((tab) => {
                const active = tab.dataset.tab === key;
                tab.setAttribute('aria-selected', String(active));
                tab.tabIndex = active ? 0 : -1;
            });
            panel.setAttribute('aria-labelledby', 'setTab-' + key);
            if (settingsData) panel.replaceChildren(settingsPanels[key]);
        };
        show(section);

        const actions = {
            copy: async () => {
                try {
                    await navigator.clipboard.writeText(settingsData.id);
                    say('ID akun disalin.');
                } catch (_) {
                    say('ID akun: ' + settingsData.id); // browser menolak akses clipboard
                }
            },
            password: openPasswordForm,
            logout: async (button) => {
                button.disabled = true;
                try {
                    await api('POST', '/api/logout');
                    location.href = './authentication/login/';
                } catch (e) {
                    button.disabled = false;
                    say(errorMessage(e), true);
                }
            },
            delete: openDeleteForm,
            reset: () => confirmReset(section),
        };
        body.onclick = (event) => {
            const tab = event.target.closest('[data-tab]');
            const action = event.target.closest('[data-act]');
            if (tab) {
                say('');
                show(tab.dataset.tab);
            } else if (action) actions[action.dataset.act](action);
        };
        body.onkeydown = (event) => {
            const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
            if (!step || !event.target.dataset.tab) return;
            const index = tabs.findIndex(([key]) => key === section);
            show(tabs[(index + step + tabs.length) % tabs.length][0]);
            selectElement('#setTab-' + section, false).focus();
        };
        body.onchange = async (event) => {
            const field = event.target;
            const key = field.dataset.setting;
            if (!key) return;
            say('Menyimpan...');
            try {
                await saveSettings({ [key]: field.type === 'checkbox' ? field.checked : field.value });
                const saved = settingsData.settings[key];
                if (typeof saved === 'string') field.value = saved; // server bisa merapikan teks
                say('Tersimpan.');
            } catch (e) {
                renderSettings([section]); // kembali ke nilai yang tersimpan
                say(errorMessage(e) || 'Gagal menyimpan.', true);
            }
        };

        if (settingsData) return;
        const failed = await loadSettings(); // pemuatan awal gagal, coba sekali lagi
        if (!panel.isConnected) return;
        if (!failed) {
            show(section);
        } else {
            panel.innerHTML = '';
            say(errorMessage(failed) || 'Gagal memuat pengaturan.', true);
        }
    }

    // Jendela kecil di atas Settings. Batal selalu kembali ke tab asalnya.
    function settingsDialog(title, html, section, button) {
        modal(title, html + '<p id="setError" class="err" role="alert"></p>', [
            { t: 'Batal', f: () => { openSettings(section); return false; } },
            {
                t: button.t,
                c: button.c,
                f: async () => {
                    const error = selectElement('#setError', false);
                    const buttons = selectElement('#mf button', true);
                    error.textContent = '';
                    buttons.forEach((b) => (b.disabled = true));
                    try {
                        await button.f();
                    } catch (e) {
                        error.textContent = errorMessage(e);
                        buttons.forEach((b) => (b.disabled = false));
                    }
                    return false; // penutupan diatur oleh aksinya sendiri
                }
            }
        ]);
        const body = selectElement('#mb', false);
        body.onkeydown = (event) => {
            if (event.key !== 'Enter' || event.target.tagName !== 'INPUT') return;
            event.preventDefault();
            selectElement('#mf', false).lastChild.click();
        };
    }

    const passwordField = (id, label, auto) => `<div class="set-block"><label for="${id}">${label}</label><input id="${id}" type="password" maxlength="128" autocomplete="${auto}"></div>`;

    function openPasswordForm() {
        settingsDialog('Ganti password',
            passwordField('pwOld', 'Password lama', 'current-password') +
            passwordField('pwNew', 'Password baru', 'new-password') +
            passwordField('pwAgain', 'Ulangi password baru', 'new-password') +
            '<p class="hint">Minimal 8 karakter. Lupa password lama? Logout, lalu pilih Lupa Password.</p>',
            'account', {
                t: 'Simpan',
                c: 'pri',
                f: async () => {
                    const [old, next, again] = ['#pwOld', '#pwNew', '#pwAgain'].map((id) => selectElement(id, false).value);
                    if (!old) throw new Error('Isi password lama.');
                    if (next.length < 8) throw new Error('Password baru minimal 8 karakter.');
                    if (next !== again) throw new Error('Password baru tidak sama.');
                    await api('POST', '/api/account/password', { current_password: old, new_password: next });
                    closeM();
                    toast('Password diganti');
                }
            });
    }

    function openDeleteForm() {
        settingsDialog('Hapus akun?',
            '<p>Akun, semua proyek, chat, dan kode akan terhapus permanen. Ini tidak bisa dibatalkan.</p>' +
            passwordField('pwDelete', 'Masukkan password untuk melanjutkan', 'current-password'),
            'account', {
                t: 'Hapus permanen',
                c: 'dng',
                f: async () => {
                    const password = selectElement('#pwDelete', false).value;
                    if (!password) throw new Error('Isi password dulu.');
                    await api('POST', '/api/account/delete', { password });
                    try {
                        [themeStorageKey, fontStorageKey].forEach((key) => localStorage.removeItem(key));
                    } catch (_) {}
                    location.href = './authentication/login/?pesan=akun_dihapus';
                }
            });
    }

    function confirmReset(section) {
        const ai = section === 'ai';
        settingsDialog('Kembalikan ke default?',
            `<p>${ai ? 'Pengaturan AI, termasuk nama panggilan dan instruksi khusus,' : 'Tema dan ukuran huruf'} akan kembali ke awal. Proyek dan chat tidak berubah.</p>`,
            section, {
                t: 'Kembalikan',
                c: 'dng',
                f: async () => {
                    const d = await api('POST', '/api/settings/reset', { section });
                    applyAppearance(d.settings.theme, d.settings.font_size);
                    if (settingsData) settingsData.settings = d.settings;
                    renderSettings([section]);
                    openSettings(section);
                }
            });
    }

    selectElement('#sg', false).onclick = () => openSettings();

    /* fokus, tab, preview */
    const foc = (m) => {
        ui.focus = m;
        view();
    };
    selectElement('#fc', false).onclick = () => foc(ui.focus === 'chat' ? null : 'chat');
    selectElement('#fp', false).onclick = () => foc(ui.focus === 'prev' ? null : 'prev');
    selectElement('#tabs', false).onclick = (e) => {
        if (e.target.dataset.t) {
            ui.tab = e.target.dataset.t;
            view();
        }
    };
    async function showSource(p) {
        const code = p.code || (await loadResult(p));
        if (code) modal('Source Code', `<pre>${esc(code)}</pre>`, [{ t: 'Tutup', c: 'pri' }]);
        else toast('Kode tidak ditemukan.');
    }

    function exportCode(p) {
        if (!p.ver.length) return toast('Belum ada versi yang disimpan.');
        const options = [...p.ver].reverse().map((x) => `<option value="${x.n}">Versi ${x.n} · ${esc(x.time)}</option>`).join('');
        modal('Ekspor kode', `<label for="exv">Pilih versi</label><select id="exv">${options}</select><p id="exe" class="err" role="alert"></p>`, [
            { t: 'Batal' },
            {
                t: 'Unduh',
                c: 'pri',
                f: async () => {
                    const n = selectElement('#exv', false).value;
                    try {
                        const d = await api('GET', '/api/projects/' + p.id + '/versions/' + n);
                        const link = document.createElement('a');
                        link.href = URL.createObjectURL(new Blob([d.code], { type: 'text/html' }));
                        link.download = (p.projectName || 'project').replace(/[^\w.-]+/g, '-') + '-versi-' + n + '.html';
                        link.click();
                        setTimeout(() => URL.revokeObjectURL(link.href), 1000);
                    } catch (e) {
                        selectElement('#exe', false).textContent = errorMessage(e) || 'Gagal mengekspor kode.';
                        return false;
                    }
                }
            }
        ]);
    }

    function showVersions(p) {
        const v = p.ver;
        modal(
            'Riwayat versi',
            v.length
                ? [...v].reverse().map((x) => `<div class="v"><button aria-expanded="false"><span class="ar">▸</span> Versi ${x.n}</button><div class="d" hidden>${esc(x.time)}${x.sum ? '<br>' + esc(x.sum) : ''}<br><button class="btn" data-restore="${x.n}">Kembali ke versi ini</button></div></div>`).join('')
                : '<p class="mut">Belum ada versi yang disimpan.</p>',
            [{ t: 'Tutup', c: 'pri' }]
        );
        selectElement('#mb', false).onclick = (e) => {
            const rb = e.target.closest('[data-restore]');
            if (rb) {
                closeM();
                restore(Number(rb.dataset.restore), p);
                return;
            }
            const b = e.target.closest('.v>button');
            if (!b) return;
            const o = b.getAttribute('aria-expanded') === 'true';
            b.setAttribute('aria-expanded', !o);
            b.nextElementSibling.hidden = o;
        };
    }

    /* divider */
    const dv = selectElement('#div', false);
    const setW = (x) => {
        const r = selectElement('#panes', false).getBoundingClientRect();
        selectElement('#chatPane', false).style.flex = '0 0 ' + Math.max(280, Math.min(x, r.width - 300)) + 'px';
    };
    dv.onpointerdown = (e) => {
        dv.setPointerCapture(e.pointerId);
        dv.onpointermove = (m) => setW(m.clientX - selectElement('#panes', false).getBoundingClientRect().left);
    };
    dv.onpointerup = () => (dv.onpointermove = null);
    dv.onkeydown = (e) => {
        const w = selectElement('#chatPane', false).offsetWidth;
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
            const [d] = await Promise.all([api('GET', '/api/projects'), loadSettings()]);
            replaceProjects(d.projects || []);
            cur = P[0];
            if (!cur) throw new Error('Tidak ada proyek.');
            setSave('Saved');
            view();
            if (cur.hasResult) void loadResult(cur);
        } catch (e) {
            setSave('Failed, error: tidak ada koneksi');
            inline('load', 'Gagal memuat proyek: ' + (errorMessage(e) || 'server tidak dapat dihubungi.'), init);
        } finally {
            selectElement('#boot', false).style.display = 'none';
        }
    }
    init();
}
