<script lang="ts">
    import ChevronRight from '@lucide/svelte/icons/chevron-right';
    import Download from '@lucide/svelte/icons/download';
    import Button from '../components/Button.svelte';

    let { apkAvailable }: { apkAvailable: boolean } = $props();
</script>

<!-- The passbook's cover, closed: no shell, one way in. -->
<main class="cover">
    <div class="plate">
        <h1>Wangku</h1>
        <p>Type less. Snap receipts. Know your money.</p>
        <div class="ways">
            <Button href="/login">Sign in<ChevronRight strokeWidth={2} /></Button>
            <!-- A plain link: the APK is a file, not an Inertia page. -->
            {#if apkAvailable}
                <a class="apk" href="/unduh/apk"><Download strokeWidth={2} />Download for Android</a>
            {:else}
                <span class="apk off" aria-disabled="true" title="The APK is not uploaded yet">
                    <Download strokeWidth={2} />Download for Android · coming soon
                </span>
            {/if}
        </div>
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

    /* Two sizes: the wordmark, and 15 for the line and the two ways in. */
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

    .ways {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        gap: 12px;
        margin-top: 8px;
    }

    /* The cover is the same violet in both themes, so its controls are too:
       Sign in is a cover-ink plate (9.8:1), the download a hairline outline. */
    .ways :global(.button) {
        border-width: var(--w-hair);
        border-radius: var(--w-radius);
        padding: 0 20px;
        font-weight: 600;
        border-color: var(--w-cover-ink);
        background: var(--w-cover-ink);
        color: var(--w-cover);
    }

    .ways :global(.button:hover) {
        border-color: var(--w-cover-soft);
        background: var(--w-cover-soft);
    }

    .apk {
        display: inline-flex;
        align-items: center;
        gap: 8px;
        min-height: var(--w-tap);
        padding: 0 20px;
        border: var(--w-hair) solid var(--w-cover-soft);
        border-radius: var(--w-radius);
        color: var(--w-cover-ink);
        font-weight: 600;
        transition: background-color var(--w-fast) var(--w-ease);
    }

    a.apk:hover {
        background: var(--w-cover-rule);
    }

    .apk.off {
        border-color: var(--w-cover-rule);
        color: var(--w-cover-soft);
        cursor: not-allowed;
    }

    .apk :global(svg) {
        width: 18px;
        height: 18px;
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
