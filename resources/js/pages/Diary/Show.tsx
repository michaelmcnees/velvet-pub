import { Head, Link, router } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import { formatDay } from '../../lib/format';
import type { DiaryEntry } from '../../types';

export default function DiaryShow({ entry, mine }: { entry: DiaryEntry; mine: boolean }) {
    const remove = () => {
        if (confirm('Delete this entry? The photos and videos it links to stay in your library.')) {
            router.delete(`/together/diary/${entry.id}`);
        }
    };

    return (
        <AppLayout back="/together/diary" title={entry.title ?? 'Untitled'}>
            <Head title={entry.title ?? 'Diary'} />
            <p className="-mt-3 text-sm text-mauve">
                <Link href="/together/diary" className="hover:text-rose">
                    Diary
                </Link>{' '}
                · {formatDay(entry.happened_on, 'full')}
                {entry.mood && <span className="text-rose"> · {entry.mood}</span>}
                <span className="text-mauve-dim">
                    {' '}
                    · {mine ? 'by you' : `by ${entry.user?.name}`} · {entry.private ? 'just you' : 'shared'}
                </span>
            </p>

            {entry.body && (
                <div className="max-w-2xl font-serif text-xl leading-relaxed whitespace-pre-line text-blush">
                    {entry.body}
                </div>
            )}

            {entry.media && entry.media.length > 0 && (
                <ul className="grid grid-cols-3 gap-2 sm:grid-cols-4">
                    {entry.media.map((item) => (
                        <li key={item.id}>
                            <Link
                                href={`/media/${item.id}`}
                                className="block aspect-[3/4] overflow-hidden rounded-xl bg-plum-900"
                            >
                                <img
                                    src={`/media/${item.id}/thumbnail`}
                                    alt=""
                                    loading="lazy"
                                    className="size-full object-cover"
                                />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            {entry.toys && entry.toys.length > 0 && (
                <p className="flex flex-wrap items-center gap-2 text-sm text-mauve">
                    With
                    {entry.toys.map((toy) => (
                        <Link
                            key={toy.id}
                            href={`/together/toys/${toy.id}`}
                            className="rounded-full border border-plum-700 px-3 py-1 text-blush hover:border-rose"
                        >
                            {toy.name}
                        </Link>
                    ))}
                </p>
            )}

            {mine && (
                <div className="flex gap-2">
                    <Link
                        href={`/together/diary/${entry.id}/edit`}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                    >
                        Edit
                    </Link>
                    <button
                        type="button"
                        onClick={remove}
                        className="min-h-11 rounded-full px-5 text-sm font-medium text-mauve-dim hover:text-danger"
                    >
                        Delete
                    </button>
                </div>
            )}
        </AppLayout>
    );
}
