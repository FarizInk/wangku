<script lang="ts">
    import { inertia } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';

    let {
        variant = 'secondary',
        href,
        plain = false,
        size = 'md',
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
        /** `lg` is the 52px form button; `md` the 44px default. */
        size?: 'md' | 'lg';
        type?: 'button' | 'submit';
        disabled?: boolean;
        autofocus?: boolean;
        onclick?: (event: MouseEvent) => void;
        children: Snippet;
    } = $props();
</script>

{#if href && plain}
    <a class="button {variant}" class:lg={size === 'lg'} {href}>{@render children()}</a>
{:else if href}
    <a class="button {variant}" class:lg={size === 'lg'} {href} use:inertia={{ href }}>{@render children()}</a>
{:else}
    <!-- svelte-ignore a11y_autofocus -->
    <button class="button {variant}" class:lg={size === 'lg'} {type} {disabled} {autofocus} {onclick}>{@render children()}</button>
{/if}

<style>
    /* Pills. Primary is the cover violet (brand violet in dark mode, where
       the cover would vanish on the ground); secondary is a 1.5px outline;
       danger is an outline in the out colour. */
    .button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: var(--w-tap);
        padding: 0 22px;
        border: 1.5px solid var(--w-field-edge);
        border-radius: var(--w-radius-pill);
        background: transparent;
        color: var(--w-ink);
        font-size: 15px;
        font-weight: 700;
        line-height: 20px;
        white-space: nowrap;
        transition:
            background-color var(--w-fast) var(--w-ease),
            border-color var(--w-fast) var(--w-ease),
            transform var(--w-fast) var(--w-ease);
    }

    .lg {
        min-height: 52px;
    }

    .button:hover {
        border-color: var(--w-ink);
    }

    .button:active {
        transform: translateY(1px);
    }

    .primary {
        border-color: var(--w-button);
        background: var(--w-button);
        color: var(--w-on-cover);
    }

    .primary:hover {
        border-color: var(--w-button-hover);
        background: var(--w-button-hover);
    }

    /* Outlined, not filled: the out colour as text passes 4.5:1 on the sheet
       in both modes; white on the dark-mode pink would not. */
    .danger {
        border-color: var(--w-out);
        color: var(--w-out);
    }

    .danger:hover {
        border-color: var(--w-out);
        background: color-mix(in srgb, var(--w-out) 8%, transparent);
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
