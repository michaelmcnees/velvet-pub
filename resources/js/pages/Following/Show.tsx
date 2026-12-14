import { Head, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { useViewerGestures } from '../../lib/useViewerGestures';
import type { RedgifsPost } from '../../types';
import { duration } from './Index';

interface Props {
    post: RedgifsPost;
    previous: number | null;
    next: number | null;
    following: boolean;
    canSave: boolean;
}

const icon = 'flex size-11 shrink-0 items-center justify-center rounded-full text-blush hover:bg-white/10';

// Show plays one RedGIFs post the way the library plays a file: in Velvet's own player, with a
// swipe or an arrow to the posts either side of it in the feed.
export default function FollowingShow({ post, previous, next, following, canSave }: Props) {
    const [detailsOpen, setDetailsOpen] = useState(false);
    const [saved, setSaved] = useState(post.media_item_id !== null);
    useEffect(() => setSaved(post.media_item_id !== null), [post.id, post.media_item_id]);

    useEffect(() => {
        for (const near of [previous, next]) {
            if (near !== null) {
                router.prefetch(
                    `/following/posts/${near}${window.location.search}`,
                    { method: 'get' },
                    { cacheFor: '1m' },
                );
            }
        }
    }, [previous, next]);

    const go = (id: number | null) => {
        if (id !== null) {
            router.visit(`/following/posts/${id}${window.location.search}`, { replace: true, preserveState: true });
        }
    };

    const close = () => {
        if (window.history.length > 1) window.history.back();
        else router.visit(`/following${window.location.search}`);
    };

    const quietly = { preserveScroll: true, preserveState: true };
    const save = () => {
        setSaved(true);
        router.post(`/following/posts/${post.id}/save`, {}, quietly);
    };
    const follow = () =>
        router.post(
            '/following/follows',
            { kind: 'creator', name: post.user_name },
            { ...quietly, only: ['following'] },
        );

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'ArrowLeft') go(previous);
            if (event.key === 'ArrowRight') go(next);
            if (event.key === 'Escape') close();
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    });

    // Posts start playing as they open, like the RedGIFs player did. With sound if the browser
    // allows it, otherwise muted, which every browser allows; the controls unmute.
    const video = useRef<HTMLVideoElement>(null);
    useEffect(() => {
        const element = video.current;
        if (!element) return;
        element.muted = false;
        element.play().catch(() => {
            element.muted = true;
            element.play().catch(() => undefined);
        });
    }, [post.id]);

    const gestures = useViewerGestures({
        zoomable: false,
        onPrevious: () => go(previous),
        onNext: () => go(next),
        onClose: close,
        resetKey: post.id,
    });

    const facts = [
        new Date(post.posted_at).toLocaleDateString(undefined, { dateStyle: 'medium' }),
        `${post.width} × ${post.height}`,
        duration(post.duration_ms),
        post.has_audio ? 'Sound' : 'No sound',
    ].filter(Boolean);

    return (
        <div
            className="fixed inset-0 flex flex-col"
            style={{ backgroundColor: `rgb(0 0 0 / ${gestures.backdropOpacity})` }}
        >
            <Head title={`@${post.user_name}`} />

            <header className="absolute inset-x-0 top-0 z-10 flex items-center gap-3 bg-gradient-to-b from-black/70 to-transparent px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-8">
                <button type="button" onClick={close} aria-label="Back to Following" className={icon}>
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
                <h1 className="min-w-0 flex-1 truncate font-serif text-xl text-blush italic">@{post.user_name}</h1>
            </header>

            <div
                className="flex min-h-0 flex-1 touch-none items-center justify-center overflow-hidden"
                {...gestures.handlers}
            >
                <video
                    key={post.id}
                    ref={video}
                    src={`/following/posts/${post.id}/video`}
                    poster={`/following/posts/${post.id}/thumbnail`}
                    controls
                    loop
                    playsInline
                    preload="auto"
                    className="max-h-full max-w-full"
                    style={gestures.content}
                />
            </div>

            {detailsOpen && (
                <section
                    aria-label="Details"
                    className="absolute inset-x-4 bottom-[max(6rem,calc(env(safe-area-inset-bottom)+5rem))] mx-auto flex max-w-md flex-col gap-2 velvet-surface rounded-2xl px-5 py-4 text-sm text-mauve"
                >
                    <p className="flex items-center justify-between gap-3">
                        <span className="truncate font-serif text-lg text-rose italic">@{post.user_name}</span>
                        {following ? (
                            <span className="shrink-0 text-xs text-mauve-dim">Following</span>
                        ) : (
                            <button
                                type="button"
                                onClick={follow}
                                className="min-h-9 shrink-0 satin-rose rounded-full px-4 text-sm font-semibold text-night"
                            >
                                Follow
                            </button>
                        )}
                    </p>
                    {post.description && <p className="leading-relaxed text-blush">{post.description}</p>}
                    <p>{facts.join(' · ')}</p>
                    {post.tags.length > 0 && (
                        <ul className="flex flex-wrap gap-1.5 pt-1">
                            {post.tags.map((tag) => (
                                <li key={tag} className="rounded-full border border-plum-700 px-2.5 py-0.5 text-xs">
                                    {tag}
                                </li>
                            ))}
                        </ul>
                    )}
                    <a
                        href={`https://www.redgifs.com/watch/${post.redgifs_id}`}
                        target="_blank"
                        rel="noreferrer noopener"
                        className="self-start pt-1 text-rose hover:underline"
                    >
                        Open on RedGIFs
                    </a>
                </section>
            )}

            <nav
                aria-label="Viewer"
                className="absolute inset-x-0 bottom-0 z-10 flex items-center justify-between gap-2 bg-gradient-to-t from-black/70 to-transparent px-4 pt-8 pb-[max(1rem,env(safe-area-inset-bottom))]"
            >
                <StepButton label="Newer" id={previous} path="M15 5l-7 7 7 7" onStep={go} />
                <div className="mx-auto flex items-center gap-6">
                    {canSave && (
                        <button
                            type="button"
                            onClick={save}
                            disabled={saved}
                            aria-label={saved ? 'Saved to the library' : 'Save to the library'}
                            className={`${icon} disabled:text-rose disabled:hover:bg-transparent`}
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
                                {saved ? (
                                    <path d="M5 12.5l4.5 4.5L19 7.5" />
                                ) : (
                                    <path d="M12 4v11M7 10.5l5 5 5-5M5 20h14" />
                                )}
                            </svg>
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={() => setDetailsOpen((open) => !open)}
                        aria-expanded={detailsOpen}
                        aria-label="Details"
                        className={`${icon} aria-expanded:text-rose`}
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
                <StepButton label="Older" id={next} path="M9 5l7 7-7 7" onStep={go} />
            </nav>
        </div>
    );
}

function StepButton({
    label,
    id,
    path,
    onStep,
}: {
    label: string;
    id: number | null;
    path: string;
    onStep: (id: number | null) => void;
}) {
    return (
        <button
            type="button"
            aria-label={label}
            disabled={id === null}
            onClick={() => onStep(id)}
            className="hidden size-12 items-center justify-center rounded-full bg-night/70 text-blush backdrop-blur hover:text-rose disabled:invisible sm:flex"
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
                <path d={path} />
            </svg>
        </button>
    );
}
