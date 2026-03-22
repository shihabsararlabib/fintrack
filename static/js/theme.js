/**
 * FinTrack — Theme Manager
 * 
 * Loaded synchronously in `<head>` to prevent Flash of Unstyled Content (FOUC).
 */

(function() {
    const savedTheme = localStorage.getItem('fintrack_theme') || 'dark';
    document.documentElement.setAttribute('data-theme', savedTheme);

    // Global helper exposed to window for inline onchange handlers
    window.setTheme = function(themeName) {
        document.documentElement.setAttribute('data-theme', themeName);
        localStorage.setItem('fintrack_theme', themeName);
        
        // Optional: trigger chart redraw if currently on dashboard
        if (typeof window.dispatchEvent === 'function') {
            window.dispatchEvent(new Event('themeChanged'));
        }
    };

    // Auto-update any theme pickers once the DOM is ready
    document.addEventListener('DOMContentLoaded', () => {
        document.querySelectorAll('.theme-picker').forEach(select => {
            select.value = savedTheme;
        });
    });
})();
