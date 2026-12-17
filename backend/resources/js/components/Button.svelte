<script lang="ts">
    import { inertia } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';

    let {
        variant = 'secondary',
        href,
        plain = false,
        type = 'button',
        disabled = false,
        autofocus = false,
        onclick,
        children,
    }: {
        variant?: 'primary' | 'secondary' | 'danger';
        href?: string;
        /** A file or non-Inertia URL: a plain anchor, not an Inertia visit. */
        plain?: boolean;
        type?: 'button' | 'submit';
        disabled?: boolean;
        autofocus?: boolean;
        onclick?: (event: MouseEvent) => void;
        children: Snippet;
    } = $props();
</script>

{#if href && plain}
    <a class="button {variant}" {href}>{@render children()}</a>
{:else if href}
    <a class="button {variant}" {href} use:inertia={{ href }}>{@render children()}</a>
{:else}
    <!-- svelte-ignore a11y_autofocus -->
    <button class="button {variant}" {type} {disabled} {autofocus} {onclick}>{@render children()}</button>
{/if}

<style>
    .button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: var(--w-tap);
        padding: 0 20px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: var(--w-radius);
        background: var(--w-sheet);
        color: var(--w-ink);
        font-size: 15px;
        font-weight: 600;
        line-height: 20px;
        white-space: nowrap;
        transition:
            background-color var(--w-fast) var(--w-ease),
            border-color var(--w-fast) var(--w-ease),
            transform var(--w-fast) var(--w-ease);
    }

    .button:hover {
        border-color: var(--w-soft);
    }

    .button:active {
        transform: translateY(1px);
    }

    .primary {
        border-color: var(--w-brand);
        background: var(--w-brand);
        color: var(--w-on-brand);
    }

    .primary:hover {
        border-color: var(--w-brand-strong);
        background: var(--w-brand-strong);
    }

    /* Outlined, not filled: the out colour as text passes 4.5:1 on the sheet
       in both modes; white on the dark-mode pink would not. */
    .danger {
        border-color: var(--w-out);
        color: var(--w-out);
    }

    .danger:hover {
        border-color: var(--w-out);
        background: color-mix(in srgb, var(--w-out) 5%, var(--w-sheet));
    }

    .button:disabled {
        cursor: not-allowed;
        opacity: 0.55;
        transform: none;
    }

    .button :global(svg) {
        width: 18px;
        height: 18px;
    }
</style>
