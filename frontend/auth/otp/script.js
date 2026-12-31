// UI OTP WijakStudio. Tidak ada pembuatan, penyimpanan, atau validasi OTP di sini.
// Countdown hanya tampilan; backend tetap sumber kebenaran.

// ---------- API ----------
async function request(path, body) {
    const res = await fetch(path, {
        method: body ? 'POST' : 'GET',
        credentials: 'same-origin',
        headers: body ? { 'Content-Type': 'application/json' } : {},
        body: body ? JSON.stringify(body) : undefined,
    });
    // Sesi verifikasi habis, atau akun sudah terverifikasi: kembali ke login.
    if (res.status === 401 || res.status === 409) location.href = '../../authentication/login/';
    const data = await res.json().catch(() => ({}));
    return { ...data, message: data.message || data.error, ok: res.ok && data.ok === true };
}

const api = {
    status: () => request('/api/otp/status'),
    verify: (code) => request('/api/otp/verify', { code }),
    resend: () => request('/api/otp/resend', {}),
};

// ---------- Antarmuka ----------
const $ = (id) => document.getElementById(id);
const form = $('of');
const codeEl = $('code');
const submit = $('submit');
const resend = $('resend');
const msg = $('msg');

let busy = '';        // '', 'verify', atau 'resend'
let verified = false;
let expiresAt = 0;
let resendAt = 0;
let reset = false;     // true bila server menyatakan sesi ini untuk reset password

const secondsLeft = (at) => Math.max(0, Math.ceil((at - Date.now()) / 1000));
const clock = (s) => `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
const digits = (text) => text.replace(/\D/g, '').slice(0, 6);

function show(text, type = 'info') {
    msg.textContent = text;
    msg.dataset.type = type;
    msg.hidden = !text;
    if (type === 'error') codeEl.setAttribute('aria-invalid', 'true');
    else codeEl.removeAttribute('aria-invalid');
}

function render() {
    const ttl = secondsLeft(expiresAt);
    const wait = secondsLeft(resendAt);
    const expired = expiresAt > 0 && ttl === 0;

    $('exp').firstChild.textContent = expired ? 'Kode sudah kedaluwarsa. ' : 'Berlaku ';
    $('ttl').textContent = expired ? '' : expiresAt ? clock(ttl) : '--:--';
    $('exp').lastChild.textContent = expired ? 'Kirim ulang untuk kode baru.' : ' lagi';

    codeEl.disabled = verified;
    codeEl.readOnly = busy !== '';
    submit.disabled = verified || busy !== '' || expired || codeEl.value.length !== 6;
    submit.textContent = verified ? 'Terverifikasi' : busy === 'verify' ? 'Memverifikasi…' : 'Verifikasi kode';
    submit.setAttribute('aria-busy', String(busy === 'verify'));
    resend.disabled = verified || busy !== '' || wait > 0;
    resend.textContent = busy === 'resend' ? 'Mengirim…' : wait > 0 ? `Kirim ulang (${clock(wait)})` : 'Kirim ulang';
}

function applyPurpose(data) {
    reset = data.purpose === 'reset';
    if (!reset) return;
    document.title = 'Reset password · WijakStudio';
    $('ot').textContent = 'Reset password';
    $('note').hidden = false;
}

function applyTimers(data) {
    if (data.maskedEmail) $('mail').textContent = data.maskedEmail;
    if (data.expiresIn != null) expiresAt = Date.now() + data.expiresIn * 1000;
    if (data.resendIn != null) resendAt = Date.now() + data.resendIn * 1000;
}

async function run(kind, call, onDone) {
    if (busy || verified) return;
    busy = kind;
    show('');
    render();
    try {
        onDone(await call());
    } catch {
        show('Tidak bisa terhubung. Periksa koneksi lalu coba lagi.', 'error');
    }
    busy = '';
    render();
}

codeEl.addEventListener('input', () => {
    codeEl.value = digits(codeEl.value);
    show('');
    render();
});

// Paste ditangani sendiri agar "123 456" atau "123-456" tetap utuh.
codeEl.addEventListener('paste', (event) => {
    event.preventDefault();
    if (codeEl.readOnly) return;
    const pasted = digits(event.clipboardData.getData('text'));
    if (!pasted) return show('Teks yang ditempel tidak berisi angka.', 'error');
    const { value, selectionStart, selectionEnd } = codeEl;
    codeEl.value = pasted.length === 6
        ? pasted
        : digits(value.slice(0, selectionStart) + pasted + value.slice(selectionEnd));
    show('');
    render();
});

form.addEventListener('submit', (event) => {
    event.preventDefault();
    if (submit.disabled) return;
    run('verify', () => api.verify(codeEl.value), (data) => {
        if (data.ok) {
            verified = true;
            codeEl.value = '';
            show(data.message || 'Email terverifikasi.', 'success');
            const next = data.purpose === 'reset' ? '../../authentication/reset-password/' : '../../';
            setTimeout(() => { location.href = next; }, 1000);
        } else {
            show(data.message || 'Verifikasi gagal. Coba lagi.', 'error');
        }
    });
});

resend.addEventListener('click', () => {
    run('resend', api.resend, (data) => {
        applyTimers(data); // juga menerapkan resendIn saat dibatasi server
        if (!data.ok) return show(data.message || 'Kode belum bisa dikirim ulang.', 'error');
        codeEl.value = '';
        show(reset ? 'Jika email terdaftar, kode baru sudah dikirim.' : 'Kode baru sudah dikirim.');
    });
});

setInterval(render, 500);
render();
run('', api.status, (data) => {
    applyPurpose(data);
    applyTimers(data);
    if (!data.ok) show(data.message || 'Status verifikasi tidak bisa dimuat.', 'error');
    else if (!data.expiresIn) show('Belum ada kode aktif. Tekan Kirim ulang.');
});
