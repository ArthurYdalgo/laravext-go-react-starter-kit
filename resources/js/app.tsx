import '../css/app.css';
import './bootstrap';

import { createLaravextApp } from '@laravext/react';
import { resolveComponent } from '@laravext/react/tools';
import { route as ziggyRoute } from 'ziggy-js';
import { initializeTheme } from './hooks/use-appearance';

declare global {
    const route: typeof ziggyRoute;
}

/* eslint-disable @typescript-eslint/no-explicit-any */
// The Go server shares its named routes as the "ziggy" prop, in the format ziggy-js reads.
let ziggy: any;
(window as any).route = (name?: any, params?: any, absolute?: boolean) => {
    ziggy = (window as any).__laravext?.page_data?.shared_props?.ziggy ?? ziggy;

    return ziggyRoute(name, params, absolute, ziggy);
};
/* eslint-enable @typescript-eslint/no-explicit-any */

document.addEventListener('DOMContentLoaded', function () {
    createLaravextApp({
        nexusResolver: (name: string) => resolveComponent(`./nexus/${name}`, import.meta.glob('./nexus/**/*')),

        defaultRedirectToUrlIntended: false,

        progress: {
            color: '#4B5563',
        },
    });

    // This will set light / dark mode on load...
    initializeTheme();
});
