<script lang="ts" generics="T extends StatementEntry">
    import type { Snippet } from 'svelte';
    import { inertia } from '@inertiajs/svelte';
    import Trash2 from '@lucide/svelte/icons/trash-2';
    import type { Closing, StatementEntry } from '../lib/types';

    // A printed statement sheet: dated rows with Out / In / Balance, an
    // optional closing line, and blank ruled lines so a short month still
    // reads as a page. The stamp snippet is inked over the lower right.
    // Variants: `balance={false}` drops the Balance column; `byDay` heads
    // each day's rows with its dayLabel instead of a Date column; `onremove`
    // adds a delete button to each row. `closing` assumes the full Recap
    // columns, so it is ignored unless the Date and Balance columns are on.
    let {
        heading,
        meta,
        entries,
        closing,
        empty,
        minRows = 4,
        balance = true,
        byDay = false,
        editHref = (entry: T) => `/trx/${entry.id}/edit`,
        detail = (entry: T) => [entry.party, entry.wallet].filter(Boolean).join(' · '),
        onremove,
        note,
        stamp,
    }: {
        heading: string;
        meta: string;
        entries: T[];
        closing?: Closing;
        empty: string;
        minRows?: number;
        balance?: boolean;
        byDay?: boolean;
        editHref?: (entry: T) => string;
        detail?: (entry: T) => string;
        onremove?: (entry: T) => void;
        note?: string;
        stamp?: Snippet;
    } = $props();

    const filled = $derived(entries.length || 1);
    const blanks = $derived(Math.max(minRows - filled, 0));
    const dates = $derived(!byDay);
    const cols = $derived(3 + Number(dates) + Number(balance) + Number(!!onremove));

    // One group per day when grouped, else a single unlabelled group.
    const groups = $derived.by(() => {
        if (!byDay) return [{ key: 'all', label: '', rows: entries }];
        const list: { key: string; label: string; rows: T[] }[] = [];
        for (const entry of entries) {
            const last = list[list.length - 1];
            if (last && last.key === entry.date) last.rows.push(entry);
            else list.push({ key: entry.date, label: entry.dayLabel ?? entry.dateLabel, rows: [entry] });
        }

        return list;
    });

    function sign(n: number | undefined): string {
        return (n ?? 0) < 0 ? 'out' : '';
    }

    // The columns are headed in Rupiah, so cells drop the repeated "Rp"
    // the server's label carries; screen readers still get the full label.
    function bare(label: string): string {
        return label.replace(/^([+-]?)Rp\s/, '$1');
    }
</script>

