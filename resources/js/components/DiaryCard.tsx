import { Link, usePage } from '@inertiajs/react';
import { formatDay } from '../lib/format';
import type { DiaryEntry } from '../types';

export default function DiaryCard({ entry }: { entry: DiaryEntry }) {
    const { auth } = usePage().props;
    const mine = entry.user_id === auth.user?.id;
    const covers = entry.media?.slice(0, 3) ?? [];

    return (
        <Link
            href={`/together/diary/${entry.id}`}
            className="flex gap-4 velvet-surface rounded-3xl p-4 transition-colors hover:border-rose"
        >
            <div className="flex min-w-0 flex-1 flex-col gap-1">
                <p className="text-xs font-semibold tracking-widest text-mauve-dim uppercase">
                    {formatDay(entry.happened_on)}
                    {entry.mood && <span className="text-rose"> · {entry.mood}</span>}
                </p>
                <p className="truncate font-serif text-2xl text-blush">{entry.title ?? 'Untitled'}</p>
                {entry.body && <p className="line-clamp-2 text-sm leading-relaxed text-mauve">{entry.body}</p>}
                <p className="mt-1 text-xs text-mauve-dim">
                    {mine ? 'You' : entry.user?.name}
                    {entry.private ? ' · just you' : ' · shared'}
                </p>
            </div>
            {covers.length > 0 && (
                <div className="relative size-20 shrink-0 sm:size-24">
                    {covers.map((item, index) => (
                        <img
                            key={item.id}
                            src={`/media/${item.id}/thumbnail`}
                            alt=""
                            loading="lazy"
                            className="absolute inset-0 size-full rounded-2xl border border-night object-cover shadow-lg"
                            style={{
                                transform: `rotate(${(index - (covers.length - 1) / 2) * 6}deg)`,
                                zIndex: covers.length - index,
                            }}
                        />
                    ))}
                </div>
            )}
        </Link>
    );
}
