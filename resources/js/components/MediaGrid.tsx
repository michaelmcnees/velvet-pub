import { InfiniteScroll, Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { filterQuery } from '../lib/filters';
import { formatDuration } from '../lib/format';
import { forgetPreload, preloadNow, preloadWhenIdle } from '../lib/preload';
import { isTrashed } from '../lib/trashed';
import type { CursorPage, MediaFilters, MediaItem } from '../types';
import SelectionBar from './SelectionBar';

export default function MediaGrid({
    items: page,
    filters,
    empty,
}: {
    items: CursorPage<MediaItem>;
    filters: MediaFilters;
    empty: string;
}) {
    const [selected, setSelected] = useState<number[] | null>(null);
    const items = { ...page, data: page.data.filter((item) => !isTrashed(item.id)) };

    if (items.data.length === 0) {
        return <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">{empty}</p>;
    }

    // The viewer gets the same filters, so swiping stays inside this grid.
    const query = filterQuery({ ...filters, seed: '' });
    const toggle = (id: number) =>
        setSelected((current) =>
            current?.includes(id) ? current.filter((other) => other !== id) : [...(current ?? []), id],
        );

    return (
        <>
            <div className="-mb-3 flex min-h-9 items-center justify-end gap-4 text-sm">
                {selected === null ? (
                    <>
                        <Link href={`/reel${query}`} className="text-mauve-dim hover:text-rose">
                            Play as reel
                        </Link>
                        <button
                            type="button"
                            onClick={() => setSelected([])}
                            className="text-mauve-dim hover:text-rose"
                        >
                            Select
                        </button>
                    </>
                ) : (
                    <>
                        <span className="mr-auto text-blush">{selected.length} selected</span>
                        <button
                            type="button"
                            onClick={() => setSelected(items.data.map((item) => item.id))}
                            className="text-mauve-dim hover:text-rose"
                        >
                            Select all {items.data.length}
                        </button>
                        <button type="button" onClick={() => setSelected(null)} className="font-medium text-rose">
                            Done
                        </button>
                    </>
                )}
            </div>
            <InfiniteScroll
                data="items"
                onlyNext
                buffer={800}
                className="grid grid-cols-3 gap-1 sm:grid-cols-4 sm:gap-2 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-8"
                loading={<p className="col-span-full py-6 text-center text-sm text-mauve">Loading more…</p>}
            >
                {items.data.map((item) => (
                    <Tile
                        key={item.id}
                        item={item}
                        query={query}
                        selected={selected === null ? undefined : selected.includes(item.id)}
                        onSelect={() => toggle(item.id)}
                    />
                ))}
            </InfiniteScroll>
            {selected !== null && <SelectionBar ids={selected} onDone={() => setSelected(null)} />}
        </>
    );
}

function Tile({
    item,
    query,
    selected,
    onSelect,
}: {
    item: MediaItem;
    query: string;
    selected?: boolean;
    onSelect: () => void;
}) {
    const className =
        'group relative block aspect-[3/4] w-full overflow-hidden rounded-xl bg-plum-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-rose';
    const body = (
        <>
            <img
                src={`/media/${item.id}/thumbnail`}
                alt=""
                loading="lazy"
                decoding="async"
                className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
            />
            {item.kind === 'video' && (
                <span className="absolute right-1.5 bottom-1.5 flex items-center gap-1 rounded-full bg-night/75 px-2 py-0.5 text-xs font-medium text-blush backdrop-blur">
                    <svg width="9" height="10" viewBox="0 0 9 10" fill="currentColor" aria-hidden="true">
                        <path d="M0 0l9 5-9 5z" />
                    </svg>
                    {formatDuration(item.duration_ms)}
                </span>
            )}
            <span className="sr-only">{item.title ?? item.path.split('/').pop()}</span>
            {selected !== undefined && (
                <span
                    aria-hidden="true"
                    className={`absolute inset-0 flex items-start justify-end p-1.5 ${selected ? 'bg-night/40 ring-2 ring-rose ring-inset' : ''}`}
                >
                    <span
                        className={`flex size-6 items-center justify-center rounded-full border text-xs font-bold ${selected ? 'satin-rose border-transparent text-night' : 'border-blush/80 bg-night/40'}`}
                    >
                        {selected ? '✓' : ''}
                    </span>
                </span>
            )}
        </>
    );

    if (selected !== undefined) {
        return (
            <button type="button" aria-pressed={selected} onClick={onSelect} className={className}>
                {body}
            </button>
        );
    }

    return <OpenTile item={item} href={`/media/${item.id}${query}`} className={className} body={body} />;
}

// Tiles that stay on screen fetch their photo ahead of time, and the page and file of a tile
// someone reaches for start loading before the tap lands, so the viewer opens without waiting.
function OpenTile({
    item,
    href,
    className,
    body,
}: {
    item: MediaItem;
    href: string;
    className: string;
    body: React.ReactNode;
}) {
    const ref = useRef<HTMLAnchorElement>(null);

    useEffect(() => {
        const tile = ref.current;
        if (!tile) return;
        let dwell: ReturnType<typeof setTimeout> | undefined;
        const observer = new IntersectionObserver(([entry]) => {
            clearTimeout(dwell);
            if (entry.isIntersecting) {
                dwell = setTimeout(() => preloadWhenIdle(item), 600);
            } else {
                forgetPreload(item.id);
            }
        });
        observer.observe(tile);

        return () => {
            clearTimeout(dwell);
            observer.disconnect();
            forgetPreload(item.id);
        };
    }, [item]);

    const reach = () => preloadNow(item);

    return (
        <Link
            ref={ref}
            href={href}
            prefetch={['hover', 'click']}
            cacheFor="1m"
            onPointerEnter={reach}
            onPointerDown={reach}
            onFocus={reach}
            className={className}
        >
            {body}
        </Link>
    );
}
