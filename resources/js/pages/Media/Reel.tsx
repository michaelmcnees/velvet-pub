import { Head, InfiniteScroll, Link, router } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { filterQuery } from '../../lib/filters';
import type { CursorPage, MediaFilters, MediaItem } from '../../types';
import { useDragRightToClose } from '../../lib/useViewerGestures';
import ReelVideo, { ReelControls } from '../../components/ReelVideo';

interface Props {
    items: CursorPage<MediaItem>;
    filters: MediaFilters;
    favorites: number[];
}

const chromeLingers = 2800;

// The reel plays a grid full screen, one item per swipe. It keeps the chrome quiet: no counts,
// no action rail, just the creator and two small controls that fade away while you watch.
export default function Reel({ items, filters, favorites }: Props) {
    const [active, setActive] = useState<number | null>(items.data[0]?.id ?? null);
    const [muted, setMuted] = useState(true);
    const muteBlocked = useCallback(() => setMuted(true), []);
    const [chrome, setChrome] = useState(true);
    const [liked, setLiked] = useState(() => new Set(favorites));
    const [video, setVideo] = useState<HTMLVideoElement | null>(null);
    const slides = useRef(new Map<number, HTMLElement>());
    const hideTimer = useRef(0);
    const videoRef = useRef<HTMLVideoElement | null>(null);
    videoRef.current = video;
    const query = filterQuery({ ...filters, seed: '' });

    const wake = useCallback(() => {
        setChrome(true);
        window.clearTimeout(hideTimer.current);
        // A paused clip keeps its controls up.
        hideTimer.current = window.setTimeout(() => {
            if (!videoRef.current?.paused) setChrome(false);
        }, chromeLingers);
    }, []);

    useEffect(() => {
        const root = document.documentElement;
        root.style.scrollSnapType = 'y mandatory';
        root.style.overscrollBehaviorY = 'contain';
        wake();

        return () => {
            root.style.scrollSnapType = '';
            root.style.overscrollBehaviorY = '';
            window.clearTimeout(hideTimer.current);
        };
    }, [wake]);

    useEffect(() => {
        const observer = new IntersectionObserver(
            (entries) => {
                for (const entry of entries) {
                    if (entry.isIntersecting) {
                        setActive(Number((entry.target as HTMLElement).dataset.id));
                    }
                }
            },
            { threshold: 0.6 },
        );
        slides.current.forEach((slide) => observer.observe(slide));

        return () => observer.disconnect();
    }, [items.data.length]);

    const index = items.data.findIndex((item) => item.id === active);
    const current = index >= 0 ? items.data[index] : undefined;

    useEffect(() => {
        if (current?.kind !== 'video') setVideo(null);
    }, [current]);

    const step = (by: number) => {
        const target = items.data[index + by];
        if (target) slides.current.get(target.id)?.scrollIntoView({ behavior: 'smooth' });
    };

    const roulette = new URLSearchParams(window.location.search).has('roulette');

    const close = () => {
        if (window.history.length > 1) window.history.back();
        else router.visit('/');
    };
    const dragRight = useDragRightToClose(close);

    const toggleFavorite = (item: MediaItem) => {
        const next = new Set(liked);
        const options = { preserveScroll: true, preserveState: true, only: ['favorites'] };
        if (liked.has(item.id)) {
            next.delete(item.id);
            router.delete(`/media/${item.id}/favorite`, options);
        } else {
            next.add(item.id);
            router.post(`/media/${item.id}/favorite`, {}, options);
        }
        setLiked(next);
    };

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'ArrowDown' || event.key === 'j') {
                event.preventDefault();
                step(1);
            }
            if (event.key === 'ArrowUp' || event.key === 'k') {
                event.preventDefault();
                step(-1);
            }
            if (event.key === 'm') setMuted((value) => !value);
            if (event.key === 'f' && current) toggleFavorite(current);
            if (event.key === 'Escape') close();
            wake();
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    });

    if (items.data.length === 0) {
        return (
            <div className="flex h-dvh flex-col items-center justify-center gap-4 bg-black px-8 text-center">
                <Head title="Reel" />
                <p className="text-base text-mauve">Nothing to play with these filters.</p>
                <button type="button" onClick={close} className="text-rose hover:underline">
                    Go back
                </button>
            </div>
        );
    }

    return (
        <div className="bg-black" onPointerMove={wake} {...dragRight}>
            <Head title="Reel" />

            <InfiniteScroll data="items" onlyNext buffer={1600}>
                {items.data.map((item, position) => (
                    <section
                        key={item.id}
                        data-id={item.id}
                        ref={(node) => {
                            if (node) slides.current.set(item.id, node);
                            else slides.current.delete(item.id);
                        }}
                        className="relative h-dvh snap-start snap-always overflow-hidden"
                    >
                        <Slide
                            item={item}
                            active={item.id === active}
                            near={Math.abs(position - index) <= 1}
                            muted={muted}
                            onMuteBlocked={muteBlocked}
                            onActiveVideo={setVideo}
                            onTap={() => (chrome ? setChrome(false) : wake())}
                            onVideoTap={wake}
                            onDoubleTap={() => toggleFavorite(item)}
                            liked={liked.has(item.id)}
                        />
                    </section>
                ))}
            </InfiniteScroll>

            <div
                className={`pointer-events-none fixed inset-0 z-10 transition-opacity duration-500 ${chrome ? 'opacity-100' : 'opacity-0'}`}
            >
                <div className="pointer-events-auto absolute inset-x-0 top-0 flex items-center justify-between bg-gradient-to-b from-black/60 to-transparent px-4 pt-[calc(env(safe-area-inset-top)+0.75rem)] pb-10">
                    <button
                        type="button"
                        onClick={close}
                        aria-label="Back"
                        className="flex size-11 items-center justify-center rounded-full text-blush/90 hover:bg-white/10"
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
                    {roulette && (
                        <Link
                            href="/roulette"
                            className="flex min-h-11 items-center gap-2 rounded-full px-4 text-sm font-medium text-blush/90 hover:bg-white/10"
                        >
                            <span className="font-serif text-lg text-rose italic">V</span>
                            Roulette · change
                        </Link>
                    )}
                </div>

                {current && (
                    <div className="pointer-events-auto absolute inset-x-0 bottom-0 flex flex-col gap-1 bg-gradient-to-t from-black/70 via-black/30 to-transparent px-5 pt-16 pb-[max(1rem,env(safe-area-inset-bottom))]">
                        <div className="flex items-end gap-4">
                            <div className="min-w-0 flex-1">
                                {current.creators && current.creators.length > 0 && (
                                    <p className="truncate font-serif text-2xl text-rose italic">
                                        {current.creators.map((creator) => creator.name).join(' & ')}
                                    </p>
                                )}
                                {current.title && <p className="truncate text-sm text-mauve">{current.title}</p>}
                            </div>
                            <button
                                type="button"
                                onClick={() => toggleFavorite(current)}
                                aria-pressed={liked.has(current.id)}
                                aria-label={liked.has(current.id) ? 'Remove from favorites' : 'Add to favorites'}
                                className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10 aria-pressed:text-rose"
                            >
                                <svg
                                    width="22"
                                    height="22"
                                    viewBox="0 0 24 24"
                                    fill={liked.has(current.id) ? 'currentColor' : 'none'}
                                    stroke="currentColor"
                                    strokeWidth="1.6"
                                    aria-hidden="true"
                                >
                                    <path d="M12 20s-7.5-4.6-7.5-10.2A4.3 4.3 0 0 1 12 7.2a4.3 4.3 0 0 1 7.5 2.6C19.5 15.4 12 20 12 20z" />
                                </svg>
                            </button>
                            <Link
                                href={`/media/${current.id}${query}`}
                                aria-label="Details"
                                className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10"
                            >
                                <svg
                                    width="22"
                                    height="22"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="1.6"
                                    aria-hidden="true"
                                >
                                    <circle cx="12" cy="12" r="9" />
                                    <path d="M12 11v6M12 7.5v.5" />
                                </svg>
                            </Link>
                        </div>
                        {current.kind === 'video' && (
                            <ReelControls video={video} muted={muted} onMute={() => setMuted((value) => !value)} />
                        )}
                    </div>
                )}
            </div>
        </div>
    );
}

