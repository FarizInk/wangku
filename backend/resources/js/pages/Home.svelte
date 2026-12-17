<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import ScanLine from '@lucide/svelte/icons/scan-line';
    import Banknote from '../components/Banknote.svelte';
    import Button from '../components/Button.svelte';
    import ConfirmDialog from '../components/ConfirmDialog.svelte';
    import MonthStepper from '../components/MonthStepper.svelte';
    import Statement from '../components/Statement.svelte';
    import { hueOf, initials, serial } from '../lib/banknote';
    import type { HomeEntry, HomeProps } from '../lib/types';

    let props: HomeProps = $props();

    const home = (month: string) => `/?month=${month}`;

    const count = $derived(props.entries.length);
    const meta = $derived(
        `${count === 0 ? 'No entries' : count === 1 ? '1 entry' : `${count} entries`} · newest first · amounts in Rp`,
    );

    // Under the title: the party, unless it already names the row; else the
    // category, unless it does.
    function detail({ party, title, category }: HomeEntry): string {
        if (party && party !== title) return party;

        return category !== title ? category : '';
    }

    // The category's chip; an entry without one falls back to its direction.
    function chip(entry: HomeEntry) {
        return entry.category
            ? { text: initials(entry.category), hue: hueOf(entry.category) }
            : { text: entry.direction === 'out' ? 'OUT' : 'IN', direction: entry.direction };
    }

    // The entry whose delete is waiting for a yes in the dialog.
    let pending: HomeEntry | null = $state(null);
    let confirming = $state(false);

    function ask(entry: HomeEntry) {
        pending = entry;
        confirming = true;
    }

    function remove() {
        if (!pending) return;
        router.post(`/trx/${pending.id}/delete`, {}, { preserveScroll: true });
    }
</script>

<div class="home">
    <div class="top">
        <MonthStepper label={props.monthLabel} prev={props.prev} next={props.next} href={home} />
    </div>

    <Banknote
        kicker="Spent · {props.monthLabel}"
        amount={props.summary.outLabel}
        serial={serial(props.month, count)}
        side={[
            { label: 'Received', value: props.summary.inLabel },
            { label: 'Left', value: props.summary.netLabel },
        ]}
    />

    <div class="actions">
        <Button variant="primary" href="/baru"><Plus strokeWidth={2} />Record</Button>
        <Button href="/scan"><ScanLine strokeWidth={2} />Scan receipt</Button>
    </div>

    <Statement
        heading="Entries"
        {meta}
        entries={props.entries}
        empty="No entries this month yet."
        balance={false}
        byDay
        {detail}
        {chip}
        onremove={ask}
    />
</div>

<ConfirmDialog
    bind:open={confirming}
    title="Delete entry"
    message="Delete “{pending?.title ?? ''}”? This can’t be undone."
    confirmLabel="Delete"
    onconfirm={remove}
/>

<style>
    .home {
        display: grid;
        gap: 24px;
        max-width: 1312px;
    }

    .top {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
    }

    .actions {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;
    }

    @media (max-width: 899.98px) {
        .home {
            gap: 20px;
        }

        .actions > :global(*) {
            flex: 1 1 0;
        }
    }
</style>
