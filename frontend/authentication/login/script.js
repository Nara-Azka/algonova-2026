// Percobaan redirect otomatis berdasarkan session sebelum DOMContentLoaded.
(async function checkSessionRedirect() {
    try {
        const res = await fetch('/api/check_session');
        if (!res.ok) return;
        const data = await res.json();
        if (data && data.needsVerification) {
            window.location.href = '../../auth/otp/';
            return;
        }
        if (data && data.hasSession) {
            await fetch('/api/refresh', { method: 'POST' });
            window.location.href = '../../';
            return;
        }
    } catch (err) {
        // Jika fetch gagal, tinggal biarkan halaman login tampil.
    }
})();

const usernameEl = document.getElementById('username');
const passwordEl = document.getElementById('password');
const usernameErr = document.getElementById('username-e');
const passwordErr = document.getElementById('password-e');
const formErr = document.getElementById('le');
const ptog = document.getElementById('pt');
const submit = document.getElementById('submit');

// Pesan setelah dialihkan dari halaman daftar.
const pesan = {
    email_terdaftar: 'Email sudah terdaftar. Silakan masuk.',
    email_belum_verif: 'Email sudah terdaftar tapi belum diverifikasi. Masuk untuk memasukkan kode OTP.',
    akun_dihapus: 'Akunmu sudah dihapus.',
    password_diganti: 'Password berhasil diganti. Silakan masuk dengan password baru.',
}[new URLSearchParams(window.location.search).get('pesan')];
if (pesan && formErr) {
    formErr.textContent = pesan;
    formErr.classList.toggle('ok', /password_diganti|akun_dihapus/.test(window.location.search));
    formErr.hidden = false;
}


// Cegah pesan validasi muncul (dan menggeser tautan) tepat saat tautan ditekan.
document.getElementById('forgot').addEventListener('mousedown', (e) => e.preventDefault());

const errorMessage = (err) => String(err).replace(/^Error:\s*/, '');
const showError = (field, messageEl, text) => {
    const value = (field && field.value) || '';
    const invalid = !value.trim();
    const isPassword = field === passwordEl;
    const minLen = isPassword ? 8 : 0;

    if (!text) {
        if (invalid) {
            text = isPassword ? 'Password minimal 8 karakter.' : 'Username atau email wajib diisi.';
        } else if (isPassword && value.length < minLen) {
            text = 'Password minimal 8 karakter.';
        }
    }

    if (text) {
        messageEl.hidden = false;
        messageEl.textContent = text;
        field.setAttribute('aria-invalid', 'true');
        field.setAttribute('aria-describedby', getAriaDescribedBy(field, messageEl));
        if (formErr) formErr.hidden = true;
    } else {
        messageEl.hidden = true;
        messageEl.textContent = '';
        field.removeAttribute('aria-invalid');
        field.setAttribute('aria-describedby', getAriaDescribedBy(field, null, messageEl));
        if (formErr) formErr.hidden = true;
    }
};

const getAriaDescribedBy = (field, messageEl, keepHelp) => {
    const ids = [];
    if (field === usernameEl || field === passwordEl) {
        const helpId = field === usernameEl ? 'username-h' : 'password-h';
        if (keepHelp && document.getElementById(helpId)) {
            ids.push(helpId);
        }
    }
    if (messageEl && !messageEl.hidden && messageEl.id) {
        ids.push(messageEl.id);
    }
    return ids.join(' ') || '';
};

const validateField = (field, messageEl) => {
    if (field === usernameEl) {
        if (!field.value.trim()) {
            showError(field, messageEl, 'Username atau email wajib diisi.');
            return false;
        }
        showError(field, messageEl, null);
        return true;
    }

    if (field === passwordEl) {
        if (!field.value) {
            showError(field, messageEl, 'Password wajib diisi.');
            return false;
        }
        if (field.value.length < 8) {
            showError(field, messageEl, 'Password minimal 8 karakter.');
            return false;
        }
        showError(field, messageEl, null);
        return true;
    }

    return true;
};

const validateForm = () => {
    const emailOk = validateField(usernameEl, usernameErr);
    const passwordOk = validateField(passwordEl, passwordErr);

    if (!emailOk || !passwordOk) {
        if (formErr) {
            formErr.classList.remove('ok');
            formErr.hidden = false;
            formErr.textContent = 'Harap perbaiki bagian yang sedang bermasalah.';
            formErr.focus();
        }
        return false;
    }

    if (formErr) formErr.hidden = true;
    return true;
};

usernameEl.addEventListener('input', () => {
    if (usernameErr.hidden === false) {
        validateField(usernameEl, usernameErr);
    }
});

passwordEl.addEventListener('input', () => {
    if (passwordErr.hidden === false) {
        validateField(passwordEl, passwordErr);
    }
});

usernameEl.addEventListener('blur', () => validateField(usernameEl, usernameErr));
passwordEl.addEventListener('blur', () => validateField(passwordEl, passwordErr));

document.getElementById('lf').addEventListener('submit', async (e) => {
    e.preventDefault();
    validateField(usernameEl, usernameErr);
    validateField(passwordEl, passwordErr);

    if (!validateForm()) {
        const firstInvalid = document.querySelector('#lf input[aria-invalid="true"]') || usernameEl;
        firstInvalid.focus();
        return;
    }

    submit.disabled = true;
    submit.textContent = 'Memproses...';
    if (formErr) {
        formErr.classList.remove('ok');
        formErr.hidden = true;
        formErr.textContent = '';
    }

    try {
        const res = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                username: usernameEl.value.trim(),
                password: passwordEl.value
            })
        });
        const data = await res.json().catch(() => null);
        if (!res.ok) {
            throw new Error((data && data.error) || 'Username/email atau password salah.');
        }
        window.location.href = data && data.needsVerification ? '../../auth/otp/' : '../../';
    } catch (err) {
        if (formErr) {
            formErr.hidden = false;
            formErr.textContent = errorMessage(err) || 'Username/email atau password salah.';
        }
        submit.disabled = false;
        submit.textContent = 'Masuk';
    }
});

ptog.addEventListener('click', () => {
    const isShown = passwordEl.type === 'text';
    passwordEl.type = isShown ? 'password' : 'text';
    ptog.setAttribute('aria-pressed', String(isShown ? 'false' : 'true'));
    ptog.textContent = isShown ? 'Tampilkan' : 'Sembunyikan';
    ptog.setAttribute('aria-label', isShown ? 'Tampilkan password' : 'Sembunyikan password');
});

document.querySelectorAll('[data-register]').forEach((a) => {
    a.addEventListener('click', (e) => {
        const target = a.getAttribute('href');
        if (target) {
            window.location.href = target;
        }
    });
});
