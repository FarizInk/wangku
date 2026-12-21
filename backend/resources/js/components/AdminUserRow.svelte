<script lang="ts">
    import { router, useForm } from '@inertiajs/svelte';
    import CircleCheck from '@lucide/svelte/icons/circle-check';
    import CircleOff from '@lucide/svelte/icons/circle-off';
    import KeyRound from '@lucide/svelte/icons/key-round';

    // One account of the Users ledger: its own reset-password form (so an
    // error lands under this row only) and the activate/deactivate button.
    let {
        user,
        ondeactivate,
    }: {
        user: { id: string; username: string; initial: string; admin: boolean; active: boolean; self: boolean };
        ondeactivate: () => void;
    } = $props();

    const form = useForm({ password: '' });

    function reset(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post(`/admin/users/${user.id}/reset-password`, {
            preserveScroll: true,
            onSuccess: () => form.reset(),
        });
    }

    function activate() {
        router.post(`/admin/users/${user.id}/enable`, {}, { preserveScroll: true });
    }
</script>

<tr>
    <td><div class="who">
        <span class="initial money" aria-hidden="true">{user.initial}</span>
        <span class="name">
            <strong>{user.username}</strong>
            <span class="role">{user.admin ? 'full access' : 'member'}</span>
        </span>
        {#if user.admin}<span class="badge admin">admin</span>{/if}
        {#if !user.active}<span class="badge off">inactive</span>{/if}
    </div></td>
    <td>
        <form onsubmit={reset}>
            <label class="sr-only" for="pw-{user.id}">New password for {user.username}</label>
            <input
                id="pw-{user.id}"
                class="field-input dense"
                name="password"
                placeholder="new password"
                autocomplete="new-password"
                required
                bind:value={form.password}
                aria-invalid={form.errors.password ? 'true' : undefined}
                aria-describedby={form.errors.password ? `pw-err-${user.id}` : undefined}
            />
            <button class="icon" type="submit" title="Reset password" aria-label="Reset password for {user.username}" disabled={form.processing}>
                <KeyRound strokeWidth={1.8} />
            </button>
        </form>
        {#if form.errors.password}<p class="field-error" id="pw-err-{user.id}" role="alert">{form.errors.password}</p>{/if}
    </td>
    <td class="act">
        {#if user.active}
            {#if !user.self}
                <button class="icon danger" type="button" title="Deactivate" aria-label="Deactivate {user.username}" onclick={ondeactivate}>
                    <CircleOff strokeWidth={1.8} />
                </button>
            {/if}
        {:else}
            <button class="icon" type="button" title="Activate" aria-label="Activate {user.username}" onclick={activate}>
                <CircleCheck strokeWidth={1.8} />
            </button>
        {/if}
    </td>
</tr>

<style>
    .who {
        display: flex;
        align-items: center;
        gap: 8px;
        min-height: 52px;
    }

    .initial {
        display: grid;
        flex: none;
        place-items: center;
        width: 32px;
        height: 32px;
        border-radius: var(--w-radius-pill);
        background: var(--w-seg);
        color: var(--w-ink);
        font-size: 15px;
    }

    .name {
        display: grid;
        min-width: 0;
    }

    .name strong {
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
    }

    .role {
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .admin {
        color: var(--w-link);
    }

    .off {
        color: var(--w-out);
    }

    form {
        display: flex;
        align-items: center;
        gap: 4px;
    }

    form .field-input {
        width: 168px;
    }

    .act {
        width: 1%;
        white-space: nowrap;
    }

    .field-error {
        margin: 2px 0 4px 18px;
    }
</style>
