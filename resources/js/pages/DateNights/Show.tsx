import { Head, Link, router } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import { formatDay } from '../../lib/format';
import type { DateNight } from '../../types';

export default function DateNightShow({ night, mine }: { night: DateNight; mine: boolean }) {
    const remove = () => {
        if (confirm('Delete this date night?')) router.delete(`/together/dates/${night.id}`);
    };

    return (
        <AppLayout back="/together/dates" title={night.title}>
            <Head title={night.title} />
            <p className="-mt-3 text-sm text-mauve">
                <Link href="/together/dates" className="hover:text-rose">
                    Date nights
                </Link>{' '}
                · {formatDay(night.planned_on, 'full')}
                <span className="text-mauve-dim">
                    {' '}
                    · {mine ? 'planned by you' : `planned by ${night.user?.name}`} ·{' '}
                    {night.private ? 'just you' : 'shared'}
                </span>
            </p>
            {night.plan && (
                <div className="max-w-2xl font-serif text-xl leading-relaxed whitespace-pre-line text-blush">
                    {night.plan}
                </div>
            )}
            {night.outfit && (
                <p className="text-base text-blush">
                    <span className="text-mauve">Wear </span>
                    {night.outfit}
                </p>
            )}
            {night.toys && night.toys.length > 0 && (
                <p className="flex flex-wrap items-center gap-2 text-sm text-mauve">
                    Bring
                    {night.toys.map((toy) => (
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
            {night.wishes && night.wishes.length > 0 && (
                <section className="flex flex-col gap-2 velvet-surface rounded-3xl p-5">
                    <h2 className="font-serif text-2xl text-rose">On the list</h2>
                    <ul className="flex flex-col gap-1 text-base text-blush">
                        {night.wishes.map((wish) => (
                            <li key={wish.id}>{wish.text}</li>
                        ))}
                    </ul>
                </section>
            )}
            <div className="flex flex-wrap gap-2">
                <Link
                    href="/together/diary/create"
                    className="flex min-h-11 items-center satin-rose rounded-full px-5 text-sm font-semibold text-night"
                >
                    Write it up in the diary
                </Link>
                {mine && (
                    <>
                        <Link
                            href={`/together/dates/${night.id}/edit`}
                            className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                        >
                            Edit
                        </Link>
                        <button
                            type="button"
                            onClick={remove}
                            className="min-h-11 rounded-full px-5 text-sm text-mauve-dim hover:text-danger"
                        >
                            Delete
                        </button>
                    </>
                )}
            </div>
        </AppLayout>
    );
}
