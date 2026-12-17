<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import { tick, untrack, type Snippet } from 'svelte';
    import ArrowDownLeft from '@lucide/svelte/icons/arrow-down-left';
    import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
    import Check from '@lucide/svelte/icons/check';
    import ChevronDown from '@lucide/svelte/icons/chevron-down';
    import CircleAlert from '@lucide/svelte/icons/circle-alert';
    import Paperclip from '@lucide/svelte/icons/paperclip';
    import Plus from '@lucide/svelte/icons/plus';
    import X from '@lucide/svelte/icons/x';
    import type { SlipProps, TxItem, TxValues } from '../lib/types';
    import Button from './Button.svelte';

    // The deposit / withdrawal slip: one ruled form for recording and
    // editing an entry. `extra` adds buttons under Cancel (Edit's Delete).
    // Errors arrive in the page's `errors` prop, keyed by field name.
    let {
        heading,
        action,
        values,
        categories,
        wallets,
        photoId,
        submitLabel,
        cancelHref = '/',
        extra,
    }: SlipProps & { heading: string; cancelHref?: string; extra?: Snippet } = $props();

    const uid = $props.id();
    const id = (name: string) => `${uid}-${name}`;

    type Row = TxItem & { key: number };

    // The slip owns its draft: the props only seed it, and a rejected save
    // keeps what was typed (the visit preserves state on errors).
    const seed = untrack(() => values);
    let serial = 0;
    let f = $state<Omit<TxValues, 'items'>>({ ...seed });
    let rows = $state<Row[]>(seed.items.map((row) => ({ ...row, key: serial++ })));
    // Item rows sum into the amount until the amount is typed by hand (or
    // arrives filled, from a stored entry or a scan).
    let manual = $state(seed.amount !== '');
    let processing = $state(false);
    let form: HTMLFormElement | undefined = $state();

    const options = $derived(categories.filter((c) => c.arah === f.arah));
    const errors = $derived((page.props.errors ?? {}) as Record<string, string>);
    const failed = $derived(Object.keys(errors).length > 0);
    const notices = $derived([errors.form, errors.photo].filter(Boolean).join(' '));

    // Switching direction swaps the category list; keep the pick when it
    // still exists, else offer the first of the new list.
    $effect(() => {
        if (!options.some((c) => c.id === f.kategori)) f.kategori = options[0]?.id ?? '';
    });

    function digits(event: Event & { currentTarget: HTMLInputElement }) {
        f.amount = event.currentTarget.value.replace(/\D/g, '');
        event.currentTarget.value = f.amount;
        manual = true;
    }

    function resum() {
        if (manual || rows.length === 0) return;
        const sum = rows.reduce((total, row) => {
            if (row.line_total.trim() !== '') return total + (Number(row.line_total) || 0);

            return total + (Number(row.qty) || 0) * (parseInt(row.unit_price, 10) || 0);
        }, 0);
        f.amount = String(Math.round(sum));
    }

    function addRow() {
        rows.push({ key: serial++, nama: '', qty: '', unit_price: '', line_total: '' });
    }

    function removeRow(key: number) {
        rows = rows.filter((row) => row.key !== key);
        resum();
    }

    function submit(event: SubmitEvent) {
        event.preventDefault();
        if (processing) return;
        router.post(
            action,
            { ...$state.snapshot(f), items: rows.map(({ key: _key, ...row }) => $state.snapshot(row)) },
            {
                preserveScroll: true,
                preserveState: 'errors',
                onStart: () => (processing = true),
                onFinish: () => (processing = false),
                // Put the cursor on the first field that was sent back.
                onError: async () => {
                    await tick();
                    form?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
                },
            },
        );
    }
</script>

