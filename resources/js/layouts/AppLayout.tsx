import { Link, router, usePage } from '@inertiajs/react';
import { useRef, type ReactNode } from 'react';
import ActivityIndicator, { useActivityPolling } from '../components/ActivityIndicator';
import Status from '../components/Status';
import Wordmark from '../components/Wordmark';
import { goBack } from '../lib/history';

interface NavItem {
    href: string;
    label: string;
    icon: ReactNode;
}

const homeIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
    >
        <path d="M4 10.5L12 4l8 6.5V19a1 1 0 0 1-1 1h-4.5v-5.5h-5V20H5a1 1 0 0 1-1-1z" />
    </svg>
);

const libraryIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        aria-hidden="true"
    >
        <rect x="3" y="3" width="7" height="9" rx="2" />
        <rect x="14" y="3" width="7" height="5" rx="2" />
        <rect x="14" y="12" width="7" height="9" rx="2" />
        <rect x="3" y="16" width="7" height="5" rx="2" />
    </svg>
);

const browseIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        aria-hidden="true"
    >
        <circle cx="8" cy="8" r="3.5" />
        <path d="M2.5 19c.8-3 3-4.5 5.5-4.5s4.7 1.5 5.5 4.5" />
        <path d="M14 6h7M14 10h7M16 14h5M18 18h3" />
    </svg>
);

const togetherIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        aria-hidden="true"
    >
        <circle cx="9" cy="12" r="5.5" />
        <circle cx="15" cy="12" r="5.5" />
    </svg>
);

const rouletteIcon = (
    <span
        aria-hidden="true"
        className="flex size-[22px] items-center justify-center font-serif text-xl leading-none italic"
    >
        V
    </span>
);

const uploadIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        aria-hidden="true"
    >
        <path d="M12 16V4M7 9l5-5 5 5" />
        <path d="M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3" />
    </svg>
);

const manageIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
        aria-hidden="true"
    >
        <path d="M4 7h9M17 7h3M4 17h3M11 17h9" />
        <circle cx="15" cy="7" r="2" />
        <circle cx="9" cy="17" r="2" />
    </svg>
);

const managePaths = ['/manage', '/libraries', '/processing', '/whisparr', '/duplicates', '/trash', '/users'];

const accountIcon = (
    <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        aria-hidden="true"
    >
        <circle cx="12" cy="8" r="4" />
        <path d="M4 21c1.5-4 4.5-6 8-6s6.5 2 8 6" />
    </svg>
);

