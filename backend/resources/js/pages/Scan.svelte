<script lang="ts">
    import { page, useForm } from '@inertiajs/svelte';
    import Camera from '@lucide/svelte/icons/camera';
    import CircleAlert from '@lucide/svelte/icons/circle-alert';
    import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
    import ScanLine from '@lucide/svelte/icons/scan-line';
    import Button from '../components/Button.svelte';
    import Slip from '../components/Slip.svelte';
    import type { ScanDraft, ScanProps } from '../lib/types';

    let props: ScanProps = $props();

    const upload = useForm<{ photo: File | null }>({ photo: null });

    // The draft arrives once, in the flash of the upload's redirect. The page
    // keeps it here, so a save that comes back with errors still has every
    // field, item and the photo; a full refresh starts over at the upload.
    let draft = $state<ScanDraft | null>(null);
    let chosen = $state('');

    $effect(() => {
        const flashed = (page.flash as { draft?: ScanDraft } | undefined)?.draft;
        if (flashed) draft = flashed;
    });

    const error = $derived(((page.props.errors ?? {}) as Record<string, string>).photo);

    function choose(event: Event & { currentTarget: HTMLInputElement }) {
        const file = event.currentTarget.files?.[0] ?? null;
        upload.photo = file;
        chosen = file?.name ?? '';
    }

    function read(event: SubmitEvent) {
        event.preventDefault();
        if (!upload.photo || upload.processing) return;
        upload.post('/scan-upload', { forceFormData: true, preserveScroll: true });
    }

    function again() {
        draft = null;
        chosen = '';
        upload.reset();
        upload.clearErrors();
    }
</script>

{#if draft}
    {@const shown = draft}
    <!-- Keyed by the photo, so another receipt never inherits this draft. -->
    {#key shown.photoId}
        {#if shown.warnings.length > 0}
            <ul class="warnings" role="status">
                {#each shown.warnings as warning (warning)}
                    <li><CircleAlert strokeWidth={2} />{warning}</li>
                {/each}
            </ul>
        {/if}
        <Slip
            heading="Scan receipt"
            action="/trx"
            values={shown}
            categories={props.categories}
            wallets={props.wallets}
            submitLabel="Save"
        >
            {#snippet extra()}
                <Button size="lg" onclick={again}><RotateCcw strokeWidth={2} />Scan another</Button>
                <a class="photo" href="/photo/{shown.photoId}" target="_blank" rel="noopener">
                    <img src="/photo/{shown.photoId}" alt="The scanned receipt" />
                </a>
            {/snippet}
        </Slip>
    {/key}
{:else}
    <h1>Scan receipt</h1>
    <form class="upload" onsubmit={read}>
        <div class="field">
            <label class="pick" class:bad={error} for="photo">
                <Camera strokeWidth={2} />
                <span>{chosen || 'Take or choose a receipt photo'}</span>
            </label>
            <input
                id="photo"
                class="file"
                type="file"
                name="photo"
                accept="image/*"
                capture="environment"
                required
                onchange={choose}
                aria-invalid={error ? 'true' : undefined}
                aria-describedby={error ? 'photo-error' : 'photo-help'}
            />
            {#if error}<p class="error" id="photo-error" role="alert">{error}</p>{/if}
        </div>
        <Button variant="primary" size="lg" type="submit" disabled={upload.processing || !upload.photo}>
            <ScanLine strokeWidth={2} />{upload.processing ? 'Reading…' : 'Read receipt'}
        </Button>
        {#if upload.progress}
            <div class="progress" role="progressbar" aria-label="Upload" aria-valuemin="0" aria-valuemax="100" aria-valuenow={upload.progress.percentage}>
                <span style:width="{upload.progress.percentage}%"></span>
            </div>
        {/if}
        <p class="help" id="photo-help">JPG, PNG or WebP up to 10MB. The AI drafts the slip — nothing saves until you check it.</p>
    </form>
{/if}

<style>
    h1 {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
        margin-bottom: 32px;
        font-size: 28px;
        font-weight: 800;
        font-stretch: 108%;
        line-height: 32px;
        letter-spacing: -0.01em;
    }

    .upload {
        display: grid;
        gap: 16px;
        max-width: 520px;
    }

    /* The file input stays in the page for keyboards and screen readers;
       its label is the 44px target. */
    .file {
        position: absolute;
        width: 1px;
        height: 1px;
        overflow: hidden;
        clip-path: inset(50%);
        white-space: nowrap;
    }

    /* A dashed, 24px-cornered drop area. */
    .pick {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 12px;
        min-height: 120px;
        padding: 20px 24px;
        border: 1.5px dashed var(--w-field-edge);
        border-radius: 24px;
        background: var(--w-sheet);
        color: var(--w-ink);
        text-align: center;
        cursor: pointer;
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .pick :global(svg) {
        flex: none;
        width: 28px;
        height: 28px;
        color: var(--w-soft);
    }

    .pick:hover {
        border-color: var(--w-field-focus);
    }

    .pick:has(+ .file:focus-visible) {
        outline: 2px solid var(--w-field-focus);
        outline-offset: 2px;
    }

    .pick.bad {
        border: 2px dashed var(--w-out);
    }

    .error {
        margin: 6px 0 0 18px;
        color: var(--w-out);
        font-size: 13px;
        line-height: 16px;
    }

    .help {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .progress {
        height: 4px;
        overflow: hidden;
        border-radius: 2px;
        background: var(--w-rule);
    }

    .progress span {
        display: block;
        height: 100%;
        background: var(--w-brand);
        transition: width var(--w-fast) var(--w-ease);
    }

    .warnings {
        display: grid;
        gap: 4px;
        margin: 0 0 24px;
        padding: 12px 18px;
        border-radius: 18px;
        background: var(--w-sheet);
        list-style: none;
        color: var(--w-ink);
    }

    .warnings li {
        display: flex;
        gap: 8px;
    }

    .warnings :global(svg) {
        flex: none;
        width: 18px;
        height: 18px;
        margin-top: 1px;
        color: var(--w-out);
    }

    /* The receipt, clipped to a window beside the fields. */
    .photo {
        display: block;
        max-height: 360px;
        overflow: hidden;
        border-radius: 24px;
    }

    .photo img {
        display: block;
        width: 100%;
        object-fit: cover;
        object-position: top;
    }

    @media (max-width: 899.98px) {
        h1 {
            margin-bottom: 24px;
            font-size: 24px;
            line-height: 28px;
        }
    }
</style>
