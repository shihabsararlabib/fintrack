// FinTrack — UI Data Loading & DOM Rendering

import { currentMonth, categories } from './state.js';
import { api, formatCurrency, escapeHtml } from './api.js';
import { drawDonutChart, drawTrendChart } from './charts.js';

// ---------------------------------------------------------------------------
// Animated value transitions
// ---------------------------------------------------------------------------

function animateValue(id, target, formatter) {
    const el = document.getElementById(id);
    const start = parseFloat(el.dataset.current || '0');
    el.dataset.current = target;
    const duration = 600;
    const startTime = performance.now();

    function tick(now) {
        const elapsed = now - startTime;
        const progress = Math.min(elapsed / duration, 1);
        const ease = 1 - Math.pow(1 - progress, 3); // ease-out cubic
        const val = start + (target - start) * ease;
        el.textContent = formatter(val);
        if (progress < 1) requestAnimationFrame(tick);
    }
    requestAnimationFrame(tick);
}

// ---------------------------------------------------------------------------
// Category Select Population
// ---------------------------------------------------------------------------

export function populateCategorySelects() {
    const txnSelect = document.getElementById('txn-category');
    const budgetSelect = document.getElementById('budget-category');

    const typeBtn = document.querySelector('.type-btn.active');
    const activeType = typeBtn ? typeBtn.dataset.type : 'expense';

    // Transaction category select — filter by active type
    txnSelect.innerHTML = '';
    categories
        .filter(c => c.type === activeType)
        .forEach(c => {
            const opt = document.createElement('option');
            opt.value = c.id;
            opt.textContent = `${c.icon} ${c.name}`;
            txnSelect.appendChild(opt);
        });

    // Budget category select — expense only
    budgetSelect.innerHTML = '';
    categories
        .filter(c => c.type === 'expense')
        .forEach(c => {
            const opt = document.createElement('option');
            opt.value = c.id;
            opt.textContent = `${c.icon} ${c.name}`;
            budgetSelect.appendChild(opt);
        });
}

// ---------------------------------------------------------------------------
// Data Loaders
// ---------------------------------------------------------------------------

export async function loadSummary() {
    const s = await api(`/api/analytics/summary?month=${currentMonth}`);
    animateValue('stat-income', s.total_income, formatCurrency);
    animateValue('stat-expense', s.total_expense, formatCurrency);
    animateValue('stat-balance', s.net_balance, formatCurrency);
    animateValue('stat-savings', s.savings_rate, v => `${v.toFixed(1)}%`);
}

export async function loadTransactions() {
    const txns = await api(`/api/transactions?month=${currentMonth}`);
    const tbody = document.getElementById('transactions-body');
    const emptyEl = document.getElementById('transactions-empty');
    const tableEl = document.getElementById('transactions-table');

    if (!txns || txns.length === 0) {
        tbody.innerHTML = '';
        tableEl.style.display = 'none';
        emptyEl.style.display = 'block';
        return;
    }
    tableEl.style.display = '';
    emptyEl.style.display = 'none';

    tbody.innerHTML = txns.map(t => `
        <tr>
            <td class="txn-date">${t.date}</td>
            <td class="txn-desc">${escapeHtml(t.description || '—')}</td>
            <td><span class="txn-category">${escapeHtml(t.category)}</span></td>
            <td><span class="txn-type ${t.type}">${t.type}</span></td>
            <td class="txn-amount ${t.type}">${t.type === 'expense' ? '−' : '+'}${formatCurrency(t.amount)}</td>
            <td><button class="btn-delete-txn" data-id="${t.id}" title="Delete">🗑️</button></td>
        </tr>
    `).join('');
}

export async function loadCategoryBreakdown() {
    const data = await api(`/api/analytics/by-category?month=${currentMonth}`);
    const canvas = document.getElementById('donut-chart');
    const legend = document.getElementById('donut-legend');
    const emptyEl = document.getElementById('donut-empty');

    if (!data || data.length === 0) {
        canvas.style.display = 'none';
        legend.style.display = 'none';
        emptyEl.style.display = 'block';
        return;
    }
    canvas.style.display = '';
    legend.style.display = '';
    emptyEl.style.display = 'none';

    drawDonutChart(canvas, data);

    legend.innerHTML = data.map(item => `
        <div class="legend-item">
            <span class="legend-dot" style="background:${item.color}"></span>
            <span class="legend-label">${item.icon} ${escapeHtml(item.category)}</span>
            <span class="legend-value">${item.percentage.toFixed(0)}%</span>
        </div>
    `).join('');
}

export async function loadTrend() {
    const data = await api(`/api/analytics/trend?month=${currentMonth}`);
    const canvas = document.getElementById('trend-chart');
    const emptyEl = document.getElementById('trend-empty');

    if (!data || data.length === 0) {
        canvas.style.display = 'none';
        emptyEl.style.display = 'block';
        return;
    }
    canvas.style.display = '';
    emptyEl.style.display = 'none';

    drawTrendChart(canvas, data);
}

export async function loadBudgets() {
    const data = await api(`/api/budgets?month=${currentMonth}`);
    const list = document.getElementById('budgets-list');
    const emptyEl = document.getElementById('budgets-empty');

    if (!data || data.length === 0) {
        list.innerHTML = '';
        list.appendChild(emptyEl);
        emptyEl.style.display = 'block';
        return;
    }
    emptyEl.style.display = 'none';

    list.innerHTML = data.map(b => {
        const pct = b.monthly_limit > 0 ? Math.min((b.spent / b.monthly_limit) * 100, 100) : 0;
        let barClass = '';
        if (pct >= 90) barClass = 'danger';
        else if (pct >= 70) barClass = 'warning';
        return `
            <div class="budget-item">
                <div class="budget-item-header">
                    <span class="budget-category">${escapeHtml(b.category)}</span>
                    <span class="budget-amounts">${formatCurrency(b.spent)} / ${formatCurrency(b.monthly_limit)}</span>
                </div>
                <div class="budget-bar">
                    <div class="budget-bar-fill ${barClass}" style="width: ${pct}%"></div>
                </div>
            </div>
        `;
    }).join('');
}

export function refreshAll() {
    loadSummary();
    loadTransactions();
    loadCategoryBreakdown();
    loadTrend();
    loadBudgets();
}
