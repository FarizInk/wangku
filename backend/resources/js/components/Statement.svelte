<script lang="ts" generics="T extends StatementEntry">
    import { inertia } from '@inertiajs/svelte';
    import Trash2 from '@lucide/svelte/icons/trash-2';
    import type { Closing, StatementEntry } from '../lib/types';
    import { initials } from '../lib/banknote';
    import Chip from './Chip.svelte';

    // A list of dated rows on a white panel: date, chip, title with detail,
    // signed amount and (Recap) the running balance, with an optional closing
    // line. Variants: `balance={false}` drops the Balance; `byDay` heads each
    // day's rows with its dayLabel instead of a Date column; `onremove` adds a
    // delete button to each row. The chip is the category's, or the direction's
    // for a row without one. `closing` is shown only with the Date and Balance on.
    let {
        heading,
        meta,
        entries,
        closing,
        empty,
        balance = true,
        byDay = false,
        editHref = (entry: T) => `/trx/${entry.id}/edit`,
        onremove,
        note,
    }: {
        heading: string;
        meta: string;
        entries: T[];
        closing?: Closing;
        empty: string;
        balance?: boolean;
        byDay?: boolean;
        editHref?: (entry: T) => string;
        onremove?: (entry: T) => void;
        note?: string;
    } = $props();

    const dates = $derived(!byDay);

    // Desktop columns: [date] chip entry amount [balance] [delete].
    const columns = $derived(
        [dates && '72px', '44px', 'minmax(0, 1fr)', 'auto', balance && 'minmax(112px, auto)', onremove && '44px']
            .filter(Boolean)
            .join(' '),
    );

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

    const sign = (n: number | undefined) => ((n ?? 0) < 0 ? 'out' : '');
    const chipText = (entry: T) =>
        entry.category ? initials(entry.category) : entry.direction === 'out' ? 'OUT' : 'IN';
    // Category and party, less whatever is already the title; the wallet follows.
    const detail = (entry: T) =>
        [entry.category, entry.party].filter((part) => part && part !== entry.title).join(' · ');
    const mark = (entry: T) => (entry.direction === 'out' ? '−' : '+');
</script>

