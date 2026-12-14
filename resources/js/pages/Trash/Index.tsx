import { Head, InfiniteScroll, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import type { CursorPage, MediaItem } from '../../types';
import { markRestored } from '../../lib/trashed';

interface Props {
    keepDays: number;
    canDelete: boolean;
    items: CursorPage<MediaItem>;
}

export default function TrashIndex({ keepDays, canDelete, items }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((current) => (current.includes(id) ? current.filter((other) => other !== id) : [...current, id]));
    const after = { preserveScroll: true, reset: ['items'], onSuccess: () => setSelected([]) };

    return (
        <AppLayout title="Trash" wide>
            <Head title="Trash" />
            <p className="-mt-3 max-w-2xl text-base leading-relaxed text-mauve">
                Files here are out of every grid but still on disk. They're deleted for good after {keepDays} days.
            </p>

            {items.data.length === 0 ? (
                <p className="velvet-surface rounded-3xl p-6 text-base text-mauve">The trash is empty.</p>
            ) : (
                <>
                    <div className="flex flex-wrap items-center gap-2">
                        <button
                            type="button"
                            disabled={selected.length === 0}
                            onClick={() => {
                                markRestored(selected);
                                router.post('/trash/restorations', { media_item_ids: selected }, after);
                            }}
                            className="min-h-11 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-40"
                        >
                            Restore {selected.length > 0 ? selected.length : ''}
                        </button>
                        {canDelete && (
                            <>
                                <button
                                    type="button"
                                    disabled={selected.length === 0}
                                    onClick={() =>
                                        confirm(`Delete ${selected.length} for good? This can't be undone.`) &&
                                        router.post('/trash/deletions', { media_item_ids: selected }, after)
                                    }
                                    className="min-h-11 rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve hover:border-danger hover:text-danger disabled:opacity-40"
                                >
                                    Delete for good
                                </button>
                                <button
                                    type="button"
                                    onClick={() =>
                                        confirm("Empty the whole trash? This can't be undone.") &&
                                        router.post('/trash/deletions', { all: true }, after)
                                    }
                                    className="ml-auto min-h-11 rounded-full px-4 text-sm text-mauve-dim hover:text-danger"
                                >
                                    Empty trash
                                </button>
                            </>
                        )}
                    </div>
                    <InfiniteScroll
                        data="items"
                        onlyNext
                        className="grid grid-cols-3 gap-1 sm:grid-cols-4 sm:gap-2 lg:grid-cols-6 xl:grid-cols-8"
                    >
                        {items.data.map((item) => {
                            const isSelected = selected.includes(item.id);

                            return (
                                <button
                                    key={item.id}
                                    type="button"
                                    aria-pressed={isSelected}
                                    onClick={() => toggle(item.id)}
                                    className={`relative aspect-[3/4] overflow-hidden rounded-xl bg-plum-900 ${isSelected ? 'ring-2 ring-rose' : 'opacity-70 hover:opacity-100'}`}
                                >
                                    <img
                                        src={`/media/${item.id}/thumbnail`}
                                        alt={item.path}
                                        loading="lazy"
                                        className="size-full object-cover"
                                    />
                                </button>
                            );
                        })}
                    </InfiniteScroll>
                </>
            )}
        </AppLayout>
    );
}