{#snippet figure(label: string)}<span aria-hidden="true">{bare(label)}</span><span class="sr-only">{label}</span
    >{/snippet}

{#snippet row(entry: T)}
    {@const more = detail(entry)}
    <tr class="row">
        {#if dates}
            <td class="date figures"><time datetime={entry.date}>{entry.dateLabel}</time></td>
        {/if}
        <td class="entry">
            <a href={editHref(entry)} use:inertia={{ href: editHref(entry) }}>
                <span class="title">{entry.title}</span>{#if more}<span class="party">{more}</span>{/if}
            </a>
        </td>
        {#if entry.direction === 'out'}
            <td class="num figures out">{@render figure(entry.amountLabel)}</td>
            <td class="num blank"></td>
        {:else}
            <td class="num blank"></td>
            <td class="num figures in">{@render figure(entry.amountLabel)}</td>
        {/if}
        {#if balance}
            <td class="num figures balance {sign(entry.balance)}">{@render figure(entry.balanceLabel ?? '')}</td>
        {/if}
        {#if onremove}
            <td class="act">
                <button type="button" aria-label="Delete {entry.title}" onclick={() => onremove(entry)}>
                    <Trash2 strokeWidth={1.8} />
                </button>
            </td>
        {/if}
    </tr>
{/snippet}

<section class="sheet" class:compact={!balance} class:removable={!!onremove} aria-labelledby="statement-heading">
    <header>
        <h2 id="statement-heading">{heading}</h2>
        <span>{meta}</span>
    </header>
    <table>
        <thead>
            <tr>
                {#if dates}<th scope="col" class="date">Date</th>{/if}
                <th scope="col" class="entry">Entry</th>
                <th scope="col" class="num">Out</th>
                <th scope="col" class="num">In</th>
                {#if balance}<th scope="col" class="num balance">Balance</th>{/if}
                {#if onremove}<td class="act"></td>{/if}
            </tr>
        </thead>
        {#if entries.length}
            {#each groups as group (group.key)}
                <tbody>
                    {#if group.label}
                        <tr class="day">
                            <th scope="rowgroup" colspan={cols}>
                                <time datetime={group.key}>{group.label}</time>
                            </th>
                        </tr>
                    {/if}
                    {#each group.rows as entry (entry.id)}
                        {@render row(entry)}
                    {/each}
                </tbody>
            {/each}
        {:else}
            <tbody>
                <tr class="row none">
                    {#if dates}<td class="date"></td>{/if}
                    <td class="entry" colspan={cols - Number(dates)}>{empty}</td>
                </tr>
            </tbody>
        {/if}
        {#if blanks}
            <tbody aria-hidden="true">
                {#each { length: blanks } as _}
                    <tr class="row filler">
                        <td class="entry" colspan={cols}></td>
                    </tr>
                {/each}
            </tbody>
        {/if}
        {#if closing && dates && balance && !onremove}
            <tfoot>
                <tr class="closing">
                    <td class="date"></td>
                    <th scope="row" class="entry">Closing balance</th>
                    <td class="num figures out"><span class="sr-only">Out </span>{@render figure(closing.outLabel)}</td>
                    <td class="num figures in"><span class="sr-only">In </span>{@render figure(closing.inLabel)}</td>
                    <td class="num figures balance {sign(closing.net)}">
                        <span class="sr-only">Balance </span>{@render figure(closing.netLabel)}
                    </td>
                </tr>
            </tfoot>
        {/if}
    </table>
    {#if note || stamp}
        <footer class:stamped={stamp}>
            {#if note}<p>{note}</p>{/if}
            {#if stamp}<div class="stamp">{@render stamp()}</div>{/if}
        </footer>
    {/if}
</section>

<style>
    .sheet {
        position: relative;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: var(--w-radius-sheet);
        background: var(--w-sheet);
    }

    header {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: 16px;
        padding: 20px 24px 12px;
        border-bottom: var(--w-hair) solid var(--w-ink);
    }

    h2 {
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    header span {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    table {
        width: 100%;
    }

    th,
    td {
        padding: 0 12px;
        border-bottom: var(--w-hair) solid var(--w-rule);
        text-align: left;
        white-space: nowrap;
    }

    th:first-child,
    td:first-child {
        padding-left: 24px;
    }

    th:last-child,
    td:last-child {
        padding-right: 24px;
    }

    /* Two sizes in the sheet: 15 for entries and figures, 13 for the
       header strip, column heads, party, closing label and note. */
    thead th {
        height: 32px;
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        letter-spacing: 0.06em;
        text-transform: uppercase;
    }

    /* Figures and dates take their content's width; Entry takes the rest. */
    .num,
    .date {
        width: 1%;
    }

    .num {
        text-align: right;
    }

    td.date {
        color: var(--w-soft);
    }

    .row td {
        height: 40px;
    }

    .entry {
        width: 100%;
        max-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    .row {
        position: relative;
        transition: background-color var(--w-fast) var(--w-ease);
    }

    .row:not(.filler, .none):hover {
        background: var(--w-ground);
    }

    .entry a {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    /* The whole row opens the entry. */
    .entry a::after {
        content: '';
        position: absolute;
        inset: 0;
    }

    .entry a:focus-visible {
        outline: none;
    }

    .entry a:focus-visible::after {
        outline: 2px solid var(--w-link);
        outline-offset: -2px;
    }

    .party {
        margin-left: 8px;
        color: var(--w-soft);
        font-size: 13px;
    }

    .none .entry {
        color: var(--w-soft);
    }

    .out {
        color: var(--w-out);
    }

    .in {
        color: var(--w-in);
    }

    tbody:last-of-type tr:last-child td {
        border-bottom-color: var(--w-ink);
    }

    /* Home: a day heads its rows, in the column heads' voice. */
    .day th {
        height: 36px;
        padding-top: 12px;
        padding-bottom: 4px;
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        letter-spacing: 0.06em;
        text-transform: uppercase;
        vertical-align: bottom;
    }

    /* Rows that carry a delete button keep a 44px target. */
    .removable .row td {
        height: var(--w-tap);
    }

    .act {
        width: 1%;
        padding-left: 0;
    }

    td:last-child.act,
    thead .act:last-child {
        padding-right: 12px;
    }

    .act button {
        position: relative;
        z-index: 1;
        display: grid;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        border-radius: var(--w-radius);
        color: var(--w-soft);
        transition:
            color var(--w-fast) var(--w-ease),
            background-color var(--w-fast) var(--w-ease);
    }

    .act button:hover {
        background: var(--w-sheet);
        color: var(--w-out);
    }

    .act :global(svg) {
        width: 16px;
        height: 16px;
    }

    .closing td,
    .closing th {
        height: 64px;
        border-bottom: 0;
    }

    .closing th {
        font-size: 13px;
        font-weight: 800;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    .closing .balance:not(.out) {
        color: var(--w-ink);
    }

    /* The closing balance is ruled off twice, as a ledger total is. */
    .closing .balance [aria-hidden='true'] {
        padding-bottom: 2px;
        border-bottom: 3px double currentColor;
    }

    /* Note and stamp share one band under the closing line; the stamp's
       top edge tucks into the closing line's lower margin. */
    footer {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 16px;
        padding: 4px 24px 16px;
    }

    footer p {
        max-width: 48ch;
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .stamp {
        flex: none;
        margin: -4px 4px 0 auto;
    }

    /* Phone: each entry folds into two lines. */
    @media (max-width: 899.98px) {
        header {
            padding: 16px 16px 12px;
        }

        thead {
            position: absolute;
            width: 1px;
            height: 1px;
            overflow: hidden;
            clip: rect(0, 0, 0, 0);
        }

        table,
        tbody,
        tfoot {
            display: block;
        }

        .row,
        .closing {
            display: grid;
            grid-template-columns: auto minmax(0, 1fr) auto;
            grid-template-areas:
                'entry entry entry'
                'date amount balance';
            column-gap: 12px;
            align-items: baseline;
            padding: 8px 16px;
            border-bottom: var(--w-hair) solid var(--w-rule);
        }

        .row td,
        .closing td,
        .closing th {
            width: auto;
            height: auto;
            padding: 0;
            border: 0;
            line-height: 20px;
        }

        .row .date {
            grid-area: date;
            width: auto;
        }

        .row .entry {
            grid-area: entry;
            max-width: none;
        }

        .row .out,
        .row .in {
            grid-area: amount;
            text-align: left;
        }

        .row .blank {
            display: none;
        }

        .row .balance {
            grid-area: balance;
        }

        .filler {
            height: 40px;
            padding: 0;
        }

        .filler td {
            display: none;
        }

        .none {
            grid-template-areas: 'entry entry entry';
            min-height: 56px;
            align-items: center;
        }

        .none .date {
            display: none;
        }

        .closing {
            grid-template-columns: auto auto minmax(0, 1fr);
            grid-template-areas:
                'label label label'
                'out in balance';
            row-gap: 4px;
            padding: 12px 16px 0;
            border-bottom: 0;
        }

        tbody:last-of-type tr:last-child {
            border-bottom-color: var(--w-ink);
        }

        .closing .date {
            display: none;
        }

        .closing th {
            grid-area: label;
            max-width: none;
        }

        .closing .out {
            grid-area: out;
            text-align: left;
        }

        .closing .in {
            grid-area: in;
            text-align: left;
        }

        .closing .balance {
            grid-area: balance;
        }

        footer {
            padding: 12px 16px 16px;
        }

        .stamp {
            margin-top: 0;
        }
    }

    /* Phone, compact (no balance): one line per entry, amount right. */
    @media (max-width: 899.98px) {
        .compact .row {
            display: flex;
            align-items: center;
            gap: 12px;
            min-height: 48px;
            padding-top: 4px;
            padding-bottom: 4px;
        }

        .compact .row .entry {
            flex: 1;
            min-width: 0;
        }

        .compact .row .out,
        .compact .row .in {
            text-align: right;
        }

        .removable .row {
            padding-right: 4px;
        }

        /* The 44px desktop row height would push the text to the cell top. */
        .removable .row td {
            height: auto;
        }

        .day {
            display: block;
            padding: 16px 16px 4px;
            border-bottom: var(--w-hair) solid var(--w-rule);
        }

        .day th {
            display: block;
            height: auto;
            padding: 0;
            border: 0;
        }
    }
</style>
