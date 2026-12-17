<script lang="ts">
    import type { Snippet } from 'svelte';

    let {
        variant = 'secondary',
        href,
        type = 'button',
        disabled = false,
        onclick,
        children,
    }: {
        variant?: 'primary' | 'secondary';
        href?: string;
        type?: 'button' | 'submit';
        disabled?: boolean;
        onclick?: (event: MouseEvent) => void;
        children: Snippet;
    } = $props();
</script>

{#if href}
    <a class="button {variant}" {href}>{@render children()}</a>
{:else}
    <button class="button {variant}" {type} {disabled} {onclick}>{@render children()}</button>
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
