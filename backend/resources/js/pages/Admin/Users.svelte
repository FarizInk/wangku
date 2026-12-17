<script lang="ts">
    import { router, useForm } from '@inertiajs/svelte';
    import Plus from '@lucide/svelte/icons/plus';
    import AdminPage from '../../components/AdminPage.svelte';
    import AdminUserRow from '../../components/AdminUserRow.svelte';
    import Button from '../../components/Button.svelte';
    import ConfirmDialog from '../../components/ConfirmDialog.svelte';

    type Row = { id: string; username: string; initial: string; admin: boolean; active: boolean; self: boolean };
    let { users }: { users: Row[] } = $props();

    const form = useForm({ username: '', password: '' });

    function add(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post('/admin/users', { preserveScroll: true, onSuccess: () => form.reset() });
    }

    let pending: Row | null = $state(null);
    let confirming = $state(false);

    function ask(user: Row) {
        pending = user;
        confirming = true;
    }

    function deactivate() {
        if (pending) router.post(`/admin/users/${pending.id}/disable`, {}, { preserveScroll: true });
    }
</script>

<AdminPage title="Users" desc="Create accounts, reset passwords, activate or deactivate.">
    <form class="add card" onsubmit={add} novalidate>
        <div class="field">
            <label class="field-label" for="username">Username</label>
            <input
                id="username"
                class="field-input"
                name="username"
                required
                autocomplete="off"
                placeholder="e.g. sari"
                bind:value={form.username}
                aria-invalid={form.errors.username ? 'true' : undefined}
                aria-describedby={form.errors.username ? 'add-error' : undefined}
            />
        </div>
        <div class="field">
            <label class="field-label" for="password">Initial password</label>
            <input
                id="password"
                class="field-input"
                name="password"
                required
                autocomplete="off"
                placeholder="user changes it later"
                bind:value={form.password}
                aria-invalid={form.errors.password ? 'true' : undefined}
                aria-describedby={form.errors.password ? 'add-error' : undefined}
            />
        </div>
        <Button variant="primary" type="submit" disabled={form.processing}><Plus strokeWidth={2} />Add</Button>
        {#if form.errors.username || form.errors.password}
            <p class="field-error full" id="add-error" role="alert">{form.errors.username ?? form.errors.password}</p>
        {/if}
    </form>

    <section class="ledger" aria-labelledby="accounts">
        <h2 id="accounts">Accounts <span class="count">{users.length}</span></h2>
        <div class="scroll">
            <table class="rows">
                <thead>
                    <tr>
                        <th scope="col">Account</th>
                        <th scope="col">Reset password</th>
                        <th scope="col"><span class="sr-only">Status</span></th>
                    </tr>
                </thead>
                <tbody>
                    {#each users as user (user.id)}
                        <AdminUserRow {user} ondeactivate={() => ask(user)} />
                    {/each}
                </tbody>
            </table>
        </div>
    </section>
    <p class="hint">Deactivated users can't log in; their data stays safe on the server.</p>
</AdminPage>

<ConfirmDialog
    bind:open={confirming}
    title="Deactivate user"
    message={`Deactivate ${pending?.username ?? 'this user'}? They can't log in until you activate them again.`}
    confirmLabel="Deactivate"
    onconfirm={deactivate}
/>

<style>
    .full {
        flex-basis: 100%;
        margin: 0 0 0 18px;
    }

    .count {
        color: var(--w-soft);
    }

    .hint {
        padding: 0 20px;
    }
</style>
