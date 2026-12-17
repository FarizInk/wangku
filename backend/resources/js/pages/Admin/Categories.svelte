<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import AdminCategoryRow from '../../components/AdminCategoryRow.svelte';
    import AdminPage from '../../components/AdminPage.svelte';
    import Button from '../../components/Button.svelte';

    type Row = { id: string; name: string };
    let { out, in: income }: { out: Row[]; in: Row[] } = $props();

    const form = useForm({ arah: 'out', nama: '' });

    function add(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post('/admin/kategori', { preserveScroll: true, onSuccess: () => form.reset('nama') });
    }

    const groups = $derived([
        { key: 'out', title: 'Expense', rows: out },
        { key: 'in', title: 'Income', rows: income },
    ]);
</script>

<AdminPage title="Global categories" desc="Available to all users in the picker.">
    <form class="add" onsubmit={add} novalidate>
        <div class="field short">
            <label for="arah">Direction</label>
            <select id="arah" class="control" name="arah" bind:value={form.arah}>
                <option value="out">Expense</option>
                <option value="in">Income</option>
            </select>
        </div>
        <div class="field">
            <label for="nama">Name</label>
            <input
                id="nama"
                class="control"
                name="nama"
                required
                autocomplete="off"
                placeholder="e.g. Pets"
                bind:value={form.nama}
                aria-invalid={form.errors.nama ? 'true' : undefined}
                aria-describedby={form.errors.nama ? 'add-error' : undefined}
            />
        </div>
        <Button variant="primary" type="submit" disabled={form.processing}><Plus strokeWidth={2} />Add</Button>
        {#if form.errors.nama}<p class="error full" id="add-error" role="alert">{form.errors.nama}</p>{/if}
    </form>

    {#each groups as group (group.key)}
        <section class="ledger" aria-labelledby="h-{group.key}" data-arah={group.key}>
            <h2 id="h-{group.key}">{group.title} <span class="figures">{group.rows.length}</span></h2>
            <div class="scroll">
                <table class="rows">
                    <thead>
                        <tr>
                            <th scope="col">Category</th>
                            <th scope="col">Rename</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each group.rows as row (row.id + row.name)}
                            <AdminCategoryRow id={row.id} name={row.name} />
                        {/each}
                    </tbody>
                </table>
            </div>
        </section>
    {/each}
</AdminPage>

<style>
    .full {
        flex-basis: 100%;
    }

    .add .short {
        flex: 0 0 140px;
    }
</style>
