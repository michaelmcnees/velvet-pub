import { Form, Head, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import EditDetails from '../../components/EditDetails';
import { formatDuration, formatSize } from '../../lib/format';
import { preloadNow } from '../../lib/preload';
import type { ListChoice, MediaItem, MediaKind } from '../../types';
import { markRestored, markTrashed } from '../../lib/trashed';
import { useViewerGestures } from '../../lib/useViewerGestures';

interface Props {
    item: MediaItem;
    title: string;
    previous: number | null;
    next: number | null;
    nearby: { id: number; kind: MediaKind; size: number }[];
    favorite: boolean;
    lists: ListChoice[];
    collections: ListChoice[];
}

export default function MediaShow({ item, title, previous, next, nearby, favorite, lists, collections }: Props) {
    const [detailsOpen, setDetailsOpen] = useState(false);
    const [listsOpen, setListsOpen] = useState(false);
    const [editing, setEditing] = useState(false);
    const [undoable, setUndoable] = useState<number | null>(null);

    useEffect(() => {
        if (undoable === null) return;
        const timer = setTimeout(() => setUndoable(null), 8000);

        return () => clearTimeout(timer);
    }, [undoable]);

    const trash = () => {
        const trashed = item.id;
        router.post(
            '/trash',
            { media_item_ids: [trashed] },
            {
                preserveState: true,
                onSuccess: () => {
                    markTrashed([trashed]);
                    setUndoable(trashed);
                    setDetailsOpen(false);
                    if (next !== null) go(next);
                    else if (previous !== null) go(previous);
                    else close();
                },
            },
        );
    };

    const undo = (id: number) => {
        setUndoable(null);
        markRestored([id]);
        router.post(
            '/trash/restorations',
            { media_item_ids: [id] },
            { onSuccess: () => router.visit(`/media/${id}${window.location.search}`, { replace: true }) },
        );
    };
    const [liked, setLiked] = useState(favorite);
    useEffect(() => setLiked(favorite), [favorite, item.id]);

    const quietly = { preserveScroll: true, preserveState: true, only: ['favorite', 'lists', 'collections'] };
    const toggleFavorite = () => {
        setLiked(!liked);
        if (liked) {
            router.delete(`/media/${item.id}/favorite`, quietly);
        } else {
            router.post(`/media/${item.id}/favorite`, {}, quietly);
        }
    };
    const toggleCollection = (collection: ListChoice) => {
        if (collection.has) {
            router.delete(`/collections/${collection.id}/items/${item.id}`, quietly);
        } else {
            router.post(`/collections/${collection.id}/items`, { media_item_ids: [item.id] }, quietly);
        }
    };
    const toggleList = (list: ListChoice) => {
        if (list.has) {
            router.delete(`/lists/${list.id}/items/${item.id}`, quietly);
        } else {
            router.post(`/lists/${list.id}/items`, { media_item_ids: [item.id] }, quietly);
        }
    };

    // A step to either side is ready before the swipe: its page and its file.
    useEffect(() => {
        for (const near of nearby) {
            router.prefetch(`/media/${near.id}${window.location.search}`, { method: 'get' }, { cacheFor: '1m' });
            preloadNow(near);
        }
    }, [nearby]);

    const go = (id: number | null) => {
        if (id !== null) {
            router.visit(`/media/${id}${window.location.search}`, { replace: true, preserveState: true });
        }
    };

    // Steps replace the history entry, so going back returns to the grid where it was scrolled.
    const close = () => {
        if (window.history.length > 1) {
            window.history.back();
        } else {
            router.visit('/');
        }
    };

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (editing) {
                if (event.key === 'Escape') setEditing(false);
                return;
            }
            if (event.key === 'ArrowLeft') go(previous);
            if (event.key === 'ArrowRight') go(next);
            if (event.key === 'Escape') close();
            const typing = event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement;
            if (editing || typing) return;
            if (event.key === 'f') toggleFavorite();
            if (event.key === 'e') setEditing(true);
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    });

    const gestures = useViewerGestures({
        zoomable: item.kind === 'photo',
        onPrevious: () => go(previous),
        onNext: () => go(next),
        onClose: close,
        resetKey: item.id,
    });

    const details = [
        item.date ? new Date(item.date).toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' }) : null,
        item.rating !== null
            ? `${'★'.repeat(Math.round(item.rating / 20))}${'☆'.repeat(5 - Math.round(item.rating / 20))}`
            : null,
        item.width && item.height ? `${item.width} × ${item.height}` : null,
        item.kind === 'video' ? formatDuration(item.duration_ms) : null,
        formatSize(item.size),
        item.library?.name,
    ].filter(Boolean);

    return (
        <div
            className="fixed inset-0 flex flex-col"
            style={{ backgroundColor: `rgb(0 0 0 / ${gestures.backdropOpacity})` }}
        >
            <Head title={title} />

            <header className="absolute inset-x-0 top-0 z-10 flex items-center gap-3 bg-gradient-to-b from-black/70 to-transparent px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-8">
                <button
                    type="button"
                    onClick={close}
                    aria-label="Back to library"
                    className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush hover:bg-white/10"
                >
                    <svg
                        width="22"
                        height="22"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.8"
                        aria-hidden="true"
                    >
                        <path d="M15 5l-7 7 7 7" />
                    </svg>
                </button>
                <h1 className="min-w-0 flex-1 truncate font-serif text-xl italic text-blush">{title}</h1>
            </header>

            <div
                className="flex min-h-0 flex-1 touch-none items-center justify-center overflow-hidden"
                {...gestures.handlers}
            >
                <div className="flex size-full items-center justify-center" style={gestures.content}>
                    {item.kind === 'video' ? (
                        <video
                            key={item.id}
                            src={`/media/${item.id}/file`}
                            poster={`/media/${item.id}/thumbnail`}
                            controls
                            playsInline
                            preload="metadata"
                            className="max-h-full max-w-full"
                        />
                    ) : (
                        <img
                            key={item.id}
                            src={`/media/${item.id}/file`}
                            alt={title}
                            className="max-h-full max-w-full object-contain"
                        />
                    )}
                </div>
            </div>

            {listsOpen && (
                <section
                    aria-label="Lists"
                    className="absolute inset-x-4 bottom-[max(6rem,calc(env(safe-area-inset-bottom)+5rem))] mx-auto flex max-w-md flex-col gap-3 velvet-surface rounded-2xl px-5 py-4 text-sm text-mauve"
                >
                    <h2 className="font-serif text-lg text-rose italic">Your lists</h2>
                    {lists.length > 0 && (
                        <ul className="flex flex-col gap-1">
                            {lists.map((list) => (
                                <li key={list.id}>
                                    <label className="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl px-2 text-base text-blush hover:bg-white/5">
                                        <input
                                            type="checkbox"
                                            checked={list.has}
                                            onChange={() => toggleList(list)}
                                            className="size-5 accent-rose"
                                        />
                                        {list.name}
                                    </label>
                                </li>
                            ))}
                        </ul>
                    )}
                    <Form
                        action="/lists"
                        method="post"
                        options={{ preserveScroll: true, preserveState: true, only: ['lists', 'collections'] }}
                        resetOnSuccess
                        className="flex gap-2"
                    >
                        <input type="hidden" name="media_item_ids[]" value={item.id} />
                        <input
                            name="name"
                            required
                            maxLength={120}
                            placeholder="New list"
                            aria-label="New list name"
                            className="min-h-11 min-w-0 flex-1 rounded-full border border-plum-700 bg-plum-950 px-4 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                        />
                        <button
                            type="submit"
                            className="min-h-11 shrink-0 satin-rose rounded-full px-4 text-sm font-semibold text-night"
                        >
                            Add
                        </button>
                    </Form>
                    {collections.length > 0 && (
                        <>
                            <h2 className="pt-1 font-serif text-lg text-rose italic">Collections</h2>
                            <ul className="flex flex-col gap-1">
                                {collections.map((collection) => (
                                    <li key={collection.id}>
                                        <label className="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl px-2 text-base text-blush hover:bg-white/5">
                                            <input
                                                type="checkbox"
                                                checked={collection.has}
                                                onChange={() => toggleCollection(collection)}
                                                className="size-5 accent-rose"
                                            />
                                            {collection.name}
                                        </label>
                                    </li>
                                ))}
                            </ul>
                        </>
                    )}
                </section>
            )}

            {detailsOpen && (
                <section
                    aria-label="Details"
                    className="absolute inset-x-4 bottom-[max(6rem,calc(env(safe-area-inset-bottom)+5rem))] mx-auto flex max-w-md flex-col gap-2 velvet-surface rounded-2xl px-5 py-4 text-sm text-mauve"
                >
                    {(item.creators?.length || item.studio) && (
                        <p className="flex flex-wrap gap-x-2 font-serif text-lg text-rose italic">
                            {item.creators?.map((creator) => (
                                <Link key={creator.id} href={`/creators/${creator.id}`} className="hover:underline">
                                    {creator.name}
                                </Link>
                            ))}
                            {item.studio && (
                                <Link href={`/studios/${item.studio.id}`} className="text-mauve hover:underline">
                                    {item.studio.name}
                                </Link>
                            )}
                        </p>
                    )}
                    {item.details && <p className="leading-relaxed text-blush">{item.details}</p>}
                    <p>{details.join(' · ')}</p>
                    {item.source_url && (
                        <a
                            href={item.source_url}
                            target="_blank"
                            rel="noreferrer noopener"
                            className="self-start text-rose hover:underline"
                        >
                            From {new URL(item.source_url).hostname.replace(/^www\./, '')}
                        </a>
                    )}
                    {item.tags && item.tags.length > 0 && (
                        <ul className="flex flex-wrap gap-1.5 pt-1">
                            {item.tags.map((tag) => (
                                <li key={tag.id}>
                                    <Link
                                        href={`/tags/${tag.id}`}
                                        className="block rounded-full border border-plum-700 px-2.5 py-0.5 text-xs hover:border-rose hover:text-rose"
                                    >
                                        {tag.name}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                    {item.kind === 'video' && item.library?.kind === 'general' && (
                        <div className="flex items-center gap-3 pt-1 text-sm">
                            <button
                                type="button"
                                onClick={() =>
                                    router.post(`/media/${item.id}/identification`, {}, { preserveScroll: true })
                                }
                                className="min-h-10 rounded-full border border-plum-700 px-4 font-medium text-blush hover:border-rose hover:text-rose"
                            >
                                Match on StashDB
                            </button>
                            {item.stash_id && (
                                <a
                                    href={`https://stashdb.org/scenes/${item.stash_id}`}
                                    target="_blank"
                                    rel="noreferrer noopener"
                                    className="text-mauve underline-offset-4 hover:text-rose hover:underline"
                                >
                                    View on StashDB
                                </a>
                            )}
                        </div>
                    )}
                    <div className="flex gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setEditing(true)}
                            className="min-h-10 flex-1 rounded-full border border-plum-700 px-4 text-sm font-medium text-blush hover:border-rose hover:text-rose"
                        >
                            Edit details
                        </button>
                        <button
                            type="button"
                            onClick={trash}
                            className="min-h-10 rounded-full border border-plum-700 px-4 text-sm font-medium text-mauve hover:border-danger hover:text-danger"
                        >
                            Move to trash
                        </button>
                    </div>
                </section>
            )}

            {editing && <EditDetails item={item} onClose={() => setEditing(false)} />}

            {undoable !== null && (
                <div
                    role="status"
                    className="absolute top-[max(5rem,calc(env(safe-area-inset-top)+4rem))] left-1/2 z-20 flex -translate-x-1/2 items-center gap-3 velvet-surface rounded-full py-1.5 pr-1.5 pl-4 text-sm text-blush"
                >
                    Moved to the trash
                    <button
                        type="button"
                        onClick={() => undo(undoable)}
                        className="min-h-9 satin-rose rounded-full px-4 font-semibold text-night"
                    >
                        Undo
                    </button>
                </div>
            )}

            <nav
                aria-label="Viewer"
                className="absolute inset-x-0 bottom-0 z-10 flex items-center justify-between gap-2 bg-gradient-to-t from-black/70 to-transparent px-4 pt-8 pb-[max(1rem,env(safe-area-inset-bottom))]"
            >
                <span className="hidden sm:block">
                    <StepButton
                        label="Previous"
                        disabled={previous === null}
                        onClick={() => go(previous)}
                        direction="left"
                    />
                </span>
                <div className="mx-auto flex items-center gap-6">
                    <button
                        type="button"
                        onClick={toggleFavorite}
                        aria-pressed={liked}
                        aria-label={liked ? 'Remove from favorites' : 'Add to favorites'}
                        className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush hover:bg-white/10 aria-pressed:text-rose"
                    >
                        <svg
                            width="22"
                            height="22"
                            viewBox="0 0 24 24"
                            fill={liked ? 'currentColor' : 'none'}
                            stroke="currentColor"
                            strokeWidth="1.7"
                            aria-hidden="true"
                        >
                            <path d="M12 20s-7.5-4.6-7.5-10.2A4.3 4.3 0 0 1 12 7.2a4.3 4.3 0 0 1 7.5 2.6C19.5 15.4 12 20 12 20z" />
                        </svg>
                    </button>
                    <button
                        type="button"
                        onClick={() => {
                            setListsOpen((open) => !open);
                            setDetailsOpen(false);
                        }}
                        aria-expanded={listsOpen}
                        aria-label="Add to a list"
                        className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush hover:bg-white/10 aria-expanded:text-rose"
                    >
                        <svg
                            width="22"
                            height="22"
                            viewBox="0 0 24 24"
                            fill={[...lists, ...collections].some((list) => list.has) ? 'currentColor' : 'none'}
                            stroke="currentColor"
                            strokeWidth="1.7"
                            aria-hidden="true"
                        >
                            <path d="M6.5 4h11a1 1 0 0 1 1 1v15l-6.5-4-6.5 4V5a1 1 0 0 1 1-1z" />
                        </svg>
                    </button>
                    <button
                        type="button"
                        onClick={() => {
                            setDetailsOpen((open) => !open);
                            setListsOpen(false);
                        }}
                        aria-expanded={detailsOpen}
                        aria-label="Details"
                        className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush hover:bg-white/10 aria-expanded:text-rose"
                    >
                        <svg
                            width="22"
                            height="22"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth="1.7"
                            aria-hidden="true"
                        >
                            <circle cx="12" cy="12" r="9" />
                            <path d="M12 11v6M12 7.5v.5" />
                        </svg>
                    </button>
                </div>
                <span className="hidden sm:block">
                    <StepButton label="Next" disabled={next === null} onClick={() => go(next)} direction="right" />
                </span>
            </nav>
        </div>
    );
}

function StepButton({
    label,
    disabled,
    onClick,
    direction,
}: {
    label: string;
    disabled: boolean;
    onClick: () => void;
    direction: 'left' | 'right';
}) {
    return (
        <button
            type="button"
            aria-label={label}
            disabled={disabled}
            onClick={onClick}
            className="flex size-12 items-center justify-center rounded-full bg-night/70 text-blush backdrop-blur hover:text-rose disabled:invisible"
        >
            <svg
                width="22"
                height="22"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                aria-hidden="true"
            >
                <path d={direction === 'left' ? 'M15 5l-7 7 7 7' : 'M9 5l7 7-7 7'} />
            </svg>
        </button>
    );
}
