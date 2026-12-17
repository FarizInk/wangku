<script lang="ts">
    import ChevronRight from '@lucide/svelte/icons/chevron-right';
    import Button from '../components/Button.svelte';
</script>

<!-- The passbook's cover, closed: no shell, one way in. -->
<main class="cover">
    <div class="plate">
        <h1>Wangku</h1>
        <p>Type less. Snap receipts. Know your money.</p>
        <Button href="/login">Sign in<ChevronRight strokeWidth={2} /></Button>
    </div>
</main>

<style>
    /* Cover violet with the rail's guilloche, full bleed; a hairline frame
       inset like the embossed border of a passbook cover. */
    .cover {
        position: relative;
        isolation: isolate;
        display: grid;
        place-items: center;
        min-height: 100dvh;
        padding: 24px;
        background: var(--w-cover);
        color: var(--w-cover-ink);
    }

    .cover::before {
        content: '';
        position: absolute;
        inset: 0;
        z-index: -1;
        opacity: 0.16;
        background:
            repeating-radial-gradient(circle at 110% 30%, transparent 0 6px, var(--w-cover-ink) 6px 7px),
            repeating-radial-gradient(circle at -20% 100%, transparent 0 9px, var(--w-cover-ink) 9px 10px);
        -webkit-mask: radial-gradient(ellipse at center, transparent 30%, #000 85%);
        mask: radial-gradient(ellipse at center, transparent 30%, #000 85%);
        pointer-events: none;
    }

    .cover::after {
        content: '';
        position: absolute;
        inset: 24px;
        border: var(--w-hair) solid var(--w-cover-rule);
        border-radius: var(--w-radius);
        pointer-events: none;
    }

    .plate {
        display: grid;
        justify-items: center;
        gap: 24px;
        text-align: center;
        animation: rise var(--w-base) var(--w-ease) both;
    }

    /* Two sizes: the wordmark, and 15 for the line and the button. */
    h1 {
        font-size: clamp(64px, 12vw, 160px);
        font-weight: 800;
        font-stretch: 112%;
        line-height: 1;
        letter-spacing: -0.03em;
    }

    p {
        max-width: 36ch;
        color: var(--w-cover-soft);
    }

    .plate :global(.button) {
        margin-top: 8px;
        border-color: var(--w-tab);
        background: var(--w-tab);
        color: var(--w-tab-ink);
    }

    .plate :global(.button:hover) {
        border-color: var(--w-cover-ink);
    }

    @keyframes rise {
        from {
            opacity: 0;
            transform: translateY(8px);
        }
    }

    @media (max-width: 899.98px) {
        .cover::after {
            inset: 12px;
        }

        .plate {
            gap: 20px;
        }
    }
</style>
