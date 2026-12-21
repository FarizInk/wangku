<script lang="ts">
    import Download from '@lucide/svelte/icons/download';
    import Button from '../components/Button.svelte';

    let { apkAvailable, sizeLabel = '', url }: { apkAvailable: boolean; sizeLabel?: string; url: string } = $props();
</script>

<div class="page-download">
    <h1>Get the app</h1>
    <section class="panel">
        {#if apkAvailable}
            <p>Download the Wangku APK{sizeLabel ? ` (${sizeLabel})` : ''}, then allow installation from unknown sources.</p>
            <!-- A file: plain anchor, never an Inertia visit. -->
            <Button variant="primary" size="lg" href={url} plain><Download strokeWidth={2} />Download APK</Button>
        {:else}
            <p>The Android app has not been uploaded yet. Ask the admin to add it.</p>
        {/if}
    </section>
</div>

<style>
    .page-download {
        max-width: 640px;
    }

    h1 {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
        margin-bottom: 16px;
        font-size: 28px;
        font-weight: 800;
        font-stretch: 108%;
        line-height: 32px;
        letter-spacing: -0.01em;
    }

    .panel {
        padding: 24px 20px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
    }

    p {
        max-width: 52ch;
        margin-bottom: 20px;
        color: var(--w-soft);
    }

    .panel > :global(:last-child) {
        margin-bottom: 0;
    }
</style>
