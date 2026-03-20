// FinTrack — Application State

export let currentMonth = new Date().toISOString().slice(0, 7); // YYYY-MM
export let categories = [];

export function setCurrentMonth(v) { currentMonth = v; }
export function setCategories(v) { categories = v; }

export const MONTH_NAMES = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December'
];
