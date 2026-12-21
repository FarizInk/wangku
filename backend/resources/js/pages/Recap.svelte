<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import Banknote from '../components/Banknote.svelte';
    import Button from '../components/Button.svelte';
    import CategoryList from '../components/CategoryList.svelte';
    import MonthStepper from '../components/MonthStepper.svelte';
    import Statement from '../components/Statement.svelte';
    import { serial } from '../lib/banknote';
    import type { RecapProps } from '../lib/types';

    let props: RecapProps = $props();

    const recap = (month: string) => `/rekap?month=${month}`;

    const count = $derived(props.entries.length);
    const meta = $derived(
        `${count === 0 ? 'No entries' : count === 1 ? '1 entry' : `${count} entries`} · amounts in Rp`,
    );
    const net = $derived(props.closing.net);
    const netCaption = $derived(net > 0 ? 'Kept this month' : net < 0 ? 'Overspent this month' : 'Net this month');
    const summary = $derived.by(() => {
        const { out, in: earned, outLabel, inLabel } = props.closing;
        if (out === 0 && earned === 0) return 'No entries this month yet.';
        if (earned === 0) return `Spent ${outLabel}, no income yet.`;
        if (out === 0) return `Earned ${inLabel}, nothing spent yet.`;

        return `Spent ${outLabel} of ${inLabel} earned.`;
    });
</script>

<div class="recap">
    <div class="top">
        <MonthStepper label={props.monthLabel} prev={props.prev} next={props.next} href={recap} />
        <div class="record"><Button variant="primary" href="/baru"><Plus strokeWidth={2} />Record</Button></div>
    </div>

    <Banknote
        kicker="Spent · {props.monthLabel}"
        amount={props.closing.outLabel}
        serial={serial(props.month, count)}
        side={[
            { label: 'Received', value: props.closing.inLabel },
            { label: netCaption, value: props.closing.netLabel },
        ]}
    />
    <p class="summary">{summary}</p>

    <div class="grid">
        <div class="main">
            <Statement
                heading="Statement"
                {meta}
                entries={props.entries}
                closing={props.closing}
                empty="No entries this month yet."
                note="The balance runs from Rp 0 on the first of the month."
            />

            <section class="trend" aria-labelledby="trend-heading">
                <h2 id="trend-heading">Six months of spending</h2>
                <ol>
                    {#each props.trend as bar (bar.month)}
                        <li>
                            <Link
                                href={recap(bar.month)}
                                class={bar.selected ? 'month on' : 'month'}
                                aria-current={bar.selected ? 'page' : undefined}
                                preserveScroll
                            >
                                <span class="money amount">{bar.amountLabel || '–'}</span>
                                <span class="column" aria-hidden="true">
                                    <span class="bar" class:on={bar.selected} style:height="{bar.height}%"></span>
                                </span>
                                <span class="label" class:on={bar.selected}>{bar.label}</span>
                            </Link>
                        </li>
                    {/each}
                </ol>
            </section>
        </div>

        <aside class="margin" aria-label="Month summary">
            <CategoryList heading="Where it went" items={props.categoriesOut} empty="No expenses yet." direction="out" />
            <CategoryList heading="Where it came from" items={props.categoriesIn} empty="No income yet." direction="in" />
        </aside>
    </div>
</div>

<style>
    .recap {
        max-width: 1312px;
    }

    .top {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 16px;
        min-height: var(--w-tap);
        margin-bottom: 24px;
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
        display: grid;
        gap: 40px;
        min-width: 0;
    }

    .margin {
        grid-area: margin;
        display: grid;
        gap: 32px;
    }

    .summary {
        margin: 16px 0 24px;
        color: var(--w-soft);
    }

    .trend {
        overflow: hidden;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
    }

    .trend h2 {
        padding: 20px 24px 12px;
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    .trend ol {
        display: grid;
        grid-template-columns: repeat(6, minmax(0, 1fr));
        border-top: var(--w-hair) solid var(--w-rule);
    }

    .trend li + li {
        border-left: var(--w-hair) solid var(--w-rule);
    }

    .trend :global(.month) {
        display: grid;
        grid-template-rows: 20px 64px 20px;
        gap: 8px;
        justify-items: center;
        padding: 12px 8px;
        color: var(--w-soft);
        transition: background-color var(--w-fast) var(--w-ease);
    }

    .trend :global(.month:hover) {
        background: var(--w-ground);
    }

    .trend :global(.month.on) {
        color: var(--w-ink);
    }

    .amount {
        font-size: 13px;
        line-height: 20px;
    }

    .column {
        display: flex;
        align-items: flex-end;
        width: 24px;
        height: 64px;
    }

    .bar {
        width: 100%;
        border-radius: 2px 2px 0 0;
        background: var(--w-bar);
    }

    .bar.on {
        background: var(--w-brand);
    }

    .label {
        font-size: 13px;
        font-weight: 600;
        line-height: 20px;
        letter-spacing: 0.08em;
    }

    .label.on {
        font-weight: 800;
    }

    /* Beside the sidebar there is no room for the margin column: its lists
       sit side by side above the statement. */
    @media (max-width: 1199.98px) {
        .grid {
            grid-template-columns: minmax(0, 1fr);
            grid-template-areas:
                'margin'
                'main';
            gap: 32px;
        }

        .margin {
            grid-template-columns: repeat(2, minmax(0, 1fr));
            align-items: start;
        }
    }

    /* Phone: one list under the other. */
    @media (max-width: 899.98px) {
        .top {
            margin-bottom: 20px;
        }

        /* The bottom nav carries Record on phones. */
        .record {
            display: none;
        }

        .margin {
            grid-template-columns: minmax(0, 1fr);
        }

        .trend h2 {
            padding: 16px 16px 12px;
        }

        .main {
            gap: 32px;
        }

        .trend :global(.month) {
            grid-template-rows: 20px 48px 20px;
            padding: 12px 0;
        }

        .column {
            height: 48px;
            width: 16px;
        }
    }
</style>
