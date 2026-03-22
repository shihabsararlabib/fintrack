// FinTrack — Login & Register logic

document.addEventListener('DOMContentLoaded', () => {
    const urlParams = new URLSearchParams(window.location.search);
    let isRegister = urlParams.get('action') === 'register';

    const titleEl = document.getElementById('auth-title');
    const subtitleEl = document.getElementById('auth-subtitle');
    const btnSubmit = document.getElementById('btn-submit');
    const switchText = document.getElementById('auth-switch-text');
    const switchLink = document.getElementById('auth-switch-link');
    const errorMsg = document.getElementById('auth-error');
    const form = document.getElementById('auth-form');

    function updateUI() {
        if (isRegister) {
            titleEl.textContent = 'Create an account';
            subtitleEl.textContent = 'Start tracking your finances today.';
            btnSubmit.textContent = 'Sign Up';
            switchText.innerHTML = `Already have an account? <a href="#" id="auth-switch-link">Log in</a>`;
        } else {
            titleEl.textContent = 'Welcome back';
            subtitleEl.textContent = 'Enter your details to access your dashboard.';
            btnSubmit.textContent = 'Log In';
            switchText.innerHTML = `Don't have an account? <a href="#" id="auth-switch-link">Sign up</a>`;
        }
        
        document.getElementById('auth-switch-link').addEventListener('click', (e) => {
            e.preventDefault();
            isRegister = !isRegister;
            errorMsg.style.display = 'none';
            updateUI();
        });
    }

    updateUI();

    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = document.getElementById('username').value.trim();
        const password = document.getElementById('password').value;

        errorMsg.style.display = 'none';
        const endpoint = isRegister ? '/api/auth/register' : '/api/auth/login';

        try {
            const res = await fetch(endpoint, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });
            const data = await res.json();

            if (!res.ok) {
                throw new Error(data.error || 'Authentication failed');
            }

            // Success! Redirect to dashboard
            window.location.href = '/dashboard';
        } catch (err) {
            errorMsg.textContent = err.message;
            errorMsg.style.display = 'block';
            
            // basic shake animation
            errorMsg.style.animation = 'none';
            errorMsg.offsetHeight; // trigger reflow
            errorMsg.style.animation = 'shake 0.4s';
        }
    });
});

// Add shake animation to document if not present
if (!document.getElementById('shake-keyframes')) {
    const style = document.createElement('style');
    style.id = 'shake-keyframes';
    style.innerHTML = `
        @keyframes shake {
            0%, 100% { transform: translateX(0); }
            20%, 60% { transform: translateX(-5px); }
            40%, 80% { transform: translateX(5px); }
        }
    `;
    document.head.appendChild(style);
}
