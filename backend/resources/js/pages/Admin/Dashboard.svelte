<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import Bot from '@lucide/svelte/icons/bot';
    import ChevronRight from '@lucide/svelte/icons/chevron-right';
    import Smartphone from '@lucide/svelte/icons/smartphone';
    import Tags from '@lucide/svelte/icons/tags';
    import Users from '@lucide/svelte/icons/users';
    import AdminPage from '../../components/AdminPage.svelte';

    let { users, transactions, scans }: { users: number; transactions: number; scans: number } = $props();

    const counts = $derived([
        { value: users, label: 'users' },
        { value: transactions, label: 'new transactions' },
        { value: scans, label: 'receipt scans' },
    ]);

    const sections = [
        { href: '/admin/users', icon: Users, title: 'Users', desc: 'Create accounts, reset passwords, activate or deactivate.' },
        { href: '/admin/kategori', icon: Tags, title: 'Global categories', desc: 'Available to all users in the picker.' },
        { href: '/admin/settings', icon: Bot, title: 'AI settings', desc: 'Receipt scans via your 9Router.' },
        { href: '/admin/apk', icon: Smartphone, title: 'APK', desc: 'Upload the Android app for users to download.' },
    ];
</script>

<AdminPage title="Admin panel" desc="Manage Wangku from one place.">
    <section class="ledger" aria-labelledby="activity">
        <h2 id="activity">30-day activity</h2>
        <dl>
            {#each counts as count (count.label)}
                <div>
                    <dt>{count.label}</dt>
                    <dd class="money">{count.value}</dd>
                </div>
            {/each}
        </dl>
    </section>

    <ul class="sections">
        {#each sections as section (section.href)}
            <li>
                <Link href={section.href}>
                    <section.icon strokeWidth={1.8} />
                    <span class="text"><strong>{section.title}</strong><span>{section.desc}</span></span>
                    <ChevronRight strokeWidth={1.8} />
                </Link>
            </li>
        {/each}
    </ul>
</AdminPage>

<style>
    /* Two type sizes per region: the activity panel is 13px labels and 32px
       figures; the section links are 15px titles and 13px descriptions. */
    dl {
        display: grid;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        margin: 0;
    }

    dl div {
        display: flex;
        flex-direction: column-reverse;
        padding: 16px 20px 20px;
        border-left: var(--w-hair) solid var(--w-rule);
    }

    dl div:first-child {
        border-left: 0;
    }

    dt {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    dd {
        margin: 0;
        font-size: 32px;
        line-height: 40px;
    }

    .sections {
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        overflow: hidden;
    }

    .sections li + li {
        border-top: var(--w-hair) solid var(--w-rule);
    }

    .sections :global(a) {
        display: flex;
        align-items: center;
        gap: 12px;
        min-height: 64px;
        padding: 8px 20px;
    }

    .sections li:hover .text strong {
        color: var(--w-link);
    }

    .text {
        display: grid;
        flex: 1;
        min-width: 0;
    }

    .text strong {
        font-size: 15px;
        font-weight: 600;
        line-height: 20px;
    }

    .text span {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .sections :global(svg) {
        width: 18px;
        height: 18px;
        color: var(--w-soft);
    }

    @media (max-width: 520px) {
        dl div {
            padding: 12px 12px 16px;
        }
    }
</style>
