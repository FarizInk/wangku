<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import Trash2 from '@lucide/svelte/icons/trash-2';
    import Button from '../../components/Button.svelte';
    import ConfirmDialog from '../../components/ConfirmDialog.svelte';
    import Slip from '../../components/Slip.svelte';
    import type { EditProps } from '../../lib/types';

    let props: EditProps = $props();

    let confirming = $state(false);

    // What the dialog names: the title, else the party.
    const name = $derived(props.values.title || props.values.pihak);
    const message = $derived(`Delete ${name ? `“${name}”` : 'this entry'}? This can’t be undone.`);

    function remove() {
        router.post(`/trx/${props.id}/delete`);
    }
</script>

<!-- Keyed by id, so another entry's slip never inherits this one's draft. -->
{#key props.id}
    <Slip
        heading="Edit entry"
        action={props.action}
        values={props.values}
        categories={props.categories}
        wallets={props.wallets}
        photoId={props.photoId}
        submitLabel={props.submitLabel}
    >
        {#snippet extra()}
            <Button variant="danger" size="lg" onclick={() => (confirming = true)}><Trash2 strokeWidth={2} />Delete</Button>
        {/snippet}
    </Slip>
{/key}

<ConfirmDialog
    bind:open={confirming}
    title="Delete entry"
    {message}
    confirmLabel="Delete"
    onconfirm={remove}
/>
