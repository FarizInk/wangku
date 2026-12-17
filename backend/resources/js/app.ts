import '../css/tokens.css';
import '../css/base.css';

import { createInertiaApp } from '@inertiajs/svelte';
import { mount } from 'svelte';
import type { Component } from 'svelte';
import Shell from './layouts/Shell.svelte';

createInertiaApp({
    resolve: async (name) => {
        const pages = import.meta.glob<{ default: Component }>('./pages/**/*.svelte');
        const page = pages[`./pages/${name}.svelte`];
        if (!page) {
            throw new Error(`Unknown page component: ${name}`);
        }

        return page();
    },
    // Signed-in pages live in the Shell; guests (landing, login, a guest's
    // error page) get the bare page.
    layout: (_name, page) => ((page.props.auth as { user: unknown } | undefined)?.user ? Shell : undefined),
    serverHead: true,
    setup({ el, App, props }) {
        mount(App, { target: el!, props });
    },
    progress: { color: '#6D3FD4' },
});
