<script lang="ts">
    import Button from '../components/Button.svelte';
    // The title ("Not Found · Wangku") comes from the server's head metadata.
    let { error }: { error: { status: number; message: string } } = $props();
</script>

<main class="error">
    <section class="panel">
        <p class="money status">{error.status}</p>
        <p class="message">{error.message}</p>
        <Button variant="primary" href="/">Back to Wangku</Button>
    </section>
</main>

<style>
    .error {
        display: flex;
        align-items: center;
        justify-content: center;
        min-height: 100dvh;
        padding: 32px 16px;
    }

    /* Inside the Shell the page already has a frame. */
    :global(.page) .error {
        min-height: 60dvh;
    }

    .panel {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 8px;
        width: min(100%, 420px);
        padding: 32px 20px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: 16px;
        background: var(--w-sheet);
        text-align: center;
    }

    .status {
        color: var(--w-link);
        font-size: 96px;
        line-height: 96px;
    }

    .message {
        margin-bottom: 16px;
        color: var(--w-soft);
    }
</style>