function Slide({
    item,
    active,
    near,
    muted,
    liked,
    onMuteBlocked,
    onActiveVideo,
    onTap,
    onVideoTap,
    onDoubleTap,
}: {
    item: MediaItem;
    active: boolean;
    near: boolean;
    muted: boolean;
    liked: boolean;
    onMuteBlocked: () => void;
    onActiveVideo: (video: HTMLVideoElement | null) => void;
    onTap: () => void;
    onVideoTap: () => void;
    onDoubleTap: () => void;
}) {
    const [bloom, setBloom] = useState(false);
    const lastTap = useRef(0);
    const tapTimer = useRef(0);

    const like = () => {
        if (!liked) onDoubleTap();
        setBloom(true);
        window.setTimeout(() => setBloom(false), 700);
    };

    // A second tap within a moment is a like; a single tap shows or hides the chrome.
    const tap = () => {
        const now = Date.now();
        if (now - lastTap.current < 300) {
            window.clearTimeout(tapTimer.current);
            lastTap.current = 0;
            like();
            return;
        }
        lastTap.current = now;
        tapTimer.current = window.setTimeout(onTap, 300);
    };

    return (
        <div
            className="absolute inset-0 flex items-center justify-center"
            onClick={item.kind === 'video' ? undefined : tap}
        >
            <img
                src={`/media/${item.id}/thumbnail`}
                alt=""
                aria-hidden="true"
                className="absolute inset-0 size-full scale-110 object-cover opacity-35 blur-2xl"
            />
            {item.kind === 'video' ? (
                <ReelVideo
                    src={`/media/${item.id}/file`}
                    poster={`/media/${item.id}/thumbnail`}
                    active={active}
                    near={near}
                    muted={muted}
                    onMuteBlocked={onMuteBlocked}
                    onActiveVideo={onActiveVideo}
                    onTap={onVideoTap}
                    onDoubleTap={like}
                />
            ) : (
                <img
                    src={near ? `/media/${item.id}/file` : `/media/${item.id}/thumbnail`}
                    alt={item.title ?? ''}
                    loading={near ? 'eager' : 'lazy'}
                    className="relative max-h-full max-w-full object-contain"
                />
            )}
            <svg
                width="96"
                height="96"
                viewBox="0 0 24 24"
                fill="currentColor"
                aria-hidden="true"
                className={`pointer-events-none absolute text-rose drop-shadow-lg transition-all duration-500 ${bloom ? 'scale-100 opacity-80' : 'scale-75 opacity-0'}`}
            >
                <path d="M12 20s-7.5-4.6-7.5-10.2A4.3 4.3 0 0 1 12 7.2a4.3 4.3 0 0 1 7.5 2.6C19.5 15.4 12 20 12 20z" />
            </svg>
        </div>
    );
}
