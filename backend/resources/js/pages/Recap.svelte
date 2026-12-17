<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import Button from '../components/Button.svelte';
    import CategoryList from '../components/CategoryList.svelte';
    import MonthStepper from '../components/MonthStepper.svelte';
    import Stamp from '../components/Stamp.svelte';
    import Statement from '../components/Statement.svelte';
    import type { RecapProps } from '../lib/types';

    let props: RecapProps = $props();

    const recap = (month: string) => `/rekap?month=${month}`;

    const count = $derived(props.entries.length);
    const meta = $derived(
        `${count === 0 ? 'No entries' : count === 1 ? '1 entry' : `${count} entries`} · amounts in Rp`,
    );
    const net = $derived(props.closing.net);
    const tone = $derived(net > 0 ? 'in' : net < 0 ? 'out' : '');
    const netCaption = $derived(net > 0 ? 'Kept this month' : net < 0 ? 'Overspent this month' : 'Net this month');
    const summary = $derived.by(() => {
        const { out, in: earned, outLabel, inLabel } = props.closing;
        if (out === 0 && earned === 0) return 'No entries this month yet.';
        if (earned === 0) return `Spent ${outLabel}, no income yet.`;
        if (out === 0) return `Earned ${inLabel}, nothing spent yet.`;

        return `Spent ${outLabel} of ${inLabel} earned.`;
    });

    // "Dec 2026" for the stamp, from the YYYY-MM month (not money).
    const stampDate = $derived(
        new Intl.DateTimeFormat('en', { month: 'short', year: 'numeric', timeZone: 'UTC' }).format(
            new Date(`${props.month}-01T00:00:00Z`),
        ),
    );
</script>

{#snippet kept()}
    <Stamp word={net < 0 ? 'Overspent' : 'Kept'} figure={props.closing.netLabel} date={stampDate} />
{/snippet}

<div class="recap">
    <div class="top">
        <MonthStepper label={props.monthLabel} prev={props.prev} next={props.next} href={recap} />
        <div class="record"><Button variant="primary" href="/baru"><Plus strokeWidth={2} />Record</Button></div>
    </div>

    <div class="grid">
        <div class="main">
            <Statement
                heading="Statement"
                {meta}
                entries={props.entries}
                closing={props.closing}
                empty="No entries this month yet."
                note="The balance runs from Rp 0 on the first of the month."
                stamp={count > 0 ? kept : undefined}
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
                                <span class="figures amount">{bar.amountLabel || '–'}</span>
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
            <section class="net">
                <h2>{netCaption}</h2>
                <p class="figures figure {tone}">{props.closing.netLabel}</p>
                <p class="summary">{summary}</p>
            </section>
            <CategoryList heading="Where it went" items={props.categoriesOut} empty="No expenses yet." />
            <CategoryList heading="Where it came from" items={props.categoriesIn} empty="No income yet." />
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
        display: grid;
        gap: 40px;
        min-width: 0;
    }

    .margin {
        grid-area: margin;
        display: grid;
        gap: 32px;
        padding-top: 4px;
        container-type: inline-size;
    }

    /* Two sizes: 15 for caption and summary, the display figure. */
    .net h2 {
        color: var(--w-soft);
        font-size: 15px;
        font-weight: 500;
        line-height: 20px;
    }

    .figure {
        margin-top: 8px;
        font-size: clamp(28px, 11.5cqi, 44px);
        line-height: 1;
        letter-spacing: 0;
    }

    .figure.in {
        color: var(--w-in);
    }

    .figure.out {
        color: var(--w-out);
    }

    .summary {
        margin-top: 12px;
        color: var(--w-soft);
    }

    .trend h2 {
        padding-bottom: 8px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    .trend ol {
        display: grid;
        grid-template-columns: repeat(6, minmax(0, 1fr));
        border-bottom: var(--w-hair) solid var(--w-rule);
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
        background: var(--w-sheet);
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

    @media (max-width: 1199.98px) and (min-width: 900px) {
        .grid {
            grid-template-columns: minmax(0, 1fr) 300px;
            gap: 32px;
        }
    }

    /* Phone: the margin column comes first. */
    @media (max-width: 899.98px) {
        .top {
            margin-bottom: 24px;
        }

        /* The bottom nav carries Record on phones. */
        .record {
            display: none;
        }

        .grid {
            grid-template-columns: minmax(0, 1fr);
            grid-template-areas:
                'margin'
                'main';
            gap: 32px;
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
