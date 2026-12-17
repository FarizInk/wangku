<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import SquarePen from '@lucide/svelte/icons/square-pen';
    import { hueOf, initials } from '../lib/banknote';
    import Chip from './Chip.svelte';

    // One global category: an inline rename form with its own errors.
    let { id, name }: { id: string; name: string } = $props();

    // svelte-ignore state_referenced_locally
    const form = useForm({ nama: name });

    function rename(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post(`/admin/kategori/${id}`, { preserveScroll: true });
    }
</script>

<tr>
    <td class="name"><span class="who"><Chip text={initials(name)} hue={hueOf(name)} />{name}</span></td>
    <td>
        <form onsubmit={rename}>
            <label class="sr-only" for="cat-{id}">Rename {name}</label>
            <input
                id="cat-{id}"
                class="field-input dense"
                name="nama"
                required
                bind:value={form.nama}
                aria-invalid={form.errors.nama ? 'true' : undefined}
                aria-describedby={form.errors.nama ? `cat-err-${id}` : undefined}
            />
            <button class="icon" type="submit" title="Rename" aria-label="Rename {name}" disabled={form.processing}>
                <SquarePen strokeWidth={1.8} />
            </button>
        </form>
        {#if form.errors.nama}<p class="field-error" id="cat-err-{id}" role="alert">{form.errors.nama}</p>{/if}
    </td>
</tr>

<style>
    .name {
        font-weight: 600;
    }

    .who {
        display: flex;
        align-items: center;
        gap: 12px;
        min-height: 44px;
    }

    form {
        display: flex;
        align-items: center;
        gap: 4px;
    }

    form .field-input {
        max-width: 280px;
    }

    .field-error {
        margin: 2px 0 4px 18px;
    }
</style>
