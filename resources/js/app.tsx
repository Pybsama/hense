import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#9EF5CD',
    },
});

// History restores presentation state. Fetch permissions and content again before painting.

if (typeof window !== 'undefined') {
    let position = 0;
    router.on('before', () => {
        if (!document.documentElement.style.visibility) router.remember(window.scrollY, 'returnScroll');
    });
    window.addEventListener(
        'popstate',
        (event) => {
            if (!event.state?.page) return;
            position = event.state.documentScrollPosition?.top ?? 0;
            document.documentElement.style.visibility = 'hidden';
        },
        true,
    );
    window.addEventListener('pageshow', (event) => {
        if (event.persisted) location.reload();
    });
    router.on('navigate', ({ detail }) => {
        if (detail.type === 'visit') router.remember(true, 'internalVisit');
        if (detail.type !== 'history') return;
        position = router.restore<number>('returnScroll') ?? position;
        const posts = detail.page.props.posts;
        document.documentElement.style.visibility = 'hidden';
        router.reload({
            headers: { 'X-Restore-Posts': String(Array.isArray(posts) ? posts.length : 0) },
            onSuccess() {
                const deadline = performance.now() + 3000;
                function restore() {
                    if (document.querySelector('.discussion[data-loading=true]') && performance.now() < deadline) {
                        requestAnimationFrame(restore);
                        return;
                    }
                    window.scrollTo(0, position);
                    document.documentElement.style.visibility = '';
                }
                requestAnimationFrame(restore);
            },
            onError: () => location.reload(),
            onNetworkError: () => location.reload(),
            onHttpException: () => location.reload(),
        });
    });
}
