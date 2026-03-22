// FinTrack — Canvas Chart Drawing

import { formatCurrency, shortMonth } from './api.js';

// ---------------------------------------------------------------------------
// Donut Chart
// ---------------------------------------------------------------------------

export function drawDonutChart(canvas, data) {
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

    const style = getComputedStyle(document.documentElement);
    const textColor = style.getPropertyValue('--text-primary').trim() || '#f1f5f9';
    const mutedColor = style.getPropertyValue('--text-muted').trim() || '#64748b';
    const bgColor = style.getPropertyValue('--bg-card').trim() || '#161628';

    let startAngle = -Math.PI / 2;

    data.forEach((item) => {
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
        ctx.strokeStyle = bgColor;
        ctx.lineWidth = 2;
        ctx.stroke();

        startAngle = endAngle;
    });

    // Center text
    ctx.fillStyle = textColor;
    ctx.font = '700 22px Inter, sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(formatCurrency(total), cx, cy - 8);
    ctx.fillStyle = mutedColor;
    ctx.font = '400 12px Inter, sans-serif';
    ctx.fillText('Total Spent', cx, cy + 14);
}

// ---------------------------------------------------------------------------
// Trend Bar Chart
// ---------------------------------------------------------------------------

export function drawTrendChart(canvas, data) {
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

    const style = getComputedStyle(document.documentElement);
    const mutedColor = style.getPropertyValue('--text-muted').trim() || '#64748b';
    const secondaryColor = style.getPropertyValue('--text-secondary').trim() || '#94a3b8';
    const gridColor = style.getPropertyValue('--border').trim() || 'rgba(255,255,255,0.05)';

    const pad = { top: 20, right: 20, bottom: 50, left: 60 };
    const chartW = w - pad.left - pad.right;
    const chartH = h - pad.top - pad.bottom;

    const maxVal = Math.max(...data.map(d => Math.max(d.income, d.expense)), 100);
    const groupW = chartW / data.length;
    const barW = groupW * 0.3;

    // Grid lines
    ctx.strokeStyle = gridColor;
    ctx.lineWidth = 1;
    for (let i = 0; i <= 4; i++) {
        const y = pad.top + (chartH / 4) * i;
        ctx.beginPath();
        ctx.moveTo(pad.left, y);
        ctx.lineTo(w - pad.right, y);
        ctx.stroke();

        // Y-axis labels
        const val = maxVal - (maxVal / 4) * i;
        ctx.fillStyle = mutedColor;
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
        ctx.fillStyle = secondaryColor;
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
    ctx.fillStyle = secondaryColor;
    ctx.textAlign = 'left';
    ctx.fillText('Income', w / 2 - 65, legendY + 2);

    ctx.fillStyle = '#f87171';
    ctx.fillRect(w / 2 + 10, legendY - 4, 10, 10);
    ctx.fillStyle = secondaryColor;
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
