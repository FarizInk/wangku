<script lang="ts">
    // A category chip: two letters on the category's hue, or the direction's
    // fill when the row has no category. Decorative; the name is read beside it.
    let { text, hue, direction = 'out' }: { text: string; hue?: number; direction?: 'out' | 'in' } = $props();
</script>

<span
    class="chip"
    class:dir={hue === undefined}
    class:in={hue === undefined && direction === 'in'}
    style:--hue={hue === undefined ? undefined : `var(--w-hue-${hue})`}
    aria-hidden="true">{text}</span
>

<style>
    /* White text on the hue mixed with black: >= 4.5:1 (--w-chip-mix). */
    .chip {
        display: grid;
        place-items: center;
        width: 44px;
        height: 24px;
        border-radius: 12px;
        background: color-mix(in srgb, var(--hue) var(--w-chip-mix), black);
        color: var(--w-on-cover);
        font-size: 12px;
        font-weight: 800;
        line-height: 16px;
        letter-spacing: 0.04em;
    }

    .dir {
        background: var(--w-out-fill);
    }

    .dir.in {
        background: var(--w-in-fill);
    }
</style>
