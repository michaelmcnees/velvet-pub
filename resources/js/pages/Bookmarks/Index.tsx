import { Form, Head, InfiniteScroll, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import CatalogueTabs from '../../components/CatalogueTabs';
import AppLayout from '../../layouts/AppLayout';
import type { Bookmark, CursorPage } from '../../types';

export default function BookmarksIndex({
    bookmarks,
    search,
}: {
    bookmarks: CursorPage<Bookmark>;
    search: { q: string };
}) {
    const [q, setQ] = useState(search.q ?? '');
    const typed = useRef(false);

    useEffect(() => {
        if (!typed.current) return;
        const timer = setTimeout(
            () => router.get('/bookmarks', q.trim() ? { q: q.trim() } : {}, { preserveState: true, replace: true }),
            300,
        );

        return () => clearTimeout(timer);
    }, [q]);

    return (
        <AppLayout title="Browse" wide>
            <Head title="Bookmarks" />
            <CatalogueTabs current="bookmarks" />

            <Form action="/bookmarks" method="post" resetOnSuccess className="flex max-w-xl flex-col gap-1">
                {({ errors, processing }) => (
                    <>
                        <div className="flex gap-2">
                            <label className="flex min-w-0 flex-1">
                                <span className="sr-only">Link to save</span>
                                <input
                                    name="url"
                                    type="url"
                                    inputMode="url"
                                    required
                                    placeholder="Paste a link to a video"
                                    className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                                />
                            </label>
                            <button
                                type="submit"
                                disabled={processing}
                                className="min-h-11 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                            >
                                {processing ? 'Saving…' : 'Save'}
                            </button>
                        </div>
                        {errors.url && <span className="px-5 text-sm text-danger">{errors.url}</span>}
                    </>
                )}
            </Form>

            <label className="flex max-w-xl">
                <span className="sr-only">Search bookmarks</span>
                <input
                    type="search"
                    value={q}
                    onChange={(event) => {
                        typed.current = true;
                        setQ(event.target.value);
                    }}
                    placeholder="Search titles, notes, creators, tags"
                    className="min-h-11 w-full rounded-full border border-plum-700 bg-transparent px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                />
            </label>

            {bookmarks.data.length === 0 ? (
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    {search.q
                        ? 'No bookmarks match that.'
                        : 'Bookmarks remember videos that live elsewhere on the web. Paste a link and Velvet keeps its title, preview and, where the site offers one, its own player, with your notes, creators and tags alongside.'}
                </p>
            ) : (
                <InfiniteScroll
                    data="bookmarks"
                    onlyNext
                    buffer={800}
                    className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
                    loading={<p className="col-span-full py-6 text-center text-sm text-mauve">Loading more…</p>}
                >
                    {bookmarks.data.map((bookmark) => (
                        <Link
                            key={bookmark.id}
                            href={`/bookmarks/${bookmark.id}`}
                            className="group flex flex-col gap-2"
                        >
                            <span className="relative block aspect-video overflow-hidden rounded-2xl bg-plum-900">
                                <img
                                    src={`/bookmarks/${bookmark.id}/thumbnail`}
                                    alt=""
                                    loading="lazy"
                                    onError={(event) => (event.currentTarget.style.visibility = 'hidden')}
                                    className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                                />
                                <span className="absolute bottom-2 left-2 rounded-full bg-night/70 px-2.5 py-0.5 text-xs text-blush backdrop-blur">
                                    {bookmark.site}
                                </span>
                                {!bookmark.private && (
                                    <span className="absolute top-2 right-2 rounded-full bg-night/70 px-2.5 py-0.5 text-xs text-rose backdrop-blur">
                                        Shared
                                    </span>
                                )}
                            </span>
                            <span className="line-clamp-2 text-sm font-medium text-blush">{bookmark.title}</span>
                            {bookmark.creators && bookmark.creators.length > 0 && (
                                <span className="-mt-1 truncate text-xs text-mauve">
                                    {bookmark.creators.map((creator) => creator.name).join(', ')}
                                </span>
                            )}
                        </Link>
                    ))}
                </InfiniteScroll>
            )}
        </AppLayout>
    );
}
