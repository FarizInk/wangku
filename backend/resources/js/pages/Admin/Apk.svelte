<script lang="ts">
    import { Link, useForm } from '@inertiajs/svelte';
    import Check from '@lucide/svelte/icons/check';
    import CloudUpload from '@lucide/svelte/icons/cloud-upload';
    import PackageOpen from '@lucide/svelte/icons/package-open';
    import AdminPage from '../../components/AdminPage.svelte';
    import Button from '../../components/Button.svelte';

    let { installed }: { installed: boolean } = $props();

    const form = useForm<{ apk: File | null }>({ apk: null });

    function choose(event: Event) {
        form.apk = (event.currentTarget as HTMLInputElement).files?.[0] ?? null;
    }

    function upload(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing || !form.apk) return;
        form.post('/admin/apk', { forceFormData: true, preserveScroll: true, onSuccess: () => form.reset() });
    }
</script>

<AdminPage title="APK" desc="Upload the Android app for users to download.">
    <p class="state" class:ok={installed}>
        {#if installed}
            <Check strokeWidth={2} />
            <span>APK installed — users download it at <Link href="/unduh">Download</Link></span>
        {:else}
            <PackageOpen strokeWidth={1.8} />
            <span>No APK installed yet.</span>
        {/if}
    </p>

    <form class="upload card" onsubmit={upload}>
        <div class="field">
            <label class="field-label" for="apk">APK file</label>
            <input id="apk" class="field-input file" type="file" name="apk" accept=".apk" required onchange={choose} />
        </div>
        {#if form.progress}
            <progress max="100" value={form.progress.percentage} aria-label="Upload progress"></progress>
            <p class="hint money">{Math.round(form.progress.percentage ?? 0)}%</p>
        {/if}
        <div>
            <Button variant="primary" type="submit" disabled={form.processing || !form.apk}>
                <CloudUpload strokeWidth={2} />{form.processing ? 'Uploading…' : 'Upload APK'}
            </Button>
        </div>
        <p class="hint">Uploading a new APK replaces the old one — all users download the same file.</p>
    </form>
</AdminPage>

<style>
    .state {
        display: flex;
        align-items: center;
        gap: 8px;
        min-height: var(--w-tap);
        margin-bottom: 24px;
        padding: 0 20px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        color: var(--w-soft);
    }

    .state.ok {
        color: var(--w-in);
    }

    .state :global(svg) {
        width: 18px;
        height: 18px;
    }

    .state :global(a) {
        color: var(--w-link);
        text-decoration: underline;
        text-underline-offset: 4px;
    }

    .upload {
        display: grid;
        gap: 16px;
        max-width: 560px;
    }

    .file {
        padding: 6px 8px;
        line-height: 32px;
        color: var(--w-soft);
    }

    .file::file-selector-button {
        height: 32px;
        margin-right: 12px;
        padding: 0 16px;
        border: 0;
        border-radius: var(--w-radius-pill);
        background: var(--w-seg);
        color: var(--w-ink);
        font: inherit;
        font-weight: 700;
        cursor: pointer;
    }

    progress {
        width: 100%;
        height: 8px;
        accent-color: var(--w-brand);
    }
</style>
