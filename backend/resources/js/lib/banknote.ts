/** The chip's two letters: the first two characters, uppercased. */
export function initials(name: string): string {
    return Array.from(name.trim()).slice(0, 2).join('').toUpperCase();
}

/** "WKU 2026 · 12 · 0017" from a YYYY-MM month and the month's entry count. */
export function serial(month: string, count: number): string {
    const [year, mm] = month.split('-');

    return `WKU ${year} · ${mm} · ${String(count).padStart(4, '0')}`;
}