export default function AppLayout({
    title,
    wide = false,
    back,
    children,
}: {
    title: string;
    wide?: boolean;
    /** Where the Back button goes when there's no earlier Velvet page to return to. */
    back?: string;
    children: ReactNode;
}) {
    const page = usePage();
    const { user } = page.props.auth;
    useActivityPolling();

    const items: NavItem[] = [
        { href: '/', label: 'Home', icon: homeIcon },
        { href: '/library', label: 'Library', icon: libraryIcon },
        { href: '/collections', label: 'Browse', icon: browseIcon },
        { href: '/together', label: 'Together', icon: togetherIcon },
        { href: '/uploads/create', label: 'Upload', icon: uploadIcon },
        { href: '/roulette', label: 'Roulette', icon: rouletteIcon },
        { href: '/manage', label: 'Manage', icon: manageIcon },
        { href: '/account/password', label: 'Account', icon: accountIcon },
    ];

    // The phone's tab bar has room for four; Library is one tap from Home there.
    const tabs = items.filter((item) => ['/', '/collections', '/together', '/uploads/create'].includes(item.href));

    const path = page.url.split('?')[0];
    const browsing = ['/collections', '/bookmarks', '/lists', '/creators', '/studios', '/tags'].some((prefix) =>
        path.startsWith(prefix),
    );
    const managing = managePaths.some((prefix) => path.startsWith(prefix));
    const isActive = (href: string, tabs = false) =>
        href === '/'
            ? path === '/' || (tabs && path === '/library')
            : href === '/collections'
              ? browsing
              : href === '/manage'
                ? managing
                : path.startsWith(href);

    return (
        <div className="min-h-dvh pb-36 lg:pb-12 lg:pl-64">
            <aside className="fixed inset-y-0 left-0 hidden w-64 flex-col gap-8 border-r border-plum-800/80 bg-night/60 px-5 py-8 backdrop-blur lg:flex">
                <Link href="/" aria-label="Velvet home" className="px-3">
                    <Wordmark />
                </Link>
                <nav aria-label="Main" className="flex flex-col gap-1">
                    {items.map((item) => (
                        <Link
                            key={item.href}
                            href={item.href}
                            aria-current={isActive(item.href) ? 'page' : undefined}
                            className="flex min-h-11 items-center gap-3 rounded-full px-4 text-sm font-medium text-mauve transition-colors hover:text-blush aria-[current=page]:satin-rose aria-[current=page]:text-night"
                        >
                            {item.icon}
                            {item.label}
                        </Link>
                    ))}
                </nav>
                <div className="mt-auto flex flex-col gap-3">
                    <ActivityIndicator />
                    <p className="truncate px-3 text-sm text-mauve-dim">Signed in as {user?.name}</p>
                </div>
            </aside>

            <main
                className={`mx-auto flex flex-col gap-6 px-5 pt-[calc(env(safe-area-inset-top)+1.5rem)] lg:px-10 lg:pt-12 ${wide ? 'max-w-7xl' : 'max-w-3xl'}`}
            >
                <div className="flex flex-col gap-1">
                    {managing && path !== '/manage' && (
                        <Link href="/manage" className="text-sm font-medium text-mauve-dim hover:text-rose">
                            ‹ Manage
                        </Link>
                    )}
                    <div className="flex items-start justify-between gap-4">
                        <div className="flex min-w-0 items-start gap-2">
                            {back && (
                                <button
                                    type="button"
                                    onClick={() => goBack(back)}
                                    aria-label="Back"
                                    className="-ml-2 flex size-11 shrink-0 items-center justify-center rounded-full text-mauve hover:bg-white/5 hover:text-rose lg:mt-1"
                                >
                                    <svg
                                        width="24"
                                        height="24"
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="1.8"
                                        aria-hidden="true"
                                    >
                                        <path d="M15 5l-7 7 7 7" />
                                    </svg>
                                </button>
                            )}
                            <h1 className="min-w-0 font-serif text-4xl font-medium lg:text-5xl">{title}</h1>
                        </div>
                        <Link
                            href="/account/password"
                            aria-label={`Account for ${user?.name ?? ''}`}
                            className="flex size-11 shrink-0 items-center justify-center velvet-surface rounded-full border border-rose/60 text-base font-semibold text-rose lg:hidden"
                        >
                            {user?.name.charAt(0).toUpperCase()}
                        </Link>
                    </div>
                </div>
                <Status />
                {children}
            </main>

            <div className="fixed inset-x-4 bottom-[max(1.25rem,env(safe-area-inset-bottom))] mx-auto flex max-w-md flex-col gap-2 lg:hidden">
                <ActivityIndicator compact />
                <nav
                    aria-label="Main"
                    className="flex h-[68px] items-center justify-around velvet-surface rounded-full border border-plum-700/70 backdrop-blur"
                >
                    {tabs.slice(0, 2).map((item) => (
                        <TabLink key={item.href} item={item} active={isActive(item.href, true)} />
                    ))}
                    <RouletteButton />
                    {tabs.slice(2, 4).map((item) => (
                        <TabLink key={item.href} item={item} active={isActive(item.href, true)} />
                    ))}
                </nav>
            </div>
        </div>
    );
}

function TabLink({ item, active }: { item: NavItem; active: boolean }) {
    return (
        <Link
            href={item.href}
            aria-label={item.label}
            aria-current={active ? 'page' : undefined}
            className="flex size-13 items-center justify-center rounded-full text-mauve transition-colors aria-[current=page]:satin-rose aria-[current=page]:text-night"
        >
            {item.icon}
        </Link>
    );
}

// The V is the logo and the roulette button at once: a tap spins with the last choice, holding it
// opens the choices.
function RouletteButton() {
    const held = useRef(false);
    const timer = useRef(0);

    const press = () => {
        held.current = false;
        timer.current = window.setTimeout(() => {
            held.current = true;
            navigator.vibrate?.(10);
            router.visit('/roulette');
        }, 500);
    };
    const release = () => window.clearTimeout(timer.current);

    return (
        <a
            href="/roulette/spin"
            aria-label="Roulette: play something at random (hold to choose)"
            onPointerDown={press}
            onPointerUp={release}
            onPointerLeave={release}
            onPointerCancel={release}
            onContextMenu={(event) => event.preventDefault()}
            onClick={(event) => {
                event.preventDefault();
                if (!held.current) router.visit('/roulette/spin');
            }}
            className="-mt-7 flex size-16 shrink-0 touch-none items-center justify-center rounded-full border border-rose/50 bg-night shadow-[0_8px_24px_rgb(0_0_0/0.55),0_0_0_4px_rgb(20_10_18)] select-none [-webkit-touch-callout:none] active:scale-95"
        >
            <span aria-hidden="true" className="foil-text pr-1 font-serif text-4xl leading-none font-medium italic">
                V
            </span>
        </a>
    );
}
