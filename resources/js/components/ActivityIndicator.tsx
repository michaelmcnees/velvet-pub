import { Link, router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';

const busyInterval = 3000;
const idleInterval = 15000;

export function isBusy(activity: { scanning: string[]; waiting: number } | null): boolean {
    return activity !== null && (activity.scanning.length > 0 || activity.waiting > 0);
}

// Keeps the shared activity prop fresh: every few seconds while Velvet is working, and now and
// then otherwise so a scan started elsewhere (or by the nightly schedule) shows up.
export function useActivityPolling() {
    const { activity } = usePage().props;
    const busy = isBusy(activity);

    useEffect(() => {
        let timer = 0;
        const schedule = () => {
            timer = window.setTimeout(tick, busy ? busyInterval : idleInterval);
        };
        const tick = () => {
            if (document.hidden) {
                schedule();
                return;
            }
            router.reload({ only: ['activity'] });
        };
        schedule();

        return () => window.clearTimeout(timer);
    }, [activity, busy]);
}

export default function ActivityIndicator({
    className = '',
    compact = false,
}: {
    className?: string;
    compact?: boolean;
}) {
    const { activity, auth } = usePage().props;
    if (!activity || !isBusy(activity)) {
        return null;
    }

    const total = activity.ready + activity.waiting;
    const fraction = total > 0 ? activity.ready / total : 0;
    const scanning =
        activity.scanning.length > 1
            ? `${activity.scanning[0]} and ${activity.scanning.length - 1} more`
            : activity.scanning[0];

    const href = auth.permissions.libraries.manage ? '/processing' : '#';

    // On phones it sits in a slim pill above the nav, so it doesn't push content out of reach.
    if (compact) {
        return (
            <Link
                href={href}
                role="status"
                aria-live="polite"
                aria-label={`${scanning ? `Scanning ${scanning}` : 'Processing'}${activity.waiting > 0 ? `, ${activity.waiting.toLocaleString()} left` : ''}`}
                onClick={(event) => !auth.permissions.libraries.manage && event.preventDefault()}
                className={`relative flex h-8 items-center gap-2 self-end overflow-hidden velvet-surface rounded-full border border-plum-700/70 px-3 text-xs backdrop-blur ${className}`}
            >
                <span aria-hidden="true" className="size-1.5 shrink-0 animate-pulse rounded-full bg-rose" />
                <span className="text-blush">{scanning ? 'Scanning' : 'Processing'}</span>
                {activity.waiting > 0 && <span className="text-mauve">{activity.waiting.toLocaleString()} left</span>}
                {activity.waiting > 0 && (
                    <span aria-hidden="true" className="absolute inset-x-0 bottom-0 h-0.5 bg-plum-800">
                        <span
                            className="block h-full satin-rose transition-[width] duration-700"
                            style={{ width: `${fraction * 100}%` }}
                        />
                    </span>
                )}
            </Link>
        );
    }

    return (
        <Link
            href={href}
            role="status"
            aria-live="polite"
            onClick={(event) => !auth.permissions.libraries.manage && event.preventDefault()}
            className={`flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3 ${className}`}
        >
            <div className="flex items-center gap-2 text-sm">
                <span aria-hidden="true" className="size-2 shrink-0 animate-pulse rounded-full bg-rose" />
                <span className="min-w-0 flex-1 truncate text-blush">
                    {scanning ? `Scanning ${scanning}` : 'Processing'}
                </span>
                {activity.waiting > 0 && (
                    <span className="shrink-0 text-mauve">{activity.waiting.toLocaleString()} left</span>
                )}
            </div>
            {activity.waiting > 0 && (
                <div className="h-1 overflow-hidden rounded-full bg-plum-800" aria-hidden="true">
                    <div
                        className="h-full satin-rose transition-[width] duration-700"
                        style={{ width: `${fraction * 100}%` }}
                    />
                </div>
            )}
        </Link>
    );
}
