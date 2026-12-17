<script lang="ts">
    import { inertia, useForm } from '@inertiajs/svelte';
    import ChevronRight from '@lucide/svelte/icons/chevron-right';

    let { username = '' }: { username?: string } = $props();

    // svelte-ignore state_referenced_locally
    const form = useForm({ username, password: '' });

    function submit(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post('/login', { onFinish: () => form.reset('password') });
    }
</script>

<!-- The passbook's cover again, opened to the account-holder block. -->
<main class="cover">
    <div class="plate">
        <a class="mark" href="/" use:inertia>Wangku</a>
        <form class="holder" onsubmit={submit} novalidate>
            <h1>Account holder</h1>
            <div class="field">
                <label for="username">Username</label>
                <input
                    id="username"
                    class="control"
                    name="username"
                    autocomplete="username"
                    autocapitalize="none"
                    required
                    bind:value={form.username}
                    aria-invalid={form.errors.username ? 'true' : undefined}
                    aria-describedby={form.errors.username ? 'login-error' : undefined}
                />
            </div>
            <div class="field">
                <label for="password">Password</label>
                <input
                    id="password"
                    class="control"
                    type="password"
                    name="password"
                    autocomplete="current-password"
                    required
                    bind:value={form.password}
                    aria-invalid={form.errors.username ? 'true' : undefined}
                />
            </div>
            {#if form.errors.username}
                <p class="error" id="login-error" role="alert">{form.errors.username}</p>
            {/if}
            <button class="submit" type="submit" disabled={form.processing}>
                {form.processing ? 'Signing in…' : 'Sign in'}<ChevronRight strokeWidth={2} />
            </button>
        </form>
    </div>
</main>

<style>
    .cover {
        position: relative;
        isolation: isolate;
        display: grid;
        place-items: center;
        min-height: 100dvh;
        padding: 24px;
        background: var(--w-cover);
        color: var(--w-cover-ink);
    }

    .cover::before {
        content: '';
        position: absolute;
        inset: 0;
        z-index: -1;
        opacity: 0.16;
        background:
            repeating-radial-gradient(circle at 110% 30%, transparent 0 6px, var(--w-cover-ink) 6px 7px),
            repeating-radial-gradient(circle at -20% 100%, transparent 0 9px, var(--w-cover-ink) 9px 10px);
        -webkit-mask: radial-gradient(ellipse at center, transparent 30%, #000 85%);
        mask: radial-gradient(ellipse at center, transparent 30%, #000 85%);
        pointer-events: none;
    }

    .cover::after {
        content: '';
        position: absolute;
        inset: 24px;
        border: var(--w-hair) solid var(--w-cover-rule);
        border-radius: var(--w-radius);
        pointer-events: none;
    }

    .plate {
        display: grid;
        justify-items: center;
        gap: 24px;
        width: min(100%, 380px);
        animation: rise var(--w-base) var(--w-ease) both;
    }

    .mark {
        display: inline-flex;
        align-items: center;
        min-height: var(--w-tap);
        font-size: 40px;
        font-weight: 800;
        font-stretch: 112%;
        line-height: 1;
        letter-spacing: -0.03em;
    }

    /* The block is a sheet laid on the cover: ruled fields, a baseline of 16. */
    .holder {
        display: grid;
        gap: 16px;
        width: 100%;
        padding: 24px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: var(--w-radius-sheet);
        background: var(--w-sheet);
        color: var(--w-ink);
    }

    h1 {
        color: var(--w-soft);
        font-size: 13px;
        font-weight: 800;
        font-stretch: 80%;
        line-height: 16px;
        letter-spacing: 0.16em;
        text-transform: uppercase;
    }

    label {
        display: block;
        margin-bottom: 4px;
        color: var(--w-soft);
        font-size: 13px;
        line-height: 16px;
    }

    .control {
        display: block;
        width: 100%;
        min-height: var(--w-tap);
        padding: 10px 12px;
        border: 0;
        border-bottom: var(--w-hair) solid var(--w-soft);
        border-radius: 0;
        background: var(--w-sunken);
        color: var(--w-ink);
        font: inherit;
        transition: border-color var(--w-fast) var(--w-ease);
    }

    .control:focus {
        border-bottom-color: var(--w-brand);
    }

    .control[aria-invalid='true'] {
        border-bottom-color: var(--w-out);
    }

    .error {
        color: var(--w-out);
        font-size: 13px;
        line-height: 16px;
    }

    .submit {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: var(--w-tap);
        border: var(--w-hair) solid var(--w-brand);
        border-radius: var(--w-radius);
        background: var(--w-brand);
        color: var(--w-on-brand);
        font: inherit;
        font-weight: 600;
        transition: background-color var(--w-fast) var(--w-ease);
    }

    .submit:hover {
        border-color: var(--w-brand-strong);
        background: var(--w-brand-strong);
    }

    .submit:disabled {
        cursor: not-allowed;
        opacity: 0.55;
    }

    .submit :global(svg) {
        width: 18px;
        height: 18px;
    }

    @keyframes rise {
        from {
            opacity: 0;
            transform: translateY(8px);
        }
    }

    @media (max-width: 899.98px) {
        .cover {
            padding: 16px;
        }

        .cover::after {
            inset: 12px;
        }

        .holder {
            padding: 20px;
        }
    }
</style>
