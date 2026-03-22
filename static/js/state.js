// FinTrack — Application State

// Local-time YYYY-MM formatter (avoids UTC conversion bugs with toISOString)
function localYM(date) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`;
}

// Local-time YYYY-MM-DD formatter
export function localYMD(date) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

export let currentMonth = localYM(new Date());
export let categories = [];

export function setCurrentMonth(v) { currentMonth = v; }
export function setCategories(v) { categories = v; }

export { localYM };

export const MONTH_NAMES = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December'
];
