<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import SquarePen from '@lucide/svelte/icons/square-pen';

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
    <td class="name">{name}</td>
    <td>
        <form onsubmit={rename}>
            <label class="sr-only" for="cat-{id}">Rename {name}</label>
            <input
                id="cat-{id}"
                class="control dense"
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
        {#if form.errors.nama}<p class="error" id="cat-err-{id}" role="alert">{form.errors.nama}</p>{/if}
    </td>
</tr>

<style>
    .name {
        min-height: 52px;
        font-weight: 600;
    }

    form {
        display: flex;
        align-items: center;
        gap: 4px;
    }

    form .control {
        max-width: 280px;
    }

    .error {
        padding-bottom: 4px;
    }
</style>
