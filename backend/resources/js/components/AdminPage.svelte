<script lang="ts">
    import { Link, page } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';

    // The admin frame: a title block, the section tabs as a segmented pill
    // track, and the panel styles the pages share (white sheet, 1px rules
    // between rows, 40px inline pills). Pages put their own rules inside.
    let { title, desc, children }: { title: string; desc: string; children: Snippet } = $props();

    const tabs = [
        { href: '/admin', label: 'Overview' },
        { href: '/admin/users', label: 'Users' },
        { href: '/admin/kategori', label: 'Categories' },
        { href: '/admin/settings', label: 'Settings' },
        { href: '/admin/apk', label: 'APK' },
    ];

    let nav: HTMLElement | undefined = $state();

    // On a phone the track is wider than the screen: bring the open tab in.
    $effect(() => {
        const open = nav?.querySelector<HTMLElement>('[aria-current]');
        if (nav && open) nav.scrollLeft = open.offsetLeft - (nav.clientWidth - open.offsetWidth) / 2;
    });

    const path = $derived(new URL(page.url, 'http://wangku.local').pathname.replace(/\/$/, ''));
</script>

<div class="admin">
    <header>
        <h1>{title}</h1>
        <p>{desc}</p>
    </header>
    <nav bind:this={nav} class="seg" aria-label="Admin sections">
        {#each tabs as tab (tab.href)}
            <Link
                href={tab.href}
                class={path === tab.href ? 'seg-option on' : 'seg-option'}
                aria-current={path === tab.href ? 'page' : undefined}
            >
                {tab.label}
            </Link>
        {/each}
    </nav>
    {@render children()}
</div>

<style>
    .admin {
        max-width: 880px;
    }

    header {
        margin-bottom: 16px;
    }

    h1 {
        font-size: 28px;
        font-weight: 800;
        font-stretch: 108%;
        line-height: 32px;
        letter-spacing: -0.01em;
    }

    header p {
        margin-top: 4px;
        color: var(--w-soft);
    }

    /* The tab track scrolls sideways on a phone rather than wrapping. */
    nav {
        position: relative;
        display: flex;
        width: max-content;
        max-width: 100%;
        margin-bottom: 24px;
        overflow-x: auto;
    }

    nav :global(a) {
        flex: none;
        white-space: nowrap;
    }

    nav :global(a:hover:not(.on)) {
        color: var(--w-ink);
    }

    /* A white panel: a heading band, then rows split by 1px rules. */
    .admin :global(.ledger) {
        margin-bottom: 24px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        overflow: hidden;
    }

    .admin :global(.ledger > h2) {
        display: flex;
        gap: 8px;
        padding: 20px 20px 12px;
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    /* A wide ledger scrolls inside its own panel, never the page; positioned,
       so the rows' .sr-only labels are clipped with it. */
    .admin :global(.scroll) {
        position: relative;
        overflow-x: auto;
    }

    .admin :global(table.rows) {
        width: 100%;
        min-width: 560px;
    }

    .admin :global(table.rows td) {
        padding: 8px 8px 8px 20px;
        border-top: var(--w-hair) solid var(--w-rule);
        vertical-align: middle;
    }

    .admin :global(table.rows th) {
        padding: 8px 8px 8px 20px;
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        text-align: left;
    }

    .admin :global(.stack) {
        display: grid;
        gap: 20px;
    }

    /* A form on its own white panel. */
    .admin :global(.card) {
        margin-bottom: 24px;
        padding: 20px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
    }

    .admin :global(.hint) {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .admin :global(.field > .hint) {
        display: block;
        margin: 6px 0 0 18px;
    }

    .admin :global(.icon) {
        display: inline-grid;
        flex: none;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        border-radius: var(--w-radius-pill);
        color: var(--w-soft);
        transition:
            background-color var(--w-fast) var(--w-ease),
            color var(--w-fast) var(--w-ease);
    }

    .admin :global(.icon:hover) {
        background: var(--w-seg);
        color: var(--w-ink);
    }

    .admin :global(.icon.danger:hover) {
        color: var(--w-out);
    }

    .admin :global(.icon:disabled) {
        cursor: not-allowed;
        opacity: 0.55;
    }

    .admin :global(.icon svg) {
        width: 18px;
        height: 18px;
    }

    .admin :global(.badge) {
        display: inline-block;
        padding: 0 8px;
        border: 1.5px solid currentColor;
        border-radius: var(--w-radius-pill);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
    }

    .admin :global(.add) {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: 12px;
    }

    .admin :global(.add .button) {
        min-height: 48px;
    }

    .admin :global(.add .field) {
        flex: 1 1 160px;
    }

    /* Phone: a row stacks, its name (and status) over its form. */
    @media (max-width: 899.98px) {
        .admin :global(table.rows) {
            display: block;
            min-width: 0;
        }

        .admin :global(table.rows thead) {
            display: none;
        }

        .admin :global(table.rows tbody) {
            display: block;
        }

        .admin :global(table.rows tr) {
            display: grid;
            grid-template-columns: minmax(0, 1fr) auto;
            align-items: center;
            padding: 8px 12px 12px 20px;
            border-top: var(--w-hair) solid var(--w-rule);
        }

        .admin :global(table.rows td) {
            padding: 0;
            border: 0;
        }

        .admin :global(table.rows td:nth-child(2)) {
            grid-column: 1 / -1;
            grid-row: 2;
        }

        .admin :global(table.rows td .field-input) {
            flex: 1;
            width: auto;
            max-width: none;
        }
    }
</style>
