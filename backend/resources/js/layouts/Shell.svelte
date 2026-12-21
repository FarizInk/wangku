<script lang="ts">
    import { inertia, page, router } from '@inertiajs/svelte';
    import { onDestroy, type Component, type Snippet } from 'svelte';
    import ChartColumn from '@lucide/svelte/icons/chart-column';
    import Download from '@lucide/svelte/icons/download';
    import House from '@lucide/svelte/icons/house';
    import LogOut from '@lucide/svelte/icons/log-out';
    import Moon from '@lucide/svelte/icons/moon';
    import Plus from '@lucide/svelte/icons/plus';
    import ScanLine from '@lucide/svelte/icons/scan-line';
    import ShieldCheck from '@lucide/svelte/icons/shield-check';
    import Sun from '@lucide/svelte/icons/sun';
    import X from '@lucide/svelte/icons/x';
    import type { AuthUser } from '../lib/types';

    // The signed-in frame: a violet sidebar on desktop, a cover band plus
    // bottom nav on phones. Links are Inertia visits (use:inertia),
    // so the shell stays mounted between pages.
    let { children }: { children: Snippet } = $props();

    type Item = { href: string; label: string; short: string; icon: Component };
    const items: Item[] = [
        { href: '/', label: 'Home', short: 'Home', icon: House },
        { href: '/baru', label: 'Record', short: 'Record', icon: Plus },
        { href: '/scan', label: 'Scan receipt', short: 'Scan', icon: ScanLine },
        { href: '/rekap', label: 'Recap', short: 'Recap', icon: ChartColumn },
        { href: '/unduh', label: 'Get the app', short: 'App', icon: Download },
    ];
    const admin: Item = { href: '/admin', label: 'Admin', short: 'Admin', icon: ShieldCheck };

    const user = $derived((page.props.auth as { user: AuthUser | null } | undefined)?.user ?? null);
    const path = $derived(new URL(page.url, 'http://wangku.local').pathname);

    function active(href: string): boolean {
        if (href === '/') return path === '/';
        return path === href || path.startsWith(href + '/');
    }

    let dark = $state(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'));

    function toggleTheme() {
        dark = !dark;
        const root = document.documentElement;
        root.classList.toggle('dark', dark);
        root.style.colorScheme = dark ? 'dark' : 'light';
        try {
            localStorage.setItem('w-theme', dark ? 'dark' : 'light');
        } catch {
            // Private mode: the choice lasts for this page only.
        }
    }

    const themeLabel = $derived(dark ? 'Switch to light mode' : 'Switch to dark mode');

    // Sign-in rotates the session's CSRF token, so logout goes through the
    // router, which sends the current XSRF cookie.
    function logout() {
        router.post('/logout');
    }

    let toast = $state('');
    let timer: ReturnType<typeof setTimeout> | undefined;

    // A new flash restarts the timer; a later visit without one leaves the
    // running timer alone, so the toast still goes after 5s.
    $effect(() => {
        const message = (page.flash as Record<string, unknown> | undefined)?.toast;
        if (typeof message !== 'string' || message === '') return;
        toast = message;
        clearTimeout(timer);
        timer = setTimeout(() => (toast = ''), 5000);
    });

    onDestroy(() => clearTimeout(timer));
</script>

<div class="shell">
    <aside class="rail" aria-label="Main">
        <a class="wordmark" href="/" use:inertia>Wangku</a>
        <nav>
            {#each items as item (item.href)}
                <a use:inertia href={item.href} class:on={active(item.href)} aria-current={active(item.href) ? 'page' : undefined}>
                    <item.icon strokeWidth={1.8} />{item.label}
                </a>
            {/each}
            {#if user?.is_admin}
                <hr />
                <a use:inertia href={admin.href} class:on={active(admin.href)} aria-current={active(admin.href) ? 'page' : undefined}>
                    <admin.icon strokeWidth={1.8} />{admin.label}
                </a>
            {/if}
        </nav>
        <div class="account">
            <button type="button" onclick={toggleTheme} aria-label={themeLabel}>
                {#if dark}<Sun strokeWidth={1.8} />{:else}<Moon strokeWidth={1.8} />{/if}Theme
            </button>
            <button type="button" onclick={logout}><LogOut strokeWidth={1.8} />Log out</button>
            {#if user}<p>Signed in as {user.username}</p>{/if}
        </div>
    </aside>

    <header class="band">
        <a class="wordmark" href="/" use:inertia>Wangku</a>
        <div class="band-actions">
            {#if user?.is_admin}
                <a use:inertia href={admin.href} aria-label={admin.label} class:on={active(admin.href)}>
                    <admin.icon strokeWidth={1.8} />
                </a>
            {/if}
            <button type="button" onclick={toggleTheme} aria-label={themeLabel}>
                {#if dark}<Sun strokeWidth={1.8} />{:else}<Moon strokeWidth={1.8} />{/if}
            </button>
            <button type="button" onclick={logout} aria-label="Log out"><LogOut strokeWidth={1.8} /></button>
        </div>
    </header>

    <main class="page">
        {@render children()}
    </main>

    <nav class="bottom" aria-label="Main">
        {#each items as item (item.href)}
            <a use:inertia href={item.href} class:on={active(item.href)} aria-current={active(item.href) ? 'page' : undefined}>
                <item.icon strokeWidth={1.8} /><span>{item.short}</span>
            </a>
        {/each}
    </nav>

    {#if toast}
        <div class="toast" role="status">
            <span>{toast}</span>
            <button type="button" aria-label="Dismiss" onclick={() => (toast = '')}><X strokeWidth={2} /></button>
        </div>
    {/if}
</div>

<style>
    .shell {
        display: grid;
        grid-template-columns: var(--w-rail) minmax(0, 1fr);
        min-height: 100dvh;
    }

    /* Focus rings on the cover use cover-ink (9.8:1 on the violet; the link
       violet is 1.9:1). */
    .rail,
    .band,
    .bottom,
    .toast {
        --w-link: var(--w-cover-ink);
    }

    /* Cover violet with a faint guilloche, fading out below the nav. */
    .rail,
    .band,
    .bottom {
        position: relative;
        isolation: isolate;
        background: var(--w-cover);
        color: var(--w-cover-ink);
    }

    .rail::before,
    .band::before {
        content: '';
        position: absolute;
        inset: 0;
        z-index: -1;
        opacity: 0.16;
        background:
            repeating-radial-gradient(circle at 120% 40%, transparent 0 6px, var(--w-cover-ink) 6px 7px),
            repeating-radial-gradient(circle at -30% 90%, transparent 0 9px, var(--w-cover-ink) 9px 10px);
        -webkit-mask: linear-gradient(#000, transparent 70%);
        mask: linear-gradient(#000, transparent 70%);
        pointer-events: none;
    }

    /* Arcs that read across the short band. */
    .band::before {
        background:
            repeating-radial-gradient(circle at 30% 420%, transparent 0 6px, var(--w-cover-ink) 6px 7px),
            repeating-radial-gradient(circle at 90% -260%, transparent 0 9px, var(--w-cover-ink) 9px 10px);
        -webkit-mask: none;
        mask: none;
    }

    .rail {
        position: sticky;
        top: 0;
        display: flex;
        flex-direction: column;
        height: 100dvh;
        padding: 28px 20px 20px;
        overflow: hidden auto;
    }

    .wordmark {
        color: var(--w-on-cover);
        font-size: 24px;
        font-weight: 800;
        font-stretch: 112%;
        line-height: 28px;
        letter-spacing: -0.02em;
    }

    .rail .wordmark {
        padding: 0 12px;
    }

    .rail nav {
        display: grid;
        gap: 4px;
        margin-top: 40px;
    }

    .rail nav a,
    .account button {
        display: flex;
        align-items: center;
        gap: 12px;
        width: 100%;
        height: var(--w-tap);
        padding: 0 12px;
        border-radius: var(--w-radius-pill);
        font-size: 15px;
        font-weight: 600;
        line-height: 20px;
        text-align: left;
        transition:
            background-color var(--w-fast) var(--w-ease),
            color var(--w-fast) var(--w-ease);
    }

    .rail nav a:hover,
    .account button:hover {
        background: var(--w-cover-rule);
    }

    /* The active pill is white with cover text in both themes (the cover
       is the same violet in both), 12.3:1. */
    .rail nav a.on {
        background: var(--w-on-cover);
        color: var(--w-cover);
    }

    .rail :global(svg) {
        width: 18px;
        height: 18px;
    }

    hr {
        height: 0;
        margin: 8px 12px;
        border: 0;
        border-top: var(--w-hair) solid var(--w-cover-rule);
    }

    .account {
        display: grid;
        gap: 4px;
        margin-top: auto;
        padding-top: 16px;
        border-top: var(--w-hair) solid var(--w-cover-rule);
    }

    .account button {
        color: var(--w-cover-soft);
        font-weight: 500;
    }

    .account button:hover {
        color: var(--w-cover-ink);
    }

    .account p {
        padding: 8px 12px 0;
        color: var(--w-cover-soft);
        font-size: 15px;
        line-height: 20px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .page {
        min-width: 0;
        padding: 32px 48px 48px;
    }

    .band,
    .bottom {
        display: none;
    }

    .toast {
        position: fixed;
        right: 32px;
        bottom: 32px;
        z-index: 30;
        display: flex;
        align-items: center;
        gap: 8px;
        max-width: min(420px, calc(100vw - 32px));
        padding: 0 4px 0 22px;
        border-radius: var(--w-radius-pill);
        background: var(--w-cover);
        color: var(--w-on-cover);
        animation: toast-in var(--w-base) var(--w-ease) both;
    }

    .toast span {
        padding: 12px 0;
    }

    .toast button {
        display: grid;
        flex: none;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        border-radius: var(--w-radius-pill);
        color: var(--w-cover-soft);
    }

    .toast :global(svg) {
        width: 16px;
        height: 16px;
    }

    @keyframes toast-in {
        from {
            opacity: 0;
            transform: translateY(8px);
        }
    }

    /* Phone: the cover folds into a band on top and a bottom nav. */
    @media (max-width: 899.98px) {
        .shell {
            display: block;
        }

        .rail {
            display: none;
        }

        .band {
            position: sticky;
            top: 0;
            z-index: 20;
            display: flex;
            align-items: center;
            justify-content: space-between;
            height: var(--w-band);
            padding: 0 4px 0 16px;
        }

        .wordmark {
            font-size: 20px;
        }

        .band-actions {
            display: flex;
            align-items: center;
        }

        .band-actions a,
        .band-actions button {
            display: grid;
            place-items: center;
            width: var(--w-tap);
            height: var(--w-tap);
            border-radius: var(--w-radius-pill);
            color: var(--w-cover-ink);
        }

        .band-actions a.on {
            background: var(--w-on-cover);
            color: var(--w-cover);
        }

        .band :global(svg) {
            width: 20px;
            height: 20px;
        }

        .page {
            padding: 20px 16px calc(var(--w-band) + 32px + env(safe-area-inset-bottom));
        }

        .bottom {
            position: fixed;
            inset: auto 0 0;
            z-index: 20;
            display: grid;
            grid-template-columns: repeat(5, minmax(0, 1fr));
            gap: 4px;
            padding: 4px 8px calc(4px + env(safe-area-inset-bottom));
        }

        .bottom a {
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            gap: 4px;
            height: 48px;
            border-radius: var(--w-radius-pill);
            color: var(--w-cover-soft);
            font-size: 12px;
            font-weight: 600;
            line-height: 16px;
        }

        .bottom a.on {
            background: var(--w-on-cover);
            color: var(--w-cover);
        }

        .bottom :global(svg) {
            width: 20px;
            height: 20px;
        }

        .toast {
            right: 16px;
            bottom: calc(56px + 16px + env(safe-area-inset-bottom));
            left: 16px;
            max-width: none;
        }
    }
</style>
