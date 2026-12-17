<script lang="ts">
    import type { Category } from '../lib/types';

    // Category subtotals with a thin bar each; the bar is the category's
    // share of the largest one, in its hue.
    let { heading, items, empty }: { heading: string; items: Category[]; empty: string } = $props();
</script>

<section class="categories">
    <h2>{heading}</h2>
    {#if items.length}
        <ul>
            {#each items as item (item.name)}
                <li>
                    <span class="name">{item.name}</span>
                    <span class="figures total">{item.totalLabel}</span>
                    <span class="track" aria-hidden="true">
                        <span class="fill" style:width="{item.share * 100}%" style:background="var(--w-hue-{item.hue})"
                        ></span>
                    </span>
                </li>
            {/each}
        </ul>
    {:else}
        <p class="empty">{empty}</p>
    {/if}
</section>

<style>
    h2 {
        padding-bottom: 8px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    li {
        display: grid;
        grid-template-columns: minmax(0, 1fr) auto;
        gap: 8px 12px;
        align-items: baseline;
        padding: 12px 0;
        border-bottom: var(--w-hair) solid var(--w-rule);
    }

    .name {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .total {
        font-size: 16px;
    }

    .track {
        grid-column: 1 / -1;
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
        padding: 12px 0;
        border-bottom: var(--w-hair) solid var(--w-rule);
        color: var(--w-soft);
    }
</style>
