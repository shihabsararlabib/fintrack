// FinTrack — Event Handlers

import { currentMonth, setCurrentMonth } from './state.js';
import { api, formatMonthLabel, debounce, showToast } from './api.js';
import { populateCategorySelects, loadBudgets, loadCategoryBreakdown, loadTrend, refreshAll } from './ui.js';

// ---------------------------------------------------------------------------
// Month Navigation
// ---------------------------------------------------------------------------

function updateMonthLabel() {
    document.getElementById('current-month-label').textContent = formatMonthLabel(currentMonth);
}

function changeMonth(delta) {
    const [y, m] = currentMonth.split('-').map(Number);
    const d = new Date(y, m - 1 + delta, 1);
    setCurrentMonth(d.toISOString().slice(0, 7));
    updateMonthLabel();
    refreshAll();
}

export { updateMonthLabel };

// ---------------------------------------------------------------------------
// CSV Upload
// ---------------------------------------------------------------------------

async function uploadCSV(file) {
    const resultEl = document.getElementById('csv-result');
    const formData = new FormData();
    formData.append('file', file);

    try {
        const res = await fetch('/api/import/csv', {
            method: 'POST',
            body: formData,
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'Import failed');

        resultEl.className = 'csv-result success';
        resultEl.textContent = `✅ Successfully imported ${data.imported} of ${data.total} transactions`;
        resultEl.style.display = 'block';
        refreshAll();
    } catch (err) {
        resultEl.className = 'csv-result error';
        resultEl.textContent = `❌ ${err.message}`;
        resultEl.style.display = 'block';
    }
}

// ---------------------------------------------------------------------------
// Event Wiring
// ---------------------------------------------------------------------------

export function setupEvents() {
    // Month navigation
    document.getElementById('prev-month').addEventListener('click', () => changeMonth(-1));
    document.getElementById('next-month').addEventListener('click', () => changeMonth(1));

    // Add transaction modal
    const modalOverlay = document.getElementById('modal-overlay');
    document.getElementById('btn-add-transaction').addEventListener('click', () => {
        document.getElementById('txn-date').value = new Date().toISOString().slice(0, 10);
        modalOverlay.style.display = 'flex';
    });
    document.getElementById('modal-close').addEventListener('click', () => {
        modalOverlay.style.display = 'none';
    });
    modalOverlay.addEventListener('click', (e) => {
        if (e.target === modalOverlay) modalOverlay.style.display = 'none';
    });

    // Type toggle
    document.querySelectorAll('.type-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.type-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            populateCategorySelects();
        });
    });

    // Transaction form submit
    document.getElementById('form-transaction').addEventListener('submit', async (e) => {
        e.preventDefault();
        const typeBtn = document.querySelector('.type-btn.active');
        const txn = {
            type: typeBtn.dataset.type,
            amount: parseFloat(document.getElementById('txn-amount').value),
            category_id: parseInt(document.getElementById('txn-category').value, 10),
            date: document.getElementById('txn-date').value,
            description: document.getElementById('txn-description').value,
        };
        try {
            await api('/api/transactions', {
                method: 'POST',
                body: JSON.stringify(txn),
            });
            modalOverlay.style.display = 'none';
            document.getElementById('form-transaction').reset();
            document.querySelectorAll('.type-btn').forEach(b => b.classList.remove('active'));
            document.querySelector('.type-btn[data-type="expense"]').classList.add('active');
            populateCategorySelects();
            refreshAll();
        } catch (err) {
            showToast('Error: ' + err.message, 'error');
        }
    });

    // Delete transaction
    document.getElementById('transactions-body').addEventListener('click', async (e) => {
        const btn = e.target.closest('.btn-delete-txn');
        if (!btn) return;
        if (!confirm('Delete this transaction?')) return;
        try {
            await api(`/api/transactions/${btn.dataset.id}`, { method: 'DELETE' });
            refreshAll();
        } catch (err) {
            showToast('Error: ' + err.message, 'error');
        }
    });

    // Budget modal
    const budgetOverlay = document.getElementById('budget-modal-overlay');
    document.getElementById('btn-add-budget').addEventListener('click', () => {
        budgetOverlay.style.display = 'flex';
    });
    document.getElementById('budget-modal-close').addEventListener('click', () => {
        budgetOverlay.style.display = 'none';
    });
    budgetOverlay.addEventListener('click', (e) => {
        if (e.target === budgetOverlay) budgetOverlay.style.display = 'none';
    });

    document.getElementById('form-budget').addEventListener('submit', async (e) => {
        e.preventDefault();
        const budget = {
            category_id: parseInt(document.getElementById('budget-category').value, 10),
            monthly_limit: parseFloat(document.getElementById('budget-limit').value),
            month: currentMonth,
        };
        try {
            await api('/api/budgets', {
                method: 'POST',
                body: JSON.stringify(budget),
            });
            budgetOverlay.style.display = 'none';
            document.getElementById('form-budget').reset();
            loadBudgets();
        } catch (err) {
            showToast('Error: ' + err.message, 'error');
        }
    });

    // CSV import modal
    const csvOverlay = document.getElementById('csv-modal-overlay');
    document.getElementById('btn-import-csv').addEventListener('click', () => {
        document.getElementById('csv-result').style.display = 'none';
        csvOverlay.style.display = 'flex';
    });
    document.getElementById('csv-modal-close').addEventListener('click', () => {
        csvOverlay.style.display = 'none';
    });
    csvOverlay.addEventListener('click', (e) => {
        if (e.target === csvOverlay) csvOverlay.style.display = 'none';
    });

    // Drag and drop
    const dropZone = document.getElementById('csv-drop-zone');
    const fileInput = document.getElementById('csv-file-input');

    dropZone.addEventListener('click', () => fileInput.click());
    dropZone.addEventListener('dragover', (e) => {
        e.preventDefault();
        dropZone.classList.add('drag-over');
    });
    dropZone.addEventListener('dragleave', () => {
        dropZone.classList.remove('drag-over');
    });
    dropZone.addEventListener('drop', (e) => {
        e.preventDefault();
        dropZone.classList.remove('drag-over');
        if (e.dataTransfer.files.length) uploadCSV(e.dataTransfer.files[0]);
    });
    fileInput.addEventListener('change', () => {
        if (fileInput.files.length) uploadCSV(fileInput.files[0]);
    });

    // Responsive chart resize
    window.addEventListener('resize', debounce(() => {
        loadCategoryBreakdown();
        loadTrend();
    }, 300));
}
