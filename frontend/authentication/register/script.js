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
        // Jika fetch gagal, tinggal biarkan halaman register tampil.
    }
})();

const usernameEl = document.getElementById('username');
const emailEl = document.getElementById('email');
const passwordEl = document.getElementById('password');
const usernameErr = document.getElementById('username-e');
const emailErr = document.getElementById('email-e');
const passwordErr = document.getElementById('password-e');
const formErr = document.getElementById('re');
const ptog = document.getElementById('pt');
const submit = document.getElementById('submit');


const errorMessage = (err) => String(err).replace(/^Error:\s*/, '');
const showError = (field, messageEl, text) => {
    const value = (field && field.value) || '';
    const invalid = !value.trim();
    const isPassword = field === passwordEl;
    const isUsername = field === usernameEl;
    const minLen = isPassword ? 8 : 0;

    if (!text) {
        if (invalid) {
            if (isPassword) text = 'Password minimal 8 karakter.';
            else if (isUsername) text = 'Username wajib diisi.';
            else text = 'Email wajib diisi.';
        } else if (isPassword && value.length < minLen) {
            text = 'Password minimal 8 karakter.';
        } else if (isUsername && value.trim().length > 25) {
            text = 'Username maksimal 25 karakter.';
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
    if (field === usernameEl || field === emailEl || field === passwordEl) {
        const helpId = field === usernameEl ? 'username-h' : (field === emailEl ? 'email-h' : 'password-h');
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
            showError(field, messageEl, 'Username wajib diisi.');
            return false;
        }
        if (field.value.trim().length > 25) {
            showError(field, messageEl, 'Username maksimal 25 karakter.');
            return false;
        }
        showError(field, messageEl, null);
        return true;
    }

    if (field === emailEl) {
        if (!field.value.trim()) {
            showError(field, messageEl, 'Email wajib diisi.');
            return false;
        }
        if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(field.value.trim())) {
            showError(field, messageEl, 'Masukkan alamat email yang valid.');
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
    const usernameOk = validateField(usernameEl, usernameErr);
    const emailOk = validateField(emailEl, emailErr);
    const passwordOk = validateField(passwordEl, passwordErr);

    if (!usernameOk || !emailOk || !passwordOk) {
        if (formErr) {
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

emailEl.addEventListener('input', () => {
    if (emailErr.hidden === false) {
        validateField(emailEl, emailErr);
    }
});

passwordEl.addEventListener('input', () => {
    if (passwordErr.hidden === false) {
        validateField(passwordEl, passwordErr);
    }
});

usernameEl.addEventListener('blur', () => validateField(usernameEl, usernameErr));
emailEl.addEventListener('blur', () => validateField(emailEl, emailErr));
passwordEl.addEventListener('blur', () => validateField(passwordEl, passwordErr));

document.getElementById('rf').addEventListener('submit', async (e) => {
    e.preventDefault();
    validateField(emailEl, emailErr);
    validateField(passwordEl, passwordErr);

    if (!validateForm()) {
        const firstInvalid = document.querySelector('#rf input[aria-invalid="true"]') || emailEl;
        firstInvalid.focus();
        return;
    }

    submit.disabled = true;
    submit.textContent = 'Membuat akun...';
    if (formErr) formErr.hidden = true;

    const username = usernameEl.value.trim();
    const email = emailEl.value.trim();
    const password = passwordEl.value;

    try {
        const res = await fetch('/api/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, email, password })
        });
        const data = await res.json().catch(() => null);
        if (res.status === 409 && data && String(data.code).startsWith('email_')) {
            window.location.href = '../login/?pesan=' + data.code;
            return;
        }
        if (!res.ok) {
            throw new Error((data && data.error) || 'Gagal membuat akun.');
        }

        window.location.href = '../../auth/otp/';
    } catch (err) {
        if (formErr) {
            formErr.hidden = false;
            formErr.textContent = errorMessage(err) || 'Gagal membuat akun.';
        }
        submit.disabled = false;
        submit.textContent = 'Buat akun';
    }
});

ptog.addEventListener('click', () => {
    const isShown = passwordEl.type === 'text';
    passwordEl.type = isShown ? 'password' : 'text';
    ptog.setAttribute('aria-pressed', String(isShown ? 'false' : 'true'));
    ptog.textContent = isShown ? 'Tampilkan' : 'Sembunyikan';
    ptog.setAttribute('aria-label', isShown ? 'Tampilkan password' : 'Sembunyikan password');
});

document.querySelectorAll('[data-login]').forEach((a) => {
    a.addEventListener('click', (e) => {
        const target = a.getAttribute('href');
        if (target) {
            window.location.href = target;
        }
    });
});
