<script lang="ts">
    import '@fontsource/doto/latin-700.css';

    let { error }: { error: { status: number; message: string } } = $props();
</script>

<svelte:head>
    <title>{error.status} · Wangku</title>
</svelte:head>

<main class="error">
    <p class="status">{error.status}</p>
    <p class="message">{error.message}</p>
    <a href="/">Back to Wangku</a>
</main>

<style>
    /* Placeholder colors: Task 3 replaces them with the --w-* tokens. */
    :global(body) {
        margin: 0;
        background: var(--w-ground, #f4f1fb);
        color: var(--w-ink, #1d1638);
    }

    .error {
        min-height: 100vh;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 8px;
        font-family: system-ui, sans-serif;
    }

    .status {
        margin: 0;
        font-family: 'Doto', monospace;
        font-weight: 700;
        font-size: 96px;
        line-height: 1;
    }

    .message {
        margin: 0 0 16px;
    }

    a {
        display: inline-flex;
        align-items: center;
        min-height: 44px;
        color: var(--w-brand, #6d3fd4);
    }
</style>
