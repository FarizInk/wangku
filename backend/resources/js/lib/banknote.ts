/** Number of category hue slots; mirrors the server (handlers/web/rekap hueCount). */
const HUES = 7;

/**
 * A category's hue slot from its name: the server's hash (31 * h + UTF-16
 * unit, uint32), so a chip matches the Recap bars. Home's entries carry only
 * the category name, not the slot.
 */
export function hueOf(name: string): number {
    let h = 0;
    for (const ch of name) {
        let unit = ch.codePointAt(0) ?? 0;
        // The server keeps only the high surrogate of an astral rune.
        if (unit > 0xffff) unit = 0xd800 + ((unit - 0x10000) >> 10);
        h = (Math.imul(h, 31) + unit) >>> 0;
    }

    return h % HUES;
}

/** The chip's two letters: the first two characters, uppercased. */
export function initials(name: string): string {
    return Array.from(name.trim()).slice(0, 2).join('').toUpperCase();
}

/** "WKU 2026 · 12 · 0017" from a YYYY-MM month and the month's entry count. */
export function serial(month: string, count: number): string {
    const [year, mm] = month.split('-');

    return `WKU ${year} · ${mm} · ${String(count).padStart(4, '0')}`;
}
