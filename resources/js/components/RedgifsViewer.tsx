import { Link, router } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { openOverlay } from '../lib/history';
import { useDragRightToClose } from '../lib/useViewerGestures';
import ReelVideo, { ReelControls } from './ReelVideo';
import type { DiscoveredGif, RedgifsFollow } from '../types';

export function redgifsImage(src: string) {
    return src ? `/following/discover/images?src=${encodeURIComponent(src)}` : '';
}

export function isFollowing(follows: RedgifsFollow[], kind: RedgifsFollow['kind'], name: string) {
    return follows.find((follow) => follow.kind === kind && follow.name.toLowerCase() === name.toLowerCase());
}

export function toggleFollow(follows: RedgifsFollow[], kind: RedgifsFollow['kind'], name: string) {
    const existing = isFollowing(follows, kind, name);
    const options = { preserveScroll: true, preserveState: true, only: ['follows'] };
    if (existing) router.delete(`/following/follows/${existing.id}`, options);
    else router.post('/following/follows', { kind, name }, options);
}

const iconButton = 'flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10';

// RedgifsViewer plays posts found in Discover full screen, one per swipe, in Velvet's own player.
export default function RedgifsViewer({
    gifs,
    start,
    follows,
    canSave,
    onClose,
}: {
    gifs: DiscoveredGif[];
    start: number;
    follows: RedgifsFollow[];
    canSave: boolean;
    onClose: () => void;
}) {
    const [active, setActive] = useState(start);
    const [muted, setMuted] = useState(true);
    const muteBlocked = useCallback(() => setMuted(true), []);
    const [saved, setSaved] = useState<Set<string>>(() => new Set());
    const [video, setVideo] = useState<HTMLVideoElement | null>(null);
    const scroller = useRef<HTMLDivElement>(null);
    const slides = useRef<(HTMLElement | null)[]>([]);
    const closeRef = useRef(onClose);
    useEffect(() => {
        // The viewer is its own history entry, so a back swipe closes it and leaves the page where it was.
        closeRef.current = openOverlay(onClose);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);
    const close = () => closeRef.current();
    const dragRight = useDragRightToClose(close);

    useEffect(() => {
        slides.current[start]?.scrollIntoView();
        document.body.style.overflow = 'hidden';

        return () => {
            document.body.style.overflow = '';
        };
    }, [start]);

    useEffect(() => {
        const observer = new IntersectionObserver(
            (entries) => {
                for (const entry of entries) {
                    if (entry.isIntersecting) setActive(Number((entry.target as HTMLElement).dataset.index));
                }
            },
            { root: scroller.current, threshold: 0.6 },
        );
        slides.current.forEach((slide) => slide && observer.observe(slide));

        return () => observer.disconnect();
    }, [gifs.length]);

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') close();
            if (event.key === 'm') setMuted((value) => !value);
            if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
                event.preventDefault();
                slides.current[active + (event.key === 'ArrowDown' ? 1 : -1)]?.scrollIntoView({ behavior: 'smooth' });
            }
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    });

    const current = gifs[active];
    const save = (gif: DiscoveredGif) => {
        setSaved((value) => new Set(value).add(gif.id));
        router.post(`/following/discover/gifs/${gif.id}/save`, {}, { preserveScroll: true, preserveState: true });
    };
    const followed = current && isFollowing(follows, 'creator', current.user_name);

    return (
        <div className="fixed inset-0 z-50 bg-black" {...dragRight}>
            <div
                ref={scroller}
                className="h-dvh snap-y snap-mandatory overflow-y-auto overscroll-contain [scrollbar-width:none]"
            >
                {gifs.map((gif, index) => (
                    <section
                        key={gif.id}
                        data-index={index}
                        ref={(node) => {
                            slides.current[index] = node;
                        }}
                        className="relative flex h-dvh snap-start snap-always items-center justify-center overflow-hidden"
                    >
                        <img
                            src={redgifsImage(gif.image)}
                            alt=""
                            aria-hidden="true"
                            className="absolute inset-0 size-full scale-110 object-cover opacity-35 blur-2xl"
                        />
                        <ReelVideo
                            src={`/following/discover/gifs/${gif.id}/video`}
                            poster={redgifsImage(gif.image)}
                            active={index === active}
                            near={Math.abs(index - active) <= 1}
                            muted={muted}
                            onMuteBlocked={muteBlocked}
                            onActiveVideo={setVideo}
                        />
                    </section>
                ))}
            </div>

            <div className="absolute inset-x-0 top-0 flex items-center bg-gradient-to-b from-black/60 to-transparent px-4 pt-[calc(env(safe-area-inset-top)+0.75rem)] pb-10">
                <button type="button" onClick={close} aria-label="Close" className={iconButton}>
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
                <div className="absolute inset-x-0 bottom-0 flex flex-col gap-1 bg-gradient-to-t from-black/70 via-black/30 to-transparent px-5 pt-16 pb-[max(1rem,env(safe-area-inset-bottom))]">
                    <div className="flex items-end gap-2">
                        <div className="min-w-0 flex-1">
                            <div className="flex items-center gap-3">
                                <Link
                                    href={`/following/discover/creator/${encodeURIComponent(current.user_name)}`}
                                    className="truncate font-serif text-2xl text-rose italic"
                                >
                                    @{current.user_name}
                                </Link>
                                <button
                                    type="button"
                                    onClick={() => toggleFollow(follows, 'creator', current.user_name)}
                                    className={`min-h-8 shrink-0 rounded-full px-3 text-xs font-semibold ${followed ? 'border border-plum-700 text-mauve' : 'satin-rose text-night'}`}
                                >
                                    {followed ? 'Following' : 'Follow'}
                                </button>
                            </div>
                            {current.description && (
                                <p className="truncate text-sm text-blush/90">{current.description}</p>
                            )}
                            {current.tags.length > 0 && (
                                <p className="truncate text-xs text-mauve">{current.tags.slice(0, 6).join(' · ')}</p>
                            )}
                        </div>
                        {canSave && (
                            <button
                                type="button"
                                onClick={() => !saved.has(current.id) && save(current)}
                                disabled={saved.has(current.id)}
                                aria-label={saved.has(current.id) ? 'Saving to the library' : 'Save to the library'}
                                className={`${iconButton} disabled:text-rose`}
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
                                    {saved.has(current.id) ? (
                                        <path d="M5 12.5l4.5 4.5L19 7.5" />
                                    ) : (
                                        <path d="M12 4v11M7 10.5l5 5 5-5M5 20h14" />
                                    )}
                                </svg>
                            </button>
                        )}
                        <a
                            href={`https://www.redgifs.com/watch/${current.id}`}
                            target="_blank"
                            rel="noreferrer noopener"
                            aria-label="Open on RedGIFs"
                            className={iconButton}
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
    );
}

// GifGrid shows posts as tall tiles; tapping one opens the viewer there.
export function GifGrid({ gifs, onOpen }: { gifs: DiscoveredGif[]; onOpen: (index: number) => void }) {
    return (
        <div className="grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6">
            {gifs.map((gif, index) => (
                <button
                    key={gif.id}
                    type="button"
                    onClick={() => onOpen(index)}
                    className="group relative block aspect-[9/16] overflow-hidden rounded-2xl bg-plum-900 text-left"
                >
                    <img
                        src={redgifsImage(gif.image)}
                        alt={gif.description || `@${gif.user_name}`}
                        loading="lazy"
                        onError={(event) => (event.currentTarget.style.visibility = 'hidden')}
                        className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                    />
                    <span className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-1 bg-gradient-to-t from-night/80 to-transparent px-2 pt-8 pb-2">
                        <span className="truncate font-serif text-sm text-rose italic">@{gif.user_name}</span>
                    </span>
                </button>
            ))}
        </div>
    );
}
