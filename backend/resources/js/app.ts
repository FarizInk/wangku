import { createInertiaApp } from '@inertiajs/svelte';
import { mount } from 'svelte';
import type { Component } from 'svelte';

createInertiaApp({
    resolve: async (name) => {
        const pages = import.meta.glob<{ default: Component }>('./pages/**/*.svelte');
        const page = pages[`./pages/${name}.svelte`];
        if (!page) {
            throw new Error(`Unknown page component: ${name}`);
        }

        return page();
    },
    setup({ el, App, props }) {
        mount(App, { target: el!, props });
    },
    progress: { color: '#6D3FD4' },
});
