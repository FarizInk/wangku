<script lang="ts">
    import type { Category, Direction } from '../lib/types';
    import { initials } from '../lib/banknote';
    import Chip from './Chip.svelte';

    // Category subtotals on a white panel, one chip row each, with a thin bar
    // that is the category's share of the largest one, in its hue. "Uncategorized" has none: its
    // chip is the direction's, as on its rows.
    let {
        heading,
        items,
        empty,
        direction,
    }: { heading: string; items: Category[]; empty: string; direction: Direction } = $props();

    const label = (item: Category) =>
        item.hue === null ? (direction === 'out' ? 'OUT' : 'IN') : initials(item.name);
    const fill = (item: Category) => (item.hue === null ? `var(--w-${direction}-fill)` : `var(--w-hue-${item.hue})`);
</script>

<section class="categories">
    <h2>{heading}</h2>
    {#if items.length}
        <ul>
            {#each items as item (item.name)}
                <li>
                    <Chip text={label(item)} hue={item.hue} {direction} />
                    <span class="name">{item.name}</span>
                    <span class="money total">{item.totalLabel}</span>
                    <span class="track" aria-hidden="true">
                        <span class="fill" style:width="{item.share * 100}%" style:background={fill(item)}></span>
                    </span>
                </li>
            {/each}
        </ul>
    {:else}
        <p class="empty">{empty}</p>
    {/if}
</section>

<style>
    .categories {
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        overflow: hidden;
    }

    h2 {
        padding: 20px 24px 12px;
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    li {
        display: grid;
        grid-template-columns: 44px minmax(0, 1fr) auto;
        gap: 8px 12px;
        align-items: center;
        padding: 12px 24px;
        border-top: var(--w-hair) solid var(--w-rule);
    }

    .name {
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .track {
        grid-column: 2 / -1;
        position: relative;
        height: 4px;
        border-radius: 2px;
        background: var(--w-rule);
        overflow: hidden;
    }

    .fill {
        position: absolute;
        inset: 0 auto 0 0;
        border-radius: 2px;
        transform-origin: left;
        animation: wipe var(--w-base) var(--w-ease) both;
    }

    @keyframes wipe {
        from {
            transform: scaleX(0);
        }
    }

    .empty {
        padding: 12px 24px 16px;
        border-top: var(--w-hair) solid var(--w-rule);
        color: var(--w-soft);
    }

    @media (max-width: 899.98px) {
        h2 {
            padding: 16px 16px 12px;
        }

        li,
        .empty {
            padding-inline: 16px;
        }
    }
</style>
