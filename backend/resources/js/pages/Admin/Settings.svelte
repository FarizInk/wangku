<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import Save from '@lucide/svelte/icons/save';
    import AdminPage from '../../components/AdminPage.svelte';
    import Button from '../../components/Button.svelte';

    // The stored API key never comes back: only hasKey says one is saved.
    let { baseUrl, model, hasKey }: { baseUrl: string; model: string; hasKey: boolean } = $props();

    // svelte-ignore state_referenced_locally
    const form = useForm({ base_url: baseUrl, model, api_key: '' });

    function save(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post('/admin/settings', { preserveScroll: true, onSuccess: () => form.reset('api_key') });
    }
</script>

<AdminPage title="AI settings" desc="Receipt scans via your 9Router.">
    <form class="settings card" onsubmit={save} novalidate>
        <div class="field">
            <label class="field-label" for="base_url">Base URL</label>
            <input
                id="base_url"
                class="field-input"
                name="base_url"
                placeholder="https://9router.example/v1"
                autocomplete="off"
                bind:value={form.base_url}
            />
            <span class="hint">The OpenAI-compatible endpoint from your 9Router.</span>
        </div>
        <div class="field">
            <label class="field-label" for="model">Model</label>
            <input id="model" class="field-input" name="model" placeholder="e.g. gpt-4o-mini" autocomplete="off" bind:value={form.model} />
            <span class="hint">A model that supports image input.</span>
        </div>
        <div class="field">
            <label class="field-label" for="api_key">API key {#if hasKey}<span class="badge saved">saved</span>{/if}</label>
            <input
                id="api_key"
                class="field-input"
                name="api_key"
                type="password"
                placeholder={hasKey ? '••••••••' : 'paste API key here'}
                autocomplete="new-password"
                bind:value={form.api_key}
            />
            <span class="hint">Leave blank to keep the saved key. Stored on the server, never shown again.</span>
        </div>
        <div><Button variant="primary" type="submit" disabled={form.processing}><Save strokeWidth={2} />Save</Button></div>
    </form>
</AdminPage>

<style>
    .settings {
        display: grid;
        gap: 20px;
        max-width: 560px;
    }

    .saved {
        margin-left: 4px;
        color: var(--w-in);
    }
</style>
