<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import { tick, untrack, type Snippet } from 'svelte';
    import ArrowDownLeft from '@lucide/svelte/icons/arrow-down-left';
    import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
    import Check from '@lucide/svelte/icons/check';
    import CircleAlert from '@lucide/svelte/icons/circle-alert';
    import Paperclip from '@lucide/svelte/icons/paperclip';
    import Plus from '@lucide/svelte/icons/plus';
    import X from '@lucide/svelte/icons/x';
    import { group, readAmount } from '../lib/amount';
    import type { SlipProps, TxItem, TxValues } from '../lib/types';
    import Button from './Button.svelte';
    import Rosette from './Rosette.svelte';

    // The banknote slip: one form of pill fields for recording and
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

    // Switching direction swaps the category list; a pick that is not in it
    // falls back to "No category", never to one the user did not choose.
    $effect(() => {
        if (!options.some((c) => c.id === f.kategori)) f.kategori = '';
    });

    type Typed = Event & { currentTarget: HTMLInputElement };

    function typeAmount(event: Typed) {
        f.amount = readAmount(event.currentTarget);
        manual = true;
    }

    function typeRow(row: Row, field: 'unit_price' | 'line_total', event: Typed) {
        row[field] = readAmount(event.currentTarget);
        resum();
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
    {#if errors[name]}<p class="field-error" id={id(`${name}-error`)}>{errors[name]}</p>{/if}
{/snippet}

<form class="slip" onsubmit={submit} bind:this={form}>
    <header class="top"><h1>{heading}</h1></header>

    <div class="grid">
        <div class="main">
            <fieldset class="seg direction">
                <legend class="sr-only">Direction</legend>
                <label class="seg-option out">
                    <input class="sr-only" type="radio" name="arah" value="out" bind:group={f.arah} />
                    <ArrowUpRight strokeWidth={2} />Out
                </label>
                <label class="seg-option in">
                    <input class="sr-only" type="radio" name="arah" value="in" bind:group={f.arah} />
                    <ArrowDownLeft strokeWidth={2} />In
                </label>
            </fieldset>

            <div class="field">
                <label class="field-label" for={id('amount')}>Amount</label>
                <div class="amount {f.arah}" class:bad={errors.amount}>
                    <span class="mark" aria-hidden="true"><Rosette /></span>
                    <span class="rp" aria-hidden="true">Rp</span>
                    <input
                        id={id('amount')}
                        class="money"
                        type="text"
                        inputmode="numeric"
                        autocomplete="off"
                        placeholder="0"
                        required
                        value={group(f.amount)}
                        oninput={typeAmount}
                        aria-invalid={errors.amount ? 'true' : undefined}
                        aria-describedby={errors.amount ? id('amount-error') : undefined}
                    />
                </div>
                {@render problem('amount')}
            </div>

            <div class="pair">
                <div class="field">
                    <label class="field-label" for={id('tanggal')}>Date</label>
                    <input
                        id={id('tanggal')}
                        class="field-input"
                        type="date"
                        required
                        bind:value={f.tanggal}
                        aria-invalid={errors.tanggal ? 'true' : undefined}
                        aria-describedby={errors.tanggal ? id('tanggal-error') : undefined}
                    />
                    {@render problem('tanggal')}
                </div>
                <div class="field">
                    <label class="field-label" for={id('dompet')}>Wallet</label>
                    <input
                        id={id('dompet')}
                        class="field-input"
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
                    <label class="field-label" for={id('kategori')}>Category</label>
                    <select
                        id={id('kategori')}
                        class="field-input"
                        bind:value={f.kategori}
                        aria-invalid={errors.kategori ? 'true' : undefined}
                        aria-describedby={errors.kategori ? id('kategori-error') : undefined}
                    >
                        <option value="">No category</option>
                        {#each options as option (option.id)}
                            <option value={option.id}>{option.name}</option>
                        {/each}
                    </select>
                    {@render problem('kategori')}
                </div>
                <div class="field">
                    <label class="field-label" for={id('kategori_baru')}>New category</label>
                    <input
                        id={id('kategori_baru')}
                        class="field-input"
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
                    <label class="field-label" for={id('pihak')}>{f.arah === 'in' ? 'From whom' : 'Store'}</label>
                    <input id={id('pihak')} class="field-input" type="text" placeholder="Optional" bind:value={f.pihak} />
                </div>
                <div class="field">
                    <label class="field-label" for={id('title')}>Title</label>
                    <input id={id('title')} class="field-input" type="text" placeholder="Optional" bind:value={f.title} />
                </div>
            </div>

            <div class="field">
                <label class="field-label" for={id('catatan')}>Note</label>
                <textarea id={id('catatan')} class="field-input" rows="2" bind:value={f.catatan}></textarea>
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
                                class="field-input dense name"
                                type="text"
                                placeholder="Item"
                                aria-label="Item {index + 1} name"
                                bind:value={row.nama}
                            />
                            <input
                                class="field-input dense num qty"
                                type="text"
                                inputmode="decimal"
                                placeholder="Qty"
                                aria-label="Item {index + 1} quantity"
                                bind:value={row.qty}
                                oninput={resum}
                            />
                            <input
                                class="field-input dense num price"
                                type="text"
                                inputmode="numeric"
                                placeholder="Price"
                                aria-label="Item {index + 1} price"
                                value={group(row.unit_price)}
                                oninput={(event) => typeRow(row, 'unit_price', event)}
                            />
                            <input
                                class="field-input dense num sub"
                                type="text"
                                inputmode="numeric"
                                placeholder="Subtotal"
                                aria-label="Item {index + 1} subtotal"
                                value={group(row.line_total)}
                                oninput={(event) => typeRow(row, 'line_total', event)}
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
                    <span><strong>Not saved.</strong> {notices || 'Fix the marked fields.'}</span>
                </p>
            {/if}
            <div class="actions">
                <Button variant="primary" size="lg" type="submit" disabled={processing}><Check strokeWidth={2} />{submitLabel}</Button>
                <Button size="lg" href={cancelHref}>Cancel</Button>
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
        font-weight: 800;
        font-stretch: 108%;
        line-height: 32px;
        letter-spacing: -0.01em;
    }

    .grid {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 360px;
        grid-template-areas: 'main margin';
        gap: 32px;
        align-items: start;
    }

    /* The slip is a white sheet on the page ground. */
    .main {
        grid-area: main;
        display: grid;
        gap: 24px;
        min-width: 0;
        padding: 28px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 18px;
        background: var(--w-sheet);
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

    /* Out | In: the global segmented pill; the chosen side takes its own
       fill and keeps its arrow, so colour is never the only cue. */
    .direction {
        min-width: 0;
        margin: 0;
        border: 0;
    }

    .direction :global(svg) {
        width: 18px;
        height: 18px;
    }

    /* The amount: a pill bordered in the direction colour, a faint rosette
       clipped at its right, and the figure in the narrow money face. */
    .amount {
        position: relative;
        display: flex;
        align-items: center;
        gap: 10px;
        height: 72px;
        padding: 0 24px;
        overflow: hidden;
        border: 2px solid var(--w-ink);
        border-radius: var(--w-radius-pill);
        background: var(--w-sheet);
        color: var(--w-ink);
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .amount.out {
        border-color: var(--w-out);
        color: var(--w-out);
    }

    .amount.in {
        border-color: var(--w-in);
        color: var(--w-in);
    }

    /* Error: a --w-out tint fill, a --w-out outer ring and ink figures, so it
       reads the same in Out and In and in both themes (ink on the tint is
       well above 4.5:1; the border alone could not tell Out from bad). */
    .amount.bad {
        border-color: var(--w-out);
        background: color-mix(in srgb, var(--w-out) 10%, var(--w-sheet));
        color: var(--w-ink);
        outline: 2px solid var(--w-out);
        outline-offset: 2px;
    }

    .amount:has(input:focus-visible) {
        outline: 2px solid var(--w-field-focus);
        outline-offset: 2px;
    }

    .mark {
        position: absolute;
        top: 50%;
        right: -34px;
        width: 120px;
        height: 120px;
        opacity: 0.12;
        pointer-events: none;
        transform: translateY(-50%);
    }

    .rp {
        position: relative;
        color: var(--w-soft);
        font-size: 16px;
        font-weight: 700;
    }

    .amount input {
        position: relative;
        flex: 1;
        min-width: 0;
        padding: 0;
        border: 0;
        background: none;
        color: inherit;
        font-size: 40px;
        line-height: 48px;
        text-align: right;
    }

    .amount input::placeholder {
        color: var(--w-soft);
        opacity: 1;
    }

    .amount input:focus-visible {
        outline: none;
    }

    /* Items: the same section heading as the other panels. */
    .items {
        display: grid;
        gap: 8px;
    }

    .items-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 16px;
        border-bottom: var(--w-hair) solid var(--w-rule);
    }

    h2 {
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
        padding-inline: 18px;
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
            gap: 24px;
        }
    }

    /* Phone: everything stacks, the fields first, Save and Cancel under them. */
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
            gap: 24px;
        }

        .main {
            padding: 20px 16px;
        }
    }

    @media (max-width: 599.98px) {
        .pair {
            grid-template-columns: minmax(0, 1fr);
            gap: 24px;
        }

        .amount {
            padding: 0 20px;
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
