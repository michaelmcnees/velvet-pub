import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import Shelf from '../components/Shelf';
import FilterBar from '../components/FilterBar';
import MediaGrid from '../components/MediaGrid';
import AppLayout from '../layouts/AppLayout';
import type { CursorPage, Library, MediaFilters, MediaItem, ShelfCard } from '../types';

interface Props {
    filters: MediaFilters;
    hasLibraries: boolean;
    libraries: Library[];
    shelf: ShelfCard[];
    items: CursorPage<MediaItem>;
}

export default function Home({ filters, hasLibraries, libraries, shelf, items }: Props) {
    const { auth, activity } = usePage().props;
    const { user, permissions } = auth;
    const [newItems, setNewItems] = useState(false);
    const lastReady = useRef(activity?.ready);

    const showNewItems = () => {
        setNewItems(false);
        router.reload({ only: ['items', 'hasLibraries', 'shelf'], reset: ['items'] });
    };

    // When more files finish processing, load them in place if the grid's top is in view, or offer
    // them otherwise, so the page doesn't jump while someone is browsing further down.
    useEffect(() => {
        const ready = activity?.ready;
        const previous = lastReady.current;
        lastReady.current = ready;
        if (ready === undefined || previous === undefined || ready <= previous) {
            return;
        }
        if (window.scrollY < 300) {
            showNewItems();
        } else {
            setNewItems(true);
        }
    }, [activity?.ready]);

    return (
        <AppLayout title={`Good to see you, ${user?.name ?? ''}`} wide>
            <Head title="Library" />

            {newItems && (
                <button
                    type="button"
                    onClick={() => {
                        window.scrollTo({ top: 0, behavior: 'smooth' });
                        showNewItems();
                    }}
                    className="fixed top-[max(1rem,env(safe-area-inset-top))] left-1/2 z-20 -translate-x-1/2 satin-rose rounded-full px-5 py-2.5 text-sm font-semibold text-night shadow-lg lg:ml-32"
                >
                    New items · show
                </button>
            )}

            {hasLibraries ? (
                <>
                    {!filters.q && <Shelf cards={shelf} filters={filters} libraries={libraries} />}
                    <FilterBar filters={filters} libraries={libraries} canSave />
                    <MediaGrid items={items} filters={filters} empty={emptyMessage(filters)} />
                </>
            ) : (
                <section className="flex flex-col gap-3 velvet-surface rounded-3xl p-6">
                    <h2 className="font-serif text-2xl font-medium text-rose">Your library is empty</h2>
                    {permissions.libraries.manage ? (
                        <>
                            <p className="text-base leading-relaxed text-mauve">
                                Point Velvet at a folder on your media volume and it will find every photo and video
                                inside, make thumbnails, and keep watching for new files.
                            </p>
                            <Link
                                href="/libraries/create"
                                className="mt-2 inline-flex min-h-12 items-center justify-center self-start satin-rose rounded-full px-6 text-base font-semibold text-night hover:brightness-105"
                            >
                                Add a library
                            </Link>
                        </>
                    ) : (
                        <p className="text-base leading-relaxed text-mauve">
                            Nothing has been added yet. Once an admin adds a library, it will show up here.
                        </p>
                    )}
                </section>
            )}
        </AppLayout>
    );
}

function emptyMessage(filters: MediaFilters): string {
    if (filters.q || filters.rating || filters.library) {
        return 'Nothing matches. Try a different search or fewer filters.';
    }

    return 'Nothing here yet. New files appear once a scan has finished making their thumbnails.';
}
