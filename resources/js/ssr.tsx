/* prettier-ignore */
import { createLaravextSsrApp } from '@laravext/react';
import { serve } from '@laravext/react/server';
import { resolveComponent } from '@laravext/react/tools';
import { route } from 'ziggy-js';

// Redefine the global navigator to be writable before the SSR server starts to make it writable.
Object.defineProperty(globalThis, "navigator", {
    value: globalThis.navigator,
    writable: true,
    configurable: true
});

serve(({ window }: { window: any; cookies: any }) => {
    return createLaravextSsrApp({
        nexusResolver: (name: string) => resolveComponent(`./nexus/${name}`, import.meta.glob('./nexus/**/*')),

        // The beforeSetup function is executed once, before any of the setups.
        beforeSetup: ({ laravext }: { laravext: any }) => {
            if (laravext?.page_data?.shared_props?.ziggy) {
                /* eslint-disable */
                // @ts-expect-error
                globalThis.route = (name: any, params: any, absolute: boolean) =>
                    route(name, params, absolute, laravext.page_data.shared_props.ziggy);

                // @ts-expect-error
                globalThis.Ziggy = laravext.page_data.shared_props.ziggy;
                /* eslint-enable */
            }
        },
        laravext: window.__laravext,
        document: window.document,
    });
});
