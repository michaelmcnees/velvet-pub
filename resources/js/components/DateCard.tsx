import { Link } from '@inertiajs/react';
import { formatDay } from '../lib/format';
import type { DateNight } from '../types';

export default function DateCard({ night }: { night: DateNight }) {
    return (
        <Link
            href={`/together/dates/${night.id}`}
            className="flex items-center gap-4 velvet-surface rounded-3xl p-4 hover:ring-1 hover:ring-rose/50"
        >
            <span className="flex size-16 shrink-0 flex-col items-center justify-center rounded-2xl satin-rose text-night">
                <span className="text-xs font-semibold uppercase">
                    {new Date(night.planned_on).toLocaleDateString(undefined, { month: 'short', timeZone: 'UTC' })}
                </span>
                <span className="font-serif text-2xl leading-none">
                    {new Date(night.planned_on).toLocaleDateString(undefined, { day: 'numeric', timeZone: 'UTC' })}
                </span>
            </span>
            <span className="flex min-w-0 flex-col">
                <span className="truncate font-serif text-xl text-blush">{night.title}</span>
                <span className="truncate text-sm text-mauve">
                    {formatDay(night.planned_on, 'full')}
                    {night.private && ' · just you'}
                </span>
            </span>
        </Link>
    );
}
