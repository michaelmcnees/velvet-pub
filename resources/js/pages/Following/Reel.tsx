import { Head, InfiniteScroll, router } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import type { CursorPage, RedgifsPost } from '../../types';
import { type FollowingFilters, followingQuery } from './Index';
import { useDragRightToClose } from '../../lib/useViewerGestures';
import ReelVideo, { ReelControls } from '../../components/ReelVideo';

interface Props {
    posts: CursorPage<RedgifsPost>;
    filters: FollowingFilters;
    canSave: boolean;
}

const chromeLingers = 2800;

// The Following reel plays posts in Velvet's own player, one per swipe, like the library's reel.
export default function FollowingReel({ posts, filters, canSave }: Props) {
    const [active, setActive] = useState<number | null>(posts.data[0]?.id ?? null);
    const [chrome, setChrome] = useState(true);
    const [muted, setMuted] = useState(true);
    const muteBlocked = useCallback(() => setMuted(true), []);
    const [saving, setSaving] = useState<Set<number>>(() => new Set());
    const [video, setVideo] = useState<HTMLVideoElement | null>(null);
    const slides = useRef(new Map<number, HTMLElement>());
    const hideTimer = useRef(0);
    const videoRef = useRef<HTMLVideoElement | null>(null);
    videoRef.current = video;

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
    }, [posts.data.length]);

    const index = posts.data.findIndex((post) => post.id === active);
    const current = index >= 0 ? posts.data[index] : undefined;

    const step = (by: number) => {
        const target = posts.data[index + by];
        if (target) slides.current.get(target.id)?.scrollIntoView({ behavior: 'smooth' });
    };

    const close = () => {
        if (window.history.length > 1) window.history.back();
        else router.visit(`/following${followingQuery(filters)}`);
    };
    const dragRight = useDragRightToClose(close);

    const save = (post: RedgifsPost) => {
        setSaving((value) => new Set(value).add(post.id));
        router.post(`/following/posts/${post.id}/save`, {}, { preserveScroll: true, preserveState: true });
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
            if (event.key === 'Escape') close();
            wake();
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    });

    if (posts.data.length === 0) {
        return (
            <div className="flex h-dvh flex-col items-center justify-center gap-4 bg-black px-8 text-center">
                <Head title="Following" />
                <p className="text-base text-mauve">Nothing to play here yet.</p>
                <button type="button" onClick={close} className="text-rose hover:underline">
                    Go back
                </button>
            </div>
        );
    }

    const saved = current && (current.media_item_id !== null || saving.has(current.id));

    return (
        <div className="bg-black" onPointerMove={wake} {...dragRight}>
            <Head title="Following" />

            <InfiniteScroll data="posts" onlyNext buffer={1600}>
                {posts.data.map((post, position) => (
                    <section
                        key={post.id}
                        data-id={post.id}
                        ref={(node) => {
                            if (node) slides.current.set(post.id, node);
                            else slides.current.delete(post.id);
                        }}
                        className="relative flex h-dvh snap-start snap-always items-center justify-center overflow-hidden"
                    >
                        <img
                            src={`/following/posts/${post.id}/thumbnail`}
                            alt=""
                            aria-hidden="true"
                            className="absolute inset-0 size-full scale-110 object-cover opacity-35 blur-2xl"
                        />
                        <ReelVideo
                            src={`/following/posts/${post.id}/video`}
                            poster={`/following/posts/${post.id}/thumbnail`}
                            active={post.id === active}
                            near={Math.abs(position - index) <= 1}
                            muted={muted}
                            onMuteBlocked={muteBlocked}
                            onActiveVideo={setVideo}
                            onTap={wake}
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
                </div>

                {current && (
                    <div className="pointer-events-auto absolute inset-x-0 bottom-0 flex flex-col gap-1 bg-gradient-to-t from-black/70 via-black/30 to-transparent px-5 pt-16 pb-[max(1rem,env(safe-area-inset-bottom))]">
                        <div className="flex items-end gap-3">
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-serif text-2xl text-rose italic">@{current.user_name}</p>
                                {current.description && (
                                    <p className="truncate text-sm text-blush/90">{current.description}</p>
                                )}
                                {current.tags.length > 0 && (
                                    <p className="truncate text-xs text-mauve">
                                        {current.tags.slice(0, 6).join(' · ')}
                                    </p>
                                )}
                            </div>
                            {canSave && (
                                <button
                                    type="button"
                                    onClick={() => current && !saved && save(current)}
                                    disabled={saved}
                                    aria-label={saved ? 'Saved to the library' : 'Save to the library'}
                                    className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10 disabled:text-rose"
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
                                        {saved ? (
                                            <path d="M5 12.5l4.5 4.5L19 7.5" />
                                        ) : (
                                            <path d="M12 4v11M7 10.5l5 5 5-5M5 20h14" />
                                        )}
                                    </svg>
                                </button>
                            )}
                            <a
                                href={`https://www.redgifs.com/watch/${current.redgifs_id}`}
                                target="_blank"
                                rel="noreferrer noopener"
                                aria-label="Open on RedGIFs"
                                className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10"
                            >
                                <svg
                                    width="20"
                                    height="20"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="1.6"
                                    aria-hidden="true"
                                >
                                    <path d="M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5" />
                                </svg>
                            </a>
                        </div>
                        <ReelControls video={video} muted={muted} onMute={() => setMuted((value) => !value)} />
                    </div>
                )}
            </div>
        </div>
    );
}
