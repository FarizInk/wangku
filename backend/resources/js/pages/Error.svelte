<script lang="ts">
    import { inertia } from '@inertiajs/svelte';
    // The title ("Not Found · Wangku") comes from the server's head metadata.
    let { error }: { error: { status: number; message: string } } = $props();
</script>

<main class="error">
    <p class="figures status">{error.status}</p>
    <p class="message">{error.message}</p>
    <a href="/" use:inertia>Back to Wangku</a>
</main>

<style>
    .error {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: 100dvh;
        padding: 32px 16px;
        text-align: center;
    }

    /* Inside the Shell the page already has a frame. */
    :global(.page) .error {
        min-height: 60dvh;
    }

    .status {
        font-size: 96px;
        line-height: 96px;
    }

    .message {
        margin-bottom: 16px;
        color: var(--w-soft);
    }

    a {
        display: inline-flex;
        align-items: center;
        min-height: var(--w-tap);
        color: var(--w-link);
        font-weight: 600;
        text-decoration: underline;
        text-underline-offset: 4px;
    }
</style>
