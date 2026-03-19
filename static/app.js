// FinTrack — Dashboard Application Logic

(function () {
    'use strict';

    // ---------------------------------------------------------------------------
    // State
    // ---------------------------------------------------------------------------
    let currentMonth = new Date().toISOString().slice(0, 7); // YYYY-MM
    let categories = [];

    const MONTH_NAMES = [
        'January', 'February', 'March', 'April', 'May', 'June',
        'July', 'August', 'September', 'October', 'November', 'December'
    ];

    // ---------------------------------------------------------------------------
    // API helpers
    // ---------------------------------------------------------------------------
    async function api(path, opts = {}) {
        const res = await fetch(path, {
            headers: { 'Content-Type': 'application/json', ...opts.headers },
            ...opts,
        });
        if (!res.ok) {
            const err = await res.json().catch(() => ({ error: res.statusText }));
            throw new Error(err.error || 'Request failed');
        }
        return res.json();
    }

    // ---------------------------------------------------------------------------
    // Formatting
    // ---------------------------------------------------------------------------
    function formatCurrency(n) {
        return '$' + Number(n).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
    }

    function formatMonthLabel(ym) {
        const [y, m] = ym.split('-');
        return `${MONTH_NAMES[parseInt(m, 10) - 1]} ${y}`;
    }

    function shortMonth(ym) {
        const [, m] = ym.split('-');
        return MONTH_NAMES[parseInt(m, 10) - 1].slice(0, 3);
    }

    // ---------------------------------------------------------------------------
    // Month navigation
    // ---------------------------------------------------------------------------
    function updateMonthLabel() {
        document.getElementById('current-month-label').textContent = formatMonthLabel(currentMonth);
    }

    function changeMonth(delta) {
        const [y, m] = currentMonth.split('-').map(Number);
        const d = new Date(y, m - 1 + delta, 1);
        currentMonth = d.toISOString().slice(0, 7);
        updateMonthLabel();
        refreshAll();
    }

    // ---------------------------------------------------------------------------
    // Data loading
    // ---------------------------------------------------------------------------
    async function loadCategories() {
        categories = await api('/api/categories');
        populateCategorySelects();
    }

    function populateCategorySelects() {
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

    async function loadSummary() {
        const s = await api(`/api/analytics/summary?month=${currentMonth}`);
        animateValue('stat-income', s.total_income, formatCurrency);
        animateValue('stat-expense', s.total_expense, formatCurrency);
        animateValue('stat-balance', s.net_balance, formatCurrency);
        animateValue('stat-savings', s.savings_rate, v => `${v.toFixed(1)}%`);
    }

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

    async function loadTransactions() {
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

    function escapeHtml(s) {
        const div = document.createElement('div');
        div.textContent = s;
        return div.innerHTML;
    }

    async function loadCategoryBreakdown() {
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

    async function loadTrend() {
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

    async function loadBudgets() {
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

    function refreshAll() {
        loadSummary();
        loadTransactions();
        loadCategoryBreakdown();
        loadTrend();
        loadBudgets();
    }

    // ---------------------------------------------------------------------------
    // Donut Chart (Canvas)
    // ---------------------------------------------------------------------------
    function drawDonutChart(canvas, data) {
        const dpr = window.devicePixelRatio || 1;
        const size = 280;
        canvas.width = size * dpr;
        canvas.height = size * dpr;
        canvas.style.width = size + 'px';
        canvas.style.height = size + 'px';

        const ctx = canvas.getContext('2d');
        ctx.scale(dpr, dpr);
        ctx.clearRect(0, 0, size, size);

        const cx = size / 2;
        const cy = size / 2;
        const outerR = 115;
        const innerR = 75;
        const total = data.reduce((s, d) => s + d.total, 0);

        let startAngle = -Math.PI / 2;

        data.forEach((item, i) => {
            const sliceAngle = (item.total / total) * Math.PI * 2;
            const endAngle = startAngle + sliceAngle;

            ctx.beginPath();
            ctx.arc(cx, cy, outerR, startAngle, endAngle);
            ctx.arc(cx, cy, innerR, endAngle, startAngle, true);
            ctx.closePath();
            ctx.fillStyle = item.color;
            ctx.fill();

            // Subtle separator
            ctx.beginPath();
            ctx.arc(cx, cy, outerR, startAngle, endAngle);
            ctx.arc(cx, cy, innerR, endAngle, startAngle, true);
            ctx.closePath();
            ctx.strokeStyle = '#161628';
            ctx.lineWidth = 2;
            ctx.stroke();

            startAngle = endAngle;
        });

        // Center text
        ctx.fillStyle = '#f1f5f9';
        ctx.font = '700 22px Inter, sans-serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(formatCurrency(total), cx, cy - 8);
        ctx.fillStyle = '#64748b';
        ctx.font = '400 12px Inter, sans-serif';
        ctx.fillText('Total Spent', cx, cy + 14);
    }

    // ---------------------------------------------------------------------------
    // Trend Bar Chart (Canvas)
    // ---------------------------------------------------------------------------
    function drawTrendChart(canvas, data) {
        const dpr = window.devicePixelRatio || 1;
        const w = canvas.parentElement.clientWidth || 500;
        const h = 280;
        canvas.width = w * dpr;
        canvas.height = h * dpr;
        canvas.style.width = w + 'px';
        canvas.style.height = h + 'px';

        const ctx = canvas.getContext('2d');
        ctx.scale(dpr, dpr);
        ctx.clearRect(0, 0, w, h);

        const pad = { top: 20, right: 20, bottom: 50, left: 60 };
        const chartW = w - pad.left - pad.right;
        const chartH = h - pad.top - pad.bottom;

        const maxVal = Math.max(...data.map(d => Math.max(d.income, d.expense)), 100);
        const groupW = chartW / data.length;
        const barW = groupW * 0.3;

        // Grid lines
        ctx.strokeStyle = 'rgba(255,255,255,0.05)';
        ctx.lineWidth = 1;
        for (let i = 0; i <= 4; i++) {
            const y = pad.top + (chartH / 4) * i;
            ctx.beginPath();
            ctx.moveTo(pad.left, y);
            ctx.lineTo(w - pad.right, y);
            ctx.stroke();

            // Y-axis labels
            const val = maxVal - (maxVal / 4) * i;
            ctx.fillStyle = '#64748b';
            ctx.font = '400 11px Inter, sans-serif';
            ctx.textAlign = 'right';
            ctx.textBaseline = 'middle';
            ctx.fillText(formatShort(val), pad.left - 10, y);
        }

        data.forEach((d, i) => {
            const x = pad.left + groupW * i + groupW / 2;

            // Income bar
            const incomeH = maxVal > 0 ? (d.income / maxVal) * chartH : 0;
            const incomeGrad = ctx.createLinearGradient(0, pad.top + chartH - incomeH, 0, pad.top + chartH);
            incomeGrad.addColorStop(0, '#34d399');
            incomeGrad.addColorStop(1, 'rgba(52, 211, 153, 0.3)');
            roundedRect(ctx, x - barW - 2, pad.top + chartH - incomeH, barW, incomeH, 4);
            ctx.fillStyle = incomeGrad;
            ctx.fill();

            // Expense bar
            const expenseH = maxVal > 0 ? (d.expense / maxVal) * chartH : 0;
            const expenseGrad = ctx.createLinearGradient(0, pad.top + chartH - expenseH, 0, pad.top + chartH);
            expenseGrad.addColorStop(0, '#f87171');
            expenseGrad.addColorStop(1, 'rgba(248, 113, 113, 0.3)');
            roundedRect(ctx, x + 2, pad.top + chartH - expenseH, barW, expenseH, 4);
            ctx.fillStyle = expenseGrad;
            ctx.fill();

            // X-axis label
            ctx.fillStyle = '#94a3b8';
            ctx.font = '500 12px Inter, sans-serif';
            ctx.textAlign = 'center';
            ctx.textBaseline = 'top';
            ctx.fillText(shortMonth(d.month), x, pad.top + chartH + 10);
        });

        // Legend
        const legendY = h - 14;
        ctx.font = '500 11px Inter, sans-serif';

        ctx.fillStyle = '#34d399';
        ctx.fillRect(w / 2 - 80, legendY - 4, 10, 10);
        ctx.fillStyle = '#94a3b8';
        ctx.textAlign = 'left';
        ctx.fillText('Income', w / 2 - 65, legendY + 2);

        ctx.fillStyle = '#f87171';
        ctx.fillRect(w / 2 + 10, legendY - 4, 10, 10);
        ctx.fillStyle = '#94a3b8';
        ctx.fillText('Expense', w / 2 + 25, legendY + 2);
    }

    function roundedRect(ctx, x, y, w, h, r) {
        if (h < 1) { h = 1; y = y + h - 1; }
        r = Math.min(r, h / 2, w / 2);
        ctx.beginPath();
        ctx.moveTo(x + r, y);
        ctx.lineTo(x + w - r, y);
        ctx.arcTo(x + w, y, x + w, y + r, r);
        ctx.lineTo(x + w, y + h);
        ctx.lineTo(x, y + h);
        ctx.lineTo(x, y + r);
        ctx.arcTo(x, y, x + r, y, r);
        ctx.closePath();
    }

    function formatShort(n) {
        if (n >= 1000) return '$' + (n / 1000).toFixed(1) + 'k';
        return '$' + Math.round(n);
    }

    // ---------------------------------------------------------------------------
    // Event handlers
    // ---------------------------------------------------------------------------
    function setupEvents() {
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
                alert('Error: ' + err.message);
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
                alert('Error: ' + err.message);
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
                alert('Error: ' + err.message);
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

    function debounce(fn, ms) {
        let timer;
        return function (...args) {
            clearTimeout(timer);
            timer = setTimeout(() => fn.apply(this, args), ms);
        };
    }

    // ---------------------------------------------------------------------------
    // Init
    // ---------------------------------------------------------------------------
    async function init() {
        updateMonthLabel();
        await loadCategories();
        setupEvents();
        refreshAll();
    }

    document.addEventListener('DOMContentLoaded', init);
})();
