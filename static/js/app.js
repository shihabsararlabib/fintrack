// FinTrack — Application Entry Point

import { setCategories } from './state.js';
import { api } from './api.js';
import { populateCategorySelects, refreshAll } from './ui.js';
import { setupEvents, updateMonthLabel } from './events.js';

async function loadCategories() {
    const cats = await api('/api/categories');
    setCategories(cats);
    populateCategorySelects();
}

async function verifySession() {
    try {
        const res = await fetch('/api/auth/me');
        if (!res.ok) {
            window.location.replace('/login.html');
            return false;
        }
        return true;
    } catch {
        window.location.replace('/login.html');
        return false;
    }
}

async function init() {
    const isAuthed = await verifySession();
    if (!isAuthed) return;

    updateMonthLabel();
    await loadCategories();
    setupEvents();
    refreshAll();
}

document.addEventListener('DOMContentLoaded', init);
