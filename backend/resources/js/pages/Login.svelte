<script lang="ts">
    import { inertia, useForm } from '@inertiajs/svelte';
    import ChevronRight from '@lucide/svelte/icons/chevron-right';
    import Button from '../components/Button.svelte';

    let { username = '' }: { username?: string } = $props();

    // svelte-ignore state_referenced_locally
    const form = useForm({ username, password: '' });

    function submit(event: SubmitEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.post('/login', { onFinish: () => form.reset('password') });
    }
</script>

<!-- The cover again, opened to the account-holder block. -->
<main class="cover">
    <div class="plate">
        <a class="mark" href="/" use:inertia>Wangku</a>
        <form class="holder" onsubmit={submit} novalidate>
            <h1>Account holder</h1>
            <div class="field">
                <label class="field-label" for="username">Username</label>
                <input
                    id="username"
                    class="field-input"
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
                <label class="field-label" for="password">Password</label>
                <input
                    id="password"
                    class="field-input"
                    type="password"
                    name="password"
                    autocomplete="current-password"
                    required
                    bind:value={form.password}
                    aria-invalid={form.errors.username ? 'true' : undefined}
                />
            </div>
            {#if form.errors.username}
                <p class="field-error" id="login-error" role="alert">{form.errors.username}</p>
            {/if}
            <Button variant="primary" size="lg" type="submit" disabled={form.processing}>
                {form.processing ? 'Signing in…' : 'Sign in'}<ChevronRight strokeWidth={2} />
            </Button>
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

    /* The block is a sheet laid on the cover, holding the shared pill fields. */
    .holder {
        display: grid;
        gap: 16px;
        width: 100%;
        padding: 24px;
        border: var(--w-hair) solid var(--w-rule);
        border-radius: var(--w-radius-panel);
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
