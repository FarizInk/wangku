<script lang="ts">
    import { Link, page } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';

    // The teller's ledger frame: a title block, the section tabs and the
    // shared ledger styles (denser than the passbook: 13px labels, hairline
    // rows, 40px inline-edit inputs). Pages put their own rules inside.
    let { title, desc, children }: { title: string; desc: string; children: Snippet } = $props();

    const tabs = [
        { href: '/admin', label: 'Overview' },
        { href: '/admin/users', label: 'Users' },
        { href: '/admin/kategori', label: 'Categories' },
        { href: '/admin/settings', label: 'Settings' },
        { href: '/admin/apk', label: 'APK' },
    ];

    const path = $derived(new URL(page.url, 'http://wangku.local').pathname.replace(/\/$/, ''));
</script>

<div class="admin">
    <header>
        <h1>{title}</h1>
        <p>{desc}</p>
    </header>
    <nav aria-label="Admin sections">
        {#each tabs as tab (tab.href)}
            <Link href={tab.href} class={path === tab.href ? 'on' : ''} aria-current={path === tab.href ? 'page' : undefined}>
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
        font-weight: 700;
        font-stretch: 90%;
        line-height: 32px;
        letter-spacing: -0.02em;
    }

    header p {
        margin-top: 4px;
        color: var(--w-soft);
    }

    nav {
        display: flex;
        gap: 4px;
        margin-bottom: 24px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        overflow-x: auto;
    }

    nav :global(a) {
        display: inline-flex;
        flex: none;
        align-items: center;
        min-height: var(--w-tap);
        padding: 0 12px;
        border-bottom: 2px solid transparent;
        color: var(--w-soft);
        font-weight: 600;
        transition: color var(--w-fast) var(--w-ease);
    }

    nav :global(a:hover) {
        color: var(--w-ink);
    }

    nav :global(a.on) {
        border-bottom-color: var(--w-brand);
        color: var(--w-ink);
        margin-bottom: -1px;
    }

    /* Ledger styles the pages share. */
    .admin :global(.ledger) {
        margin-bottom: 24px;
    }

    .admin :global(.ledger > h2) {
        display: flex;
        gap: 8px;
        padding-bottom: 8px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 800;
        font-stretch: 80%;
        line-height: 16px;
        letter-spacing: 0.16em;
        text-transform: uppercase;
    }

    /* A wide ledger scrolls inside its own box, never the page. */
    .admin :global(.scroll) {
        overflow-x: auto;
    }

    .admin :global(table.rows) {
        width: 100%;
        min-width: 560px;
    }

    .admin :global(table.rows td) {
        padding: 4px 8px 4px 0;
        border-bottom: var(--w-hair) solid var(--w-rule);
        vertical-align: middle;
    }

    .admin :global(table.rows th) {
        padding: 8px 8px 8px 0;
        border-bottom: var(--w-hair) solid var(--w-rule);
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        text-align: left;
    }

    .admin :global(.field) {
        display: grid;
        gap: 4px;
    }

    .admin :global(.field > label) {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .admin :global(.control) {
        display: block;
        width: 100%;
        min-height: var(--w-tap);
        padding: 10px 12px;
        border: 0;
        border-bottom: var(--w-hair) solid var(--w-soft);
        border-radius: 0;
        background: var(--w-sunken);
        color: var(--w-ink);
        font: inherit;
        transition: border-color var(--w-fast) var(--w-ease);
    }

    /* Dense inline-edit input: 40px, the one allowed exception to the 44px floor. */
    .admin :global(.control.dense) {
        min-height: 40px;
        padding: 8px 12px;
    }

    .admin :global(.control:focus) {
        border-bottom-color: var(--w-brand);
    }

    .admin :global(.control[aria-invalid='true']) {
        border-bottom-color: var(--w-out);
    }

    .admin :global(.hint) {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .admin :global(.error) {
        color: var(--w-out);
        font-size: 13px;
        line-height: 16px;
    }

    .admin :global(.icon) {
        display: inline-grid;
        flex: none;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        border-radius: var(--w-radius);
        color: var(--w-soft);
        transition:
            background-color var(--w-fast) var(--w-ease),
            color var(--w-fast) var(--w-ease);
    }

    .admin :global(.icon:hover) {
        background: var(--w-sunken);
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
        padding: 0 6px;
        border: var(--w-hair) solid currentColor;
        border-radius: var(--w-radius-sheet);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
    }

    .admin :global(.add) {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        gap: 12px;
        margin-bottom: 24px;
    }

    .admin :global(.add .field) {
        flex: 1 1 160px;
    }
</style>
