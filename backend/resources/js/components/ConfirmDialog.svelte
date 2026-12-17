<script lang="ts">
    import Button from './Button.svelte';

    // A native <dialog> opened with showModal(): the browser traps focus,
    // makes the page inert and closes on Esc. Cancel takes the initial
    // focus, so Enter never deletes by accident.
    let {
        open = $bindable(false),
        title,
        message,
        confirmLabel,
        onconfirm,
    }: {
        open: boolean;
        title: string;
        message: string;
        confirmLabel: string;
        onconfirm: () => void;
    } = $props();

    let dialog: HTMLDialogElement | undefined = $state();

    $effect(() => {
        if (!dialog) return;
        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    });

    // A click on the backdrop lands on the dialog element itself.
    function dismiss(event: MouseEvent) {
        if (event.target === dialog) open = false;
    }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog bind:this={dialog} aria-labelledby="confirm-title" aria-describedby="confirm-message" onclose={() => (open = false)} onclick={dismiss}>
    <div class="body">
        <h2 id="confirm-title">{title}</h2>
        <p id="confirm-message">{message}</p>
        <div class="actions">
            <Button autofocus onclick={() => (open = false)}>Cancel</Button>
            <Button
                variant="danger"
                onclick={() => {
                    open = false;
                    onconfirm();
                }}>{confirmLabel}</Button
            >
        </div>
    </div>
</dialog>

<style>
    dialog {
        width: min(420px, calc(100vw - 32px));
        padding: 0;
        border: var(--w-hair) solid var(--w-ink);
        border-radius: var(--w-radius-sheet);
        background: var(--w-sheet);
        color: var(--w-ink);
    }

    dialog[open] {
        animation: rise var(--w-base) var(--w-ease);
    }

    dialog::backdrop {
        background: color-mix(in srgb, var(--w-ink) 45%, transparent);
    }

    .body {
        display: grid;
        gap: 12px;
        padding: 24px;
    }

    h2 {
        padding-bottom: 8px;
        border-bottom: var(--w-hair) solid var(--w-ink);
        font-size: 13px;
        font-weight: 700;
        line-height: 16px;
        letter-spacing: 0.12em;
        text-transform: uppercase;
    }

    p {
        color: var(--w-soft);
        overflow-wrap: anywhere;
    }

    .actions {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 8px;
        margin-top: 12px;
    }

    @keyframes rise {
        from {
            opacity: 0;
            transform: translateY(8px);
        }
    }
</style>