{#snippet problem(name: string)}
    {#if errors[name]}<p class="error" id={id(`${name}-error`)}>{errors[name]}</p>{/if}
{/snippet}

<form class="slip" onsubmit={submit} bind:this={form}>
    <header class="top"><h1>{heading}</h1></header>

    <div class="grid">
        <div class="main">
            <fieldset class="direction">
                <legend class="sr-only">Direction</legend>
                <label class="out" class:on={f.arah === 'out'}>
                    <input class="sr-only" type="radio" name="arah" value="out" bind:group={f.arah} />
                    <ArrowUpRight strokeWidth={2} />Out
                </label>
                <label class="in" class:on={f.arah === 'in'}>
                    <input class="sr-only" type="radio" name="arah" value="in" bind:group={f.arah} />
                    <ArrowDownLeft strokeWidth={2} />In
                </label>
            </fieldset>

            <div class="field amount-field">
                <label for={id('amount')}>Amount</label>
                <div class="amount {f.arah}" class:bad={errors.amount}>
                    <span class="rp" aria-hidden="true">Rp</span>
                    <input
                        id={id('amount')}
                        class="figures"
                        type="text"
                        inputmode="numeric"
                        autocomplete="off"
                        placeholder="0"
                        required
                        value={f.amount}
                        oninput={digits}
                        aria-invalid={errors.amount ? 'true' : undefined}
                        aria-describedby={errors.amount ? id('amount-error') : undefined}
                    />
                </div>
                {@render problem('amount')}
            </div>

            <div class="pair">
                <div class="field">
                    <label for={id('tanggal')}>Date</label>
                    <input
                        id={id('tanggal')}
                        class="control"
                        type="date"
                        required
                        bind:value={f.tanggal}
                        aria-invalid={errors.tanggal ? 'true' : undefined}
                        aria-describedby={errors.tanggal ? id('tanggal-error') : undefined}
                    />
                    {@render problem('tanggal')}
                </div>
                <div class="field">
                    <label for={id('dompet')}>Wallet</label>
                    <input
                        id={id('dompet')}
                        class="control"
                        type="text"
                        list={id('wallets')}
                        placeholder="Cash, GoPay, BCA…"
                        autocomplete="off"
                        bind:value={f.dompet}
                    />
                    <datalist id={id('wallets')}>
                        {#each wallets as wallet (wallet)}<option value={wallet}></option>{/each}
                    </datalist>
                </div>
            </div>

            <div class="pair">
                <div class="field">
                    <label for={id('kategori')}>Category</label>
                    <div class="select">
                        <select
                            id={id('kategori')}
                            class="control"
                            bind:value={f.kategori}
                            aria-invalid={errors.kategori ? 'true' : undefined}
                            aria-describedby={errors.kategori ? id('kategori-error') : undefined}
                        >
                            {#each options as option (option.id)}
                                <option value={option.id}>{option.name}</option>
                            {/each}
                        </select>
                        <ChevronDown strokeWidth={2} />
                    </div>
                    {@render problem('kategori')}
                </div>
                <div class="field">
                    <label for={id('kategori_baru')}>New category</label>
                    <input
                        id={id('kategori_baru')}
                        class="control"
                        type="text"
                        placeholder="Optional"
                        autocomplete="off"
                        bind:value={f.kategori_baru}
                        aria-invalid={errors.kategori_baru ? 'true' : undefined}
                        aria-describedby={errors.kategori_baru ? id('kategori_baru-error') : undefined}
                    />
                    {@render problem('kategori_baru')}
                </div>
            </div>

            <div class="pair">
                <div class="field">
                    <label for={id('pihak')}>{f.arah === 'in' ? 'From whom' : 'Store'}</label>
                    <input id={id('pihak')} class="control" type="text" placeholder="Optional" bind:value={f.pihak} />
                </div>
                <div class="field">
                    <label for={id('title')}>Title</label>
                    <input id={id('title')} class="control" type="text" placeholder="Optional" bind:value={f.title} />
                </div>
            </div>

            <div class="field">
                <label for={id('catatan')}>Note</label>
                <textarea id={id('catatan')} class="control" rows="2" bind:value={f.catatan}></textarea>
            </div>

            <section class="items" aria-labelledby={id('items')}>
                <div class="items-head">
                    <h2 id={id('items')}>Items</h2>
                    <button type="button" class="add" onclick={addRow}><Plus strokeWidth={2} />Add item</button>
                </div>
                {#if rows.length === 0}
                    <p class="hint">Add lines to total the amount for you.</p>
                {:else}
                    <div class="line heads" aria-hidden="true">
                        <span>Item</span><span class="num">Qty</span><span class="num">Price</span><span class="num">Subtotal</span>
                    </div>
                    {#each rows as row, index (row.key)}
                        <div class="line">
                            <input
                                class="control name"
                                type="text"
                                placeholder="Item"
                                aria-label="Item {index + 1} name"
                                bind:value={row.nama}
                            />
                            <input
                                class="control num qty"
                                type="text"
                                inputmode="decimal"
                                placeholder="Qty"
                                aria-label="Item {index + 1} quantity"
                                bind:value={row.qty}
                                oninput={resum}
                            />
                            <input
                                class="control num price"
                                type="text"
                                inputmode="numeric"
                                placeholder="Price"
                                aria-label="Item {index + 1} price"
                                bind:value={row.unit_price}
                                oninput={resum}
                            />
                            <input
                                class="control num sub"
                                type="text"
                                inputmode="numeric"
                                placeholder="Subtotal"
                                aria-label="Item {index + 1} subtotal"
                                bind:value={row.line_total}
                                oninput={resum}
                            />
                            <button
                                type="button"
                                class="remove"
                                aria-label="Remove item {index + 1}"
                                onclick={() => removeRow(row.key)}><X strokeWidth={2} /></button
                            >
                        </div>
                    {/each}
                {/if}
                {@render problem('items')}
            </section>
        </div>

        <aside class="margin" aria-label="Save">
            {#if failed}
                <p class="alert" role="alert">
                    <CircleAlert strokeWidth={2} />
                    <span><strong>Not saved.</strong> {notices || 'Fix the fields marked below.'}</span>
                </p>
            {/if}
            <div class="actions">
                <Button variant="primary" type="submit" disabled={processing}><Check strokeWidth={2} />{submitLabel}</Button>
                <Button href={cancelHref}>Cancel</Button>
                {@render extra?.()}
            </div>
            {#if photoId}
                <p class="receipt">
                    <Paperclip strokeWidth={2} />
                    <span>Receipt attached · <a href="/photo/{photoId}" target="_blank" rel="noopener">view photo</a></span>
                </p>
            {/if}
        </aside>
    </div>
</form>

<style>
    .slip {
        max-width: 1312px;
    }

    .top {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
        margin-bottom: 32px;
    }

    h1 {
        font-size: 28px;
        font-weight: 700;
        font-stretch: 90%;
        line-height: 32px;
        letter-spacing: -0.02em;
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
        gap: 24px;
        min-width: 0;
    }

    .margin {
        grid-area: margin;
        display: grid;
        gap: 16px;
    }

    .pair {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 24px;
    }

    /* Out | In: the chosen side takes its own colour (border, text, tint)
       and keeps its arrow, so colour is never the only cue. */
    .direction {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 8px;
        min-width: 0;
        margin: 0;
        padding: 0;
        border: 0;
    }

    .direction label {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: var(--w-tap);
        border: 2px solid transparent;
        border-radius: var(--w-radius);
        background: var(--w-sunken);
        color: var(--w-soft);
        font-weight: 600;
        cursor: pointer;
        transition:
            background-color var(--w-fast) var(--w-ease),
            border-color var(--w-fast) var(--w-ease),
            color var(--w-fast) var(--w-ease);
    }

    .direction label:hover {
        color: var(--w-ink);
    }

    .direction label:has(input:focus-visible) {
        outline: 2px solid var(--w-link);
        outline-offset: 2px;
    }

    .direction .on {
        font-weight: 700;
    }

    /* The label stays ink (12:1 on the tint); the tone is carried by the
       border and the arrow, which need only 3:1. */
    .direction .on {
        color: var(--w-ink);
    }

    .direction .out.on {
        border-color: var(--w-out);
        background: color-mix(in srgb, var(--w-out) 10%, var(--w-sunken));
    }

    .direction .in.on {
        border-color: var(--w-in);
        background: color-mix(in srgb, var(--w-in) 10%, var(--w-sunken));
    }

    .direction .out.on :global(svg) {
        color: var(--w-out);
    }

    .direction .in.on :global(svg) {
        color: var(--w-in);
    }

    .direction :global(svg) {
        width: 18px;
        height: 18px;
    }

    .field {
        min-width: 0;
    }

    .field label {
        display: block;
        margin-bottom: 4px;
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    /* Ruled fields: a sunken fill written on a line. The line is the
       field's edge, dark enough to find (3:1); focus turns it brand. */
    .control {
        display: block;
        width: 100%;
        min-height: var(--w-tap);
        padding: 10px 12px;
        border: 0;
        border-bottom: var(--w-hair) solid var(--w-soft);
        border-radius: 0;
        background: var(--w-sunken);
        color: var(--w-ink);
        font: inherit;
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .control::placeholder {
        color: var(--w-soft);
        opacity: 1;
    }

    .control:focus {
        border-bottom-color: var(--w-brand);
    }

    .control[aria-invalid='true'] {
        border-bottom-color: var(--w-out);
    }

    textarea.control {
        min-height: 88px;
        resize: vertical;
    }

    .select {
        position: relative;
    }

    select.control {
        appearance: none;
        padding-right: 40px;
        text-overflow: ellipsis;
    }

    .select :global(svg) {
        position: absolute;
        top: 50%;
        right: 12px;
        width: 18px;
        height: 18px;
        color: var(--w-soft);
        pointer-events: none;
        transform: translateY(-50%);
    }

    .error {
        margin-top: 4px;
        color: var(--w-out);
        font-size: 13px;
        line-height: 16px;
    }

    /* The amount, set in the dot-matrix face at display size. */
    .amount {
        display: flex;
        align-items: baseline;
        gap: 12px;
        padding: 8px 16px 12px;
        border-bottom: var(--w-hair) solid var(--w-soft);
        background: var(--w-sunken);
        color: var(--w-ink);
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .amount.out {
        color: var(--w-out);
    }

    .amount.in {
        color: var(--w-in);
    }

    .amount:focus-within {
        border-bottom-color: var(--w-brand);
    }

    .amount.bad {
        border-bottom-color: var(--w-out);
    }

    .rp {
        color: var(--w-soft);
        font-weight: 600;
    }

    .amount input {
        flex: 1;
        min-width: 0;
        padding: 0;
        border: 0;
        background: none;
        color: inherit;
        font-size: 48px;
        line-height: 56px;
        text-align: right;
    }

    .amount input::placeholder {
        color: var(--w-soft);
        opacity: 1;
    }

    .amount input:focus-visible {
        outline: none;
    }

    .amount:has(input:focus-visible) {
        outline: 2px solid var(--w-link);
        outline-offset: 2px;
    }

    /* Items: the same heading as the other sheets, an ink rule under it. */
    .items {
        display: grid;
        gap: 8px;
    }

    .items-head {
        display: flex;
        align-items: flex-end;
        justify-content: space-between;
        gap: 16px;
        border-bottom: var(--w-hair) solid var(--w-ink);
    }

    h2 {
        padding-bottom: 8px;
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    .add {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        min-height: var(--w-tap);
        margin-bottom: -2px;
        padding: 0 4px;
        color: var(--w-link);
        font-weight: 600;
    }

    .add :global(svg) {
        width: 16px;
        height: 16px;
    }

    .hint {
        color: var(--w-soft);
    }

    .line {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 88px 128px 128px var(--w-tap);
        gap: 8px;
        align-items: center;
    }

    .heads {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .num {
        text-align: right;
    }

    .remove {
        display: grid;
        place-items: center;
        width: var(--w-tap);
        height: var(--w-tap);
        color: var(--w-soft);
        transition: color var(--w-fast) var(--w-ease);
    }

    .remove:hover {
        color: var(--w-out);
    }

    .remove :global(svg) {
        width: 18px;
        height: 18px;
    }

    .actions {
        display: grid;
        gap: 8px;
    }

    .alert {
        display: flex;
        gap: 8px;
        color: var(--w-out);
    }

    .alert :global(svg),
    .receipt :global(svg) {
        width: 18px;
        height: 18px;
        margin-top: 1px;
    }

    .receipt {
        display: flex;
        gap: 8px;
        color: var(--w-soft);
    }

    .receipt a {
        color: var(--w-link);
        text-decoration: underline;
        text-underline-offset: 3px;
    }

    @media (max-width: 1199.98px) and (min-width: 900px) {
        .grid {
            grid-template-columns: minmax(0, 1fr) 300px;
            gap: 32px;
        }
    }

    /* Phone: the fields first, Save and Cancel under them. */
    @media (max-width: 899.98px) {
        .top {
            margin-bottom: 24px;
        }

        h1 {
            font-size: 24px;
            line-height: 28px;
        }

        .grid {
            grid-template-columns: minmax(0, 1fr);
            grid-template-areas:
                'main'
                'margin';
            gap: 32px;
        }
    }

    @media (max-width: 599.98px) {
        .pair {
            grid-template-columns: minmax(0, 1fr);
            gap: 24px;
        }

        .amount input {
            font-size: 40px;
            line-height: 48px;
        }

        .heads {
            display: none;
        }

        /* Name on the first line; quantity, price and subtotal under it. */
        .line {
            grid-template-columns: repeat(3, minmax(0, 1fr)) var(--w-tap);
            grid-template-areas:
                'name name name remove'
                'qty price sub sub';
            padding-bottom: 12px;
            border-bottom: var(--w-hair) solid var(--w-rule);
        }

        .name {
            grid-area: name;
        }

        .qty {
            grid-area: qty;
        }

        .price {
            grid-area: price;
        }

        .sub {
            grid-area: sub;
        }

        .remove {
            grid-area: remove;
        }
    }
</style>
