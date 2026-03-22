// FinTrack — Optical Character Recognition (Receipt Scanning)

import { showToast } from './api.js';
import { populateCategorySelects } from './ui.js';
import { localYMD } from './state.js';

export async function processReceiptImage(file) {
    if (!window.Tesseract) {
        showToast('OCR library is still loading, please wait...', 'error');
        return;
    }
    
    showToast('📸 Scanning receipt... This might take a moment.', 'success');
    
    try {
        const worker = await Tesseract.createWorker('eng');
        const ret = await worker.recognize(file);
        await worker.terminate();

        const text = ret.data.text;
        console.log("OCR Result:", text);
        
        // Find Total Amount (Look for TOTAL/AMOUNT $XX.XX)
        const amountRegex = /(?:total|amount|due|balance|pay)[\s:$]*([\d,]+\.\d{2})/i;
        const fallbackRegex = /\$\s*([\d,]+\.\d{2})/;
        const pureNumberRegex = /([\d,]+\.\d{2})/;
        
        let amount = "";
        let match = text.match(amountRegex);
        if (match) {
            amount = match[1].replace(',', '');
        } else if ((match = text.match(fallbackRegex))) {
            amount = match[1].replace(',', '');
        } else {
            // Find ALL potential prices and pick the largest believable one as the total
            const allPrices = [...text.matchAll(new RegExp(pureNumberRegex.source, 'g'))]
                .map(m => parseFloat(m[1].replace(',', '')))
                .filter(n => !isNaN(n));
            
            if (allPrices.length > 0) {
                amount = Math.max(...allPrices).toFixed(2);
            }
        }

        // Find Date (MM/DD/YY or YYYY-MM-DD)
        const dateRegex = /(\d{1,2})[\/\-](\d{1,2})[\/\-](\d{2,4})/;
        let dateVal = localYMD(new Date()); // fallback to today
        
        const dateMatch = text.match(dateRegex);
        if (dateMatch) {
            const m = dateMatch[1].padStart(2, '0');
            const d = dateMatch[2].padStart(2, '0');
            let y = dateMatch[3];
            if (y.length === 2) y = "20" + y; // naive assumption for 20xx
            
            const constructedDate = `${y}-${m}-${d}`;
            if (!isNaN(Date.parse(constructedDate))) {
                dateVal = constructedDate;
            }
        }
        
        openTransactionModal(amount, dateVal, "Scanned Receipt");
        showToast('✅ Scan complete! Please review the details.', 'success');
        
    } catch (err) {
        showToast('Error scanning receipt: ' + err.message, 'error');
    }
}

function openTransactionModal(amount, date, description) {
    const modalOverlay = document.getElementById('modal-overlay');
    
    // Switch form to expense automatically
    document.querySelectorAll('.type-btn').forEach(b => b.classList.remove('active'));
    const expenseBtn = document.querySelector('.type-btn[data-type="expense"]');
    if (expenseBtn) {
        expenseBtn.classList.add('active');
        populateCategorySelects();
    }
    
    if (amount) {
        document.getElementById('txn-amount').value = parseFloat(amount).toFixed(2);
    }
    if (date) {
        document.getElementById('txn-date').value = date;
    }
    
    document.getElementById('txn-description').value = description;
    
    // Slight delay to ensure UI updates before showing
    requestAnimationFrame(() => {
        modalOverlay.style.display = 'flex';
    });
}
