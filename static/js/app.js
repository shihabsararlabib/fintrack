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

async function init() {
    updateMonthLabel();
    await loadCategories();
    setupEvents();
    refreshAll();
}

document.addEventListener('DOMContentLoaded', init);
