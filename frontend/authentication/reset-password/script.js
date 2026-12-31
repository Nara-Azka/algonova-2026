// Reset password: email -> OTP (auth/otp) -> password baru. Server yang menentukan langkahnya.
const $ = (id) => document.getElementById(id);
const emailForm = $('ef');
const passwordForm = $('pf');
let expiresAt = 0;

async function request(path, body) {
    const res = await fetch(path, {
        method: body ? 'POST' : 'GET',
        credentials: 'same-origin',
        headers: body ? { 'Content-Type': 'application/json' } : {},
        body: body ? JSON.stringify(body) : undefined,
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
        throw Object.assign(new Error(data.error || data.message || 'Permintaan gagal. Coba lagi.'), { status: res.status });
    }
    return data;
}

function showError(text) {
    $('re').textContent = text;
    $('re').hidden = !text;
}

// Menampilkan atau menghapus pesan di bawah satu isian. Mengembalikan true bila valid.
function check(id, text) {
    $(id + '-e').textContent = text;
    $(id + '-e').hidden = !text;
    if (text) $(id).setAttribute('aria-invalid', 'true');
    else $(id).removeAttribute('aria-invalid');
    return !text;
}

function showStep(verified) {
    emailForm.hidden = verified;
    passwordForm.hidden = !verified;
    $(verified ? 'password' : 'email').focus();
}

function expire(text) {
    expiresAt = 0;
    passwordForm.reset();
    showStep(false);
    showError(text);
}

async function submitForm(form, busyText, action) {
    const button = form.querySelector('.pri');
    const label = button.textContent;
    showError('');
    button.disabled = true;
    button.textContent = busyText;
    try {
        await action();
    } catch (err) {
        if (err.status === 401) expire(err.message);
        else showError(err.status ? err.message : 'Tidak bisa terhubung. Periksa koneksi lalu coba lagi.');
        button.disabled = false;
        button.textContent = label;
    }
}

emailForm.addEventListener('submit', (event) => {
    event.preventDefault();
    const email = $('email').value.trim();
    const problem = !email ? 'Email wajib diisi.'
        : !email.includes('@') ? 'Masukkan email, bukan username.'
        : !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) ? 'Masukkan alamat email yang valid.' : '';
    if (!check('email', problem)) return $('email').focus();
    submitForm(emailForm, 'Memproses…', async () => {
        await request('/api/password/forgot', { email });
        location.href = '../../auth/otp/';
    });
});

passwordForm.addEventListener('submit', (event) => {
    event.preventDefault();
    const password = $('password').value;
    const okPassword = check('password', password.length < 8 ? 'Password minimal 8 karakter.' : '');
    const okConfirm = check('confirm', password !== $('confirm').value ? 'Password tidak sama.' : '');
    if (!okPassword || !okConfirm) return $(okPassword ? 'confirm' : 'password').focus();
    submitForm(passwordForm, 'Menyimpan…', async () => {
        await request('/api/password/reset', { password });
        location.href = '../login/?pesan=password_diganti';
    });
});

['email', 'password', 'confirm'].forEach((id) => $(id).addEventListener('input', () => check(id, '')));

$('pt').addEventListener('click', () => {
    const show = $('password').type === 'password';
    $('password').type = $('confirm').type = show ? 'text' : 'password';
    $('pt').setAttribute('aria-pressed', String(show));
    $('pt').textContent = show ? 'Sembunyikan' : 'Tampilkan';
});

setInterval(() => {
    if (!expiresAt) return;
    const left = Math.max(0, Math.ceil((expiresAt - Date.now()) / 1000));
    $('left').textContent = `${String(Math.floor(left / 60)).padStart(2, '0')}:${String(left % 60).padStart(2, '0')}`;
    if (!left) expire('Waktu 3 menit sudah habis. Ulangi dari awal.');
}, 500);

request('/api/password/reset').then((data) => {
    if (data.verified) expiresAt = Date.now() + data.expiresIn * 1000;
    showStep(!!data.verified);
}).catch((err) => {
    showStep(false);
    showError(err.status ? err.message : 'Tidak bisa terhubung. Periksa koneksi lalu coba lagi.');
});
