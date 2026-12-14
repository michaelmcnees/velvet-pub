import { router } from '@inertiajs/react';

// Velvet keeps its own note of the pages visited in this tab, so a Back button knows whether
// going back stays inside the app. An installed iPhone app has no browser back, and opening a
// link fresh has nothing to go back to; both fall back to the page's parent instead.
const key = 'velvet.trail';

function trail(): string[] {
    try {
        return JSON.parse(sessionStorage.getItem(key) ?? '[]') as string[];
    } catch {
        return [];
    }
}

function keep(urls: string[]) {
    sessionStorage.setItem(key, JSON.stringify(urls.slice(-50)));
}

function here() {
    return window.location.pathname + window.location.search;
}

export function trackHistory() {
    if (trail().at(-1) !== here()) keep([...trail(), here()]);

    router.on('navigate', (event) => {
        const url = here();
        const urls = trail();
        if (event.detail.type === 'history') {
            const at = urls.lastIndexOf(url);
            keep(at >= 0 ? urls.slice(0, at + 1) : [url]);
            restoreScrollOnceTall();
        } else if (urls.at(-1) !== url) {
            keep([...urls, url]);
        }
    });

    window.addEventListener('popstate', () => {
        // A viewer that pushed its own entry is closed by the same back.
        window.dispatchEvent(new Event('velvet:back'));
    });
}

export function canGoBack() {
    return trail().length > 1;
}

export function goBack(fallback: string) {
    if (canGoBack()) window.history.back();
    else router.visit(fallback);
}

// Inertia puts the page back where it was, but if pictures or deferred shelves are still
// filling in, the page can be too short at that moment and lands at the top. Try again for a
// little while as it grows.
function restoreScrollOnceTall() {
    const target = (window.history.state as { documentScrollPosition?: { top: number; left: number } } | null)
        ?.documentScrollPosition;
    if (!target || target.top === 0) return;
    let tries = 0;
    const attempt = () => {
        tries++;
        if (Math.abs(window.scrollY - target.top) < 4) return;
        if (document.documentElement.scrollHeight - window.innerHeight >= target.top) {
            window.scrollTo(target.left, target.top);
            return;
        }
        if (tries < 90) window.requestAnimationFrame(attempt);
    };
    window.requestAnimationFrame(attempt);
}

// openOverlay gives a full-screen viewer its own history entry, so a back swipe or the back
// button closes the viewer instead of leaving the page.
export function openOverlay(onClose: () => void) {
    window.history.pushState(window.history.state, '');
    const closed = () => {
        window.removeEventListener('velvet:back', closed);
        onClose();
    };
    window.addEventListener('velvet:back', closed);

    return () => window.history.back();
}
