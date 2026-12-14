import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import FilterBar from '../../components/FilterBar';
import MediaGrid from '../../components/MediaGrid';
import AppLayout from '../../layouts/AppLayout';
import type { CursorPage, MediaFilters, MediaItem } from '../../types';

interface Props {
    list: { id: number; name: string };
    filters: MediaFilters;
    items: CursorPage<MediaItem>;
}

export default function ListShow({ list, filters, items }: Props) {
    const [renaming, setRenaming] = useState(false);
    const isFavorites = list.id === 0;

    return (
        <AppLayout title={list.name} wide>
            <Head title={list.name} />

            <div className="-mt-4 flex flex-wrap items-center gap-x-4 gap-y-2">
                <Link href="/lists" className="text-sm text-mauve-dim hover:text-rose">
                    ← Lists
                </Link>
                {!isFavorites && !renaming && (
                    <>
                        <button
                            type="button"
                            onClick={() => setRenaming(true)}
                            className="text-sm text-mauve-dim hover:text-rose"
                        >
                            Rename
                        </button>
                        <Form
                            action={`/lists/${list.id}`}
                            method="delete"
                            onBefore={() =>
                                confirm(`Delete “${list.name}”? The photos and videos stay in your library.`)
                            }
                        >
                            <button type="submit" className="text-sm text-mauve-dim hover:text-danger">
                                Delete list
                            </button>
                        </Form>
                    </>
                )}
            </div>

            {renaming && (
                <Form
                    action={`/lists/${list.id}`}
                    method="put"
                    onSuccess={() => setRenaming(false)}
                    className="flex max-w-md gap-2"
                >
                    <input
                        name="name"
                        defaultValue={list.name}
                        required
                        maxLength={120}
                        autoFocus
                        aria-label="List name"
                        className="min-h-11 min-w-0 flex-1 velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush focus:border-rose focus:outline-none"
                    />
                    <button
                        type="submit"
                        className="min-h-11 satin-rose rounded-full px-5 text-sm font-semibold text-night"
                    >
                        Save
                    </button>
                </Form>
            )}

            <FilterBar
                filters={filters}
                fixed={isFavorites ? ['liked'] : ['list']}
                placeholder={`Search ${list.name}`}
            />
            <MediaGrid
                items={items}
                filters={filters}
                empty={
                    isFavorites
                        ? 'Nothing here yet. Tap the heart on any photo or video to keep it here.'
                        : 'Nothing on this list yet. Add photos and videos from the viewer with the list button.'
                }
            />
        </AppLayout>
    );
}
