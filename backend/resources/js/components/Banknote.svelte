<script lang="ts">
    import Rosette from './Rosette.svelte';

    // The page's banknote panel: kicker, the narrow amount, a serial line and a
    // column of side figures, over a rosette. The amount is the server's label;
    // the "Rp" prefix is only moved into a small unit.
    let {
        kicker,
        amount,
        serial,
        side,
    }: { kicker: string; amount: string; serial: string; side: { label: string; value: string }[] } = $props();

    const split = $derived.by(() => {
        const m = /^([+\-−]?)Rp\s+(.*)$/.exec(amount);

        return m ? { sign: m[1], unit: 'Rp', number: m[2] } : { sign: '', unit: '', number: amount };
    });
</script>

<section class="note" aria-label={kicker}>
    <div class="rosette" aria-hidden="true"><Rosette stroke={0.5} /></div>
    <div class="frame" aria-hidden="true"></div>

    <div class="main">
        <p class="kicker">{kicker}</p>
        <p class="amount" style:--chars={split.number.length}>
            {#if split.unit}<small>{split.sign}{split.unit}</small>{/if}<span>{split.number}</span>
        </p>
        <p class="serial">{serial}</p>
    </div>

    <dl class="side">
        {#each side as item (item.label)}
            <div>
                <dt>{item.label}</dt>
                <dd>{item.value}</dd>
            </div>
        {/each}
    </dl>
</section>

<style>
    .note {
        position: relative;
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(200px, 250px);
        gap: 24px;
        min-height: 216px;
        padding: 26px 32px;
        overflow: hidden;
        container-type: inline-size;
        --room: 100cqi - 274px;
        border: 1px solid var(--w-cover-rule);
        border-radius: 24px;
        background: var(--w-cover);
        color: var(--w-on-cover);
    }

    .rosette {
        position: absolute;
        top: -200px;
        right: -90px;
        width: 400px;
        height: 400px;
        color: var(--w-cover-soft);
        opacity: 0.5;
        /* Fades out before the side figures, which keep a clean field. */
        mask-image: linear-gradient(to bottom, black 45%, transparent 75%);
        pointer-events: none;
    }

    .frame {
        position: absolute;
        inset: 10px;
        border: 1px solid var(--w-cover-rule);
        border-radius: 16px;
        pointer-events: none;
    }

    .main,
    .side {
        position: relative;
        min-width: 0;
    }

    .kicker {
        color: var(--w-cover-soft);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.14em;
        text-transform: uppercase;
    }

    .amount {
        margin-top: 12px;
        /* Shrinks to keep a long figure on one line: 52px for the unit, then
           0.5em a character (digits and dots at this width and tracking). */
        font-size: min(clamp(48px, 8.5cqi, 68px), (var(--room) - 52px) / (var(--chars) * 0.5));
        font-weight: 800;
        font-stretch: 78%;
        line-height: 1.1;
        letter-spacing: 0.02em;
        font-variant-numeric: tabular-nums;
        overflow-wrap: anywhere;
    }

    .amount small {
        margin-right: 10px;
        font-size: 26px;
        font-stretch: 100%;
        letter-spacing: 0;
    }

    .serial {
        margin-top: 8px;
        color: var(--w-cover-soft);
        font-size: 13px;
        line-height: 16px;
        letter-spacing: 0.3em;
    }

    .side {
        display: grid;
        align-content: end;
        gap: 12px;
        margin: 0;
        text-align: right;
    }

    dt {
        color: var(--w-cover-soft);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.14em;
        text-transform: uppercase;
    }

    dd {
        margin: 0;
        font-size: 22px;
        font-weight: 700;
        font-stretch: 90%;
        line-height: 28px;
        font-variant-numeric: tabular-nums;
        overflow-wrap: anywhere;
    }

    /* Wide: the rosette is the note's medallion, whole, between the amount and
       the side figures. */
    @container (min-width: 1000px) {
        .rosette {
            top: 50%;
            right: auto;
            left: 58%;
            width: 184px;
            height: 184px;
            opacity: 0.7;
            transform: translate(-50%, -50%);
            mask-image: none;
        }
    }

    /* Phone: the side column stacks below the amount. */
    @media (max-width: 899.98px) {
        .note {
            grid-template-columns: minmax(0, 1fr);
            gap: 20px;
            padding: 22px 20px;
            --room: 100cqi;
        }

        .side {
            align-content: start;
            text-align: left;
        }

        .rosette {
            top: -110px;
            right: -110px;
            mask-image: none;
            /* Runs under the text here, so fainter. */
            opacity: 0.25;
        }
    }
</style>
