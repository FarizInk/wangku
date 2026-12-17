<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import ScanLine from '@lucide/svelte/icons/scan-line';
    import Button from '../components/Button.svelte';
    import ConfirmDialog from '../components/ConfirmDialog.svelte';
    import MonthStepper from '../components/MonthStepper.svelte';
    import Statement from '../components/Statement.svelte';
    import type { HomeEntry, HomeProps } from '../lib/types';

    let props: HomeProps = $props();

    const home = (month: string) => `/?month=${month}`;

    const count = $derived(props.entries.length);
    const meta = $derived(
        `${count === 0 ? 'No entries' : count === 1 ? '1 entry' : `${count} entries`} · newest first · amounts in Rp`,
    );
    const tone = $derived(props.summary.net > 0 ? 'in' : props.summary.net < 0 ? 'out' : '');

    // Under the title: the party, unless it already names the row; else the
    // category, unless it does.
    function detail({ party, title, category }: HomeEntry): string {
        if (party && party !== title) return party;

        return category !== title ? category : '';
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

    <div class="grid">
        <aside class="margin" aria-label="Month totals">
            <section class="totals" aria-labelledby="totals-heading">
                <h2 id="totals-heading">Month totals</h2>
                <dl>
                    <div>
                        <dt>Expenses</dt>
                        <dd class="figures out">{props.summary.outLabel}</dd>
                    </div>
                    <div>
                        <dt>Income</dt>
                        <dd class="figures in">{props.summary.inLabel}</dd>
                    </div>
                    <div class="net">
                        <dt>Net</dt>
                        <dd class="figures {tone}"><span>{props.summary.netLabel}</span></dd>
                    </div>
                </dl>
            </section>

            <div class="actions">
                <Button variant="primary" href="/baru"><Plus strokeWidth={2} />Record</Button>
                <Button href="/scan"><ScanLine strokeWidth={2} />Scan receipt</Button>
            </div>
        </aside>

        <div class="main">
            <Statement
                heading="Entries"
                {meta}
                entries={props.entries}
                empty="No entries this month yet."
                balance={false}
                byDay
                {detail}
                onremove={ask}
            />
        </div>
    </div>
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
        max-width: 1312px;
    }

    .top {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
        margin-bottom: 32px;
    }

    .grid {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 360px;
        grid-template-areas: 'main margin';
        gap: 48px;
        align-items: start;
    }

    .main {
        grid-area: main;
        min-width: 0;
    }

    .margin {
        grid-area: margin;
        display: grid;
        gap: 24px;
        padding-top: 4px;
    }

    /* Two sizes: the 13 heading, 15 for labels and figures. */
    h2 {
        padding-bottom: 8px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    dl div {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 16px;
        height: 44px;
        border-bottom: var(--w-hair) solid var(--w-rule);
    }

    dt {
        color: var(--w-soft);
    }

    dd {
        margin: 0;
        text-align: right;
    }

    .out {
        color: var(--w-out);
    }

    .in {
        color: var(--w-in);
    }

    /* The net is ruled off twice, as the statement's closing total is. */
    .net {
        border-bottom: 0;
    }

    .net dt {
        color: var(--w-ink);
        font-weight: 700;
    }

    .net dd span {
        padding-bottom: 4px;
        border-bottom: 3px double currentColor;
    }

    .actions {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 8px;
    }

    @media (max-width: 1199.98px) and (min-width: 900px) {
        .grid {
            grid-template-columns: minmax(0, 1fr) 300px;
            gap: 32px;
        }
    }

    /* Phone: totals and actions first, then the entries. */
    @media (max-width: 899.98px) {
        .top {
            margin-bottom: 24px;
        }

        .grid {
            grid-template-columns: minmax(0, 1fr);
            grid-template-areas:
                'margin'
                'main';
            gap: 32px;
        }
    }
</style>