{#snippet row(entry: T)}
    {@const more = detail(entry)}
    <li class="row" class:dates class:removable={!!onremove} style:--cols={columns}>
        {#if dates}
            <time class="date money" datetime={entry.date}>{entry.dateLabel}</time>
        {/if}
        <span class="chip"><Chip text={chipText(entry)} hue={entry.hue} direction={entry.direction} /></span>
        <a class="entry" href={editHref(entry)} use:inertia={{ href: editHref(entry) }}>
            <span class="title">{entry.title}</span>{#if more || entry.wallet}<span class="party"
                    >{more}{#if entry.wallet}<span class:extra={!!more}>{more ? ' · ' : ''}{entry.wallet}</span>{/if}</span
                >{/if}
        </a>
        <span class="amount money {entry.direction}"
            ><span class="sr-only">{entry.direction === 'out' ? 'Out' : 'In'} </span>{mark(entry)}{entry.amountLabel}</span
        >
        {#if balance}
            <span class="bal money {sign(entry.balance)}"
                ><span class="sr-only">Balance </span>{entry.balanceLabel ?? ''}</span
            >
        {/if}
        {#if onremove}
            <button type="button" class="remove" aria-label="Delete {entry.title}" onclick={() => onremove(entry)}>
                <Trash2 strokeWidth={1.8} />
            </button>
        {/if}
    </li>
{/snippet}

<section class="sheet" aria-labelledby="statement-heading">
    <header>
        <h2 id="statement-heading">{heading}</h2>
        <span>{meta}</span>
    </header>

    {#if entries.length}
        {#each groups as group (group.key)}
            {#if group.label}
                <h3 class="day"><time datetime={group.key}>{group.label}</time></h3>
            {/if}
            <ul>
                {#each group.rows as entry (entry.id)}
                    {@render row(entry)}
                {/each}
            </ul>
        {/each}
    {:else}
        <p class="none">{empty}</p>
    {/if}

    {#if closing && dates && balance && !onremove}
        <dl class="closing">
            <div class="label"><dt>Closing balance</dt></div>
            <div>
                <dt>Out</dt>
                <dd class="money out">{closing.outLabel}</dd>
            </div>
            <div>
                <dt>In</dt>
                <dd class="money in">{closing.inLabel}</dd>
            </div>
            <div>
                <dt>Balance</dt>
                <dd class="money net {sign(closing.net)}">{closing.netLabel}</dd>
            </div>
        </dl>
    {/if}
    {#if note}
        <footer><p>{note}</p></footer>
    {/if}
</section>

<style>
    .sheet {
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        overflow: hidden;
    }

    header {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: 16px;
        padding: 20px 24px 12px;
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

    /* A day heads its rows, in the header's voice. */
    .day {
        padding: 12px 24px 4px;
        border-top: var(--w-hair) solid var(--w-rule);
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        letter-spacing: 0.06em;
        text-transform: uppercase;
    }

    .row {
        position: relative;
        display: grid;
        grid-template-columns: var(--cols);
        align-items: center;
        gap: 12px;
        min-height: 56px;
        padding: 6px 24px;
        border-top: var(--w-hair) solid var(--w-rule);
        transition: background-color var(--w-fast) var(--w-ease);
    }

    .day + ul .row:first-child {
        border-top: 0;
    }

    .row:hover {
        background: var(--w-ground);
    }

    .date {
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
    }

    .entry {
        display: grid;
        min-width: 0;
    }

    .title {
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .party {
        overflow: hidden;
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    /* The whole row opens the entry. */
    .entry::after {
        content: '';
        position: absolute;
        inset: 0;
    }

    .entry:focus-visible {
        outline: none;
    }

    .entry:focus-visible::after {
        outline: 2px solid var(--w-link);
        outline-offset: -2px;
    }

    .amount,
    .bal {
        text-align: right;
    }

    .out {
        color: var(--w-out);
    }

    .in {
        color: var(--w-in);
    }

    .bal {
        color: var(--w-ink);
    }

    .bal.out {
        color: var(--w-out);
    }

    .none {
        padding: 16px 24px 20px;
        border-top: var(--w-hair) solid var(--w-rule);
        color: var(--w-soft);
    }

    .remove {
        position: relative;
        z-index: 1;
        display: grid;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        margin-right: -12px;
        border-radius: var(--w-radius-pill);
        color: var(--w-soft);
        transition:
            color var(--w-fast) var(--w-ease),
            background-color var(--w-fast) var(--w-ease);
    }

    .remove:hover {
        background: var(--w-seg);
        color: var(--w-out);
    }

    .remove :global(svg) {
        width: 16px;
        height: 16px;
    }

    .closing {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        gap: 8px 32px;
        margin: 0;
        padding: 16px 24px;
        border-top: var(--w-hair) solid var(--w-rule);
    }

    .closing .label {
        flex: 1 1 auto;
    }

    .closing dt {
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 600;
        line-height: 16px;
        letter-spacing: 0.06em;
        text-transform: uppercase;
    }

    .closing .label dt {
        color: var(--w-ink);
        font-weight: 800;
        letter-spacing: 0.12em;
    }

    .closing dd {
        margin: 0;
    }

    .closing .net {
        color: var(--w-ink);
        font-weight: 800;
    }

    .closing .net.out {
        color: var(--w-out);
    }

    footer {
        padding: 0 24px 16px;
    }

    footer p {
        max-width: 48ch;
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    /* Phone: chip, title and amount; date and balance on a second line. */
    @media (max-width: 899.98px) {
        .title {
            display: -webkit-box;
            -webkit-box-orient: vertical;
            -webkit-line-clamp: 2;
            line-clamp: 2;
            white-space: normal;
        }

        header {
            padding: 16px 16px 12px;
        }

        .day {
            padding: 12px 16px 4px;
        }

        .row {
            grid-template-columns: 44px minmax(0, 1fr) auto;
            column-gap: 12px;
            row-gap: 0;
            padding: 8px 16px;
        }

        .row.removable {
            grid-template-columns: 44px minmax(0, 1fr) auto 44px;
            padding-right: 4px;
        }

        /* The delete button takes the wallet's room; the store name matters more. */
        .row.removable .extra {
            display: none;
        }

        .row.dates {
            grid-template-areas:
                'chip entry amount'
                'chip date bal';
        }

        .row.dates .chip {
            grid-area: chip;
        }

        .row.dates .entry {
            grid-area: entry;
        }

        .row.dates .amount {
            grid-area: amount;
        }

        .row.dates .date {
            grid-area: date;
            line-height: 20px;
        }

        .row.dates .bal {
            grid-area: bal;
            font-size: 13px;
            line-height: 20px;
        }

        /* The label takes its own line, the three figures the next. */
        .closing .label {
            flex-basis: 100%;
        }

        .remove {
            margin-right: 0;
        }

        .none,
        .closing,
        footer {
            padding-inline: 16px;
        }
    }
</style>
