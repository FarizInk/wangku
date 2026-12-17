<script lang="ts">
    import Slip from '../../components/Slip.svelte';
    import type { CreateProps } from '../../lib/types';

    let props: CreateProps = $props();
</script>

<Slip
    heading="Record entry"
    action={props.action}
    values={props.values}
    categories={props.categories}
    wallets={props.wallets}
    photoId={props.photoId}
    submitLabel={props.submitLabel}
/>
