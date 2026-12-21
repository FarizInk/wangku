<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import ChevronLeft from '@lucide/svelte/icons/chevron-left';
    import ChevronRight from '@lucide/svelte/icons/chevron-right';

    // Steps between months (YYYY-MM). An empty prev/next disables that side.
    let {
        label,
        prev,
        next,
        href,
    }: {
        label: string;
        prev: string;
        next: string;
        href: (month: string) => string;
    } = $props();
</script>

<div class="stepper">
    <h1>{label}</h1>
    {#if prev}
        <Link class="step" href={href(prev)} aria-label="Previous month" preserveScroll>
            <ChevronLeft strokeWidth={2} />
        </Link>
    {:else}
        <span class="step" aria-disabled="true"><ChevronLeft strokeWidth={2} /></span>
    {/if}
    {#if next}
        <Link class="step" href={href(next)} aria-label="Next month" preserveScroll>
            <ChevronRight strokeWidth={2} />
        </Link>
    {:else}
        <span class="step" aria-disabled="true"><ChevronRight strokeWidth={2} /></span>
    {/if}
</div>

<style>
    .stepper {
        display: flex;
        align-items: center;
        flex: 1;
        gap: 8px;
        min-width: 0;
    }

    .stepper :global(.step) {
        display: grid;
        flex: none;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        border: 1.5px solid var(--w-field-edge);
        border-radius: var(--w-radius-pill);
        background: var(--w-sheet);
        color: var(--w-ink);
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .stepper :global(a.step:hover) {
        border-color: var(--w-ink);
    }

    .stepper :global(.step[aria-disabled='true']) {
        color: var(--w-field-edge);
        opacity: 0.5;
    }

    .stepper :global(.step svg) {
        width: 16px;
        height: 16px;
    }

    h1 {
        margin-right: auto;
        overflow: hidden;
        font-size: 28px;
        font-weight: 800;
        font-stretch: 108%;
        line-height: 32px;
        letter-spacing: -0.01em;
        white-space: nowrap;
        text-overflow: ellipsis;
    }

    @media (max-width: 899.98px) {
        h1 {
            font-size: 24px;
            line-height: 28px;
        }
    }

    /* "December 2026" beside both steps on a 320px screen. */
    @media (max-width: 359.98px) {
        h1 {
            font-size: 20px;
        }
    }
</style>
