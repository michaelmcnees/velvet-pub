import { Head, Link, router } from '@inertiajs/react';
import DiaryCard from '../../components/DiaryCard';
import AppLayout from '../../layouts/AppLayout';
import type { DiaryEntry } from '../../types';

interface Props {
    entries: { data: DiaryEntry[]; next_page_url: string | null; prev_page_url: string | null };
    search: { whose: '' | 'mine' | 'shared' };
    hasPin: boolean;
}

const filters = [
    { value: '', label: 'Everything' },
    { value: 'mine', label: 'Mine' },
    { value: 'shared', label: 'Shared' },
];

export default function DiaryIndex({ entries, search, hasPin }: Props) {
    const months = new Map<string, DiaryEntry[]>();
    for (const entry of entries.data) {
        const month = new Date(entry.happened_on).toLocaleDateString(undefined, {
            month: 'long',
            year: 'numeric',
            timeZone: 'UTC',
        });
        months.set(month, [...(months.get(month) ?? []), entry]);
    }

    return (
        <AppLayout back="/together" title="Diary">
            <Head title="Diary" />
            <div className="-mt-2 flex flex-wrap items-center justify-between gap-3">
                <nav aria-label="Whose entries" className="flex gap-2">
                    {filters.map((filter) => (
                        <button
                            key={filter.value}
                            type="button"
                            onClick={() =>
                                router.get('/together/diary', filter.value ? { whose: filter.value } : {}, {
                                    preserveScroll: true,
                                })
                            }
                            aria-current={search.whose === filter.value ? 'page' : undefined}
                            className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve hover:border-rose aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:text-night"
                        >
                            {filter.label}
                        </button>
                    ))}
                </nav>
                <div className="flex items-center gap-2">
                    {hasPin ? (
                        <button
                            type="button"
                            onClick={() => router.post('/together/diary/lock')}
                            className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-mauve hover:border-rose"
                        >
                            Lock
                        </button>
                    ) : (
                        <Link
                            href="/together/diary/pin"
                            className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-mauve hover:border-rose"
                        >
                            Add a PIN
                        </Link>
                    )}
                    <Link
                        href="/together/diary/create"
                        className="flex min-h-11 items-center satin-rose rounded-full px-5 text-sm font-semibold text-night"
                    >
                        Write an entry
                    </Link>
                </div>
            </div>

            {entries.data.length === 0 && (
                <p className="velvet-surface rounded-3xl p-6 text-base text-mauve">No entries here yet.</p>
            )}

            {[...months].map(([month, list]) => (
                <section key={month} className="flex flex-col gap-3">
                    <h2 className="font-serif text-2xl text-rose italic">{month}</h2>
                    <ul className="flex flex-col gap-3">
                        {list.map((entry) => (
                            <li key={entry.id}>
                                <DiaryCard entry={entry} />
                            </li>
                        ))}
                    </ul>
                </section>
            ))}

            {(entries.prev_page_url || entries.next_page_url) && (
                <nav aria-label="Pages" className="flex justify-between text-sm">
                    {entries.prev_page_url ? (
                        <Link href={entries.prev_page_url} className="min-h-11 px-2 text-mauve hover:text-rose">
                            ← Newer
                        </Link>
                    ) : (
                        <span />
                    )}
                    {entries.next_page_url && (
                        <Link href={entries.next_page_url} className="min-h-11 px-2 text-mauve hover:text-rose">
                            Older →
                        </Link>
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
