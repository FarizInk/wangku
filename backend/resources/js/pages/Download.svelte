<script lang="ts">
    import Download from '@lucide/svelte/icons/download';
    import Button from '../components/Button.svelte';

    let { apkAvailable, sizeLabel = '', url }: { apkAvailable: boolean; sizeLabel?: string; url: string } = $props();
</script>

<h1>Get the app</h1>
{#if apkAvailable}
    <p>Download the Wangku APK{sizeLabel ? ` (${sizeLabel})` : ''}, then allow installation from unknown sources.</p>
    <!-- A plain link: the APK is a file, not an Inertia page. -->
    <Button variant="primary" href={url}><Download strokeWidth={2} />Download APK</Button>
{:else}
    <p>The Android app has not been uploaded yet. Ask the admin to add it.</p>
{/if}

<style>
    h1 {
        display: flex;
        align-items: center;
        min-height: var(--w-tap);
        margin-bottom: 16px;
        font-size: 28px;
        font-weight: 700;
        font-stretch: 90%;
        line-height: 32px;
        letter-spacing: -0.02em;
    }

    p {
        max-width: 52ch;
        margin-bottom: 24px;
        color: var(--w-soft);
    }
</style>
