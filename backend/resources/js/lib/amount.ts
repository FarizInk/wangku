/** Digits grouped as Rupiah is written: "77000" → "77.000". Input fields only. */
export function group(digits: string): string {
    return digits.replace(/\B(?=(\d{3})+$)/g, '.');
}

/**
 * Regroups an amount input as it is typed in and returns its bare digits. The
 * caret stays after the digit it was after.
 */
export function readAmount(input: HTMLInputElement): string {
    const digits = input.value.replace(/\D/g, '').replace(/^0+(?=\d)/, '').slice(0, 15);
    const right = input.value.slice(input.selectionStart ?? input.value.length).replace(/\D/g, '').length;
    const text = group(digits);

    let caret = text.length;
    for (let left = right; left > 0 && caret > 0; caret--) if (text[caret - 1] !== '.') left--;
    // Before the dot, so Backspace meets a digit next.
    if (text[caret - 1] === '.') caret--;
    input.value = text;
    input.setSelectionRange(caret, caret);

    return digits;
}
