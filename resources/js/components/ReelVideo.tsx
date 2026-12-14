import { useCallback, useEffect, useRef, useState } from 'react';

const doubleTapWindow = 280;

// A clip marked data-held was paused on purpose; anything else that stops the clip on screen
// gets it going again.

// ReelVideo is one clip in a reel. A tap plays or pauses it; a double tap is left to the reel
// (a like, say). It reports its element while it's the one on screen, for ReelControls.
export default function ReelVideo({
    src,
    poster,
    active,
    near,
    muted,
    onActiveVideo,
    onTap,
    onDoubleTap,
    onMuteBlocked,
}: {
    src: string;
    poster: string;
    active: boolean;
    near: boolean;
    muted: boolean;
    onActiveVideo: (video: HTMLVideoElement | null) => void;
    onTap?: () => void;
    onDoubleTap?: () => void;
    onMuteBlocked?: () => void;
}) {
    const video = useRef<HTMLVideoElement>(null);
    const [paused, setPaused] = useState(false);
    const [flash, setFlash] = useState<'play' | 'pause' | null>(null);
    const [progress, setProgress] = useState(0);
    const lastTap = useRef(0);
    const tapTimer = useRef(0);

    const start = useCallback(
        (element: HTMLVideoElement) => {
            element.play().catch((error: DOMException) => {
                // iOS refuses sound without a fresh tap, so carry on silently and let the reel show it.
                if (error.name === 'NotAllowedError' && !element.muted) {
                    element.muted = true;
                    onMuteBlocked?.();
                    element.play().catch(() => undefined);
                }
            });
        },
        [onMuteBlocked],
    );

    useEffect(() => {
        const element = video.current;
        if (!element) return;
        if (!active) {
            element.pause();
            return;
        }
        delete element.dataset.held;
        start(element);
        onActiveVideo(element);

        // iOS can drop a play() made mid-swipe, before the clip has data or while the page is
        // still settling, so keep nudging the clip on screen until it runs.
        const resume = () => {
            if (document.visibilityState !== 'visible') return;
            if (element.paused && !element.dataset.held && !element.ended) start(element);
        };
        const events = ['canplay', 'loadeddata'];
        events.forEach((name) => element.addEventListener(name, resume));
        window.addEventListener('scrollend', resume);
        const watchdog = window.setInterval(resume, 1000);

        return () => {
            events.forEach((name) => element.removeEventListener(name, resume));
            window.removeEventListener('scrollend', resume);
            window.clearInterval(watchdog);
        };
    }, [active, near, onActiveVideo, start]);

    // iOS only has room for a few live players. Letting go of the source when a clip leaves the
    // reel frees its decoder, otherwise later clips stop starting after a couple of swipes.
    useEffect(() => {
        if (!near) return;
        const element = video.current;
        if (element && !element.getAttribute('src')) element.src = src;

        return () => {
            if (!element) return;
            element.pause();
            element.removeAttribute('src');
            element.load();
        };
    }, [near, src]);

    const toggle = () => {
        const element = video.current;
        if (!element) return;
        if (element.paused) {
            delete element.dataset.held;
            start(element);
            setFlash('play');
        } else {
            element.dataset.held = '1';
            element.pause();
            setFlash('pause');
        }
        window.setTimeout(() => setFlash(null), 500);
        onTap?.();
    };

    const tap = () => {
        if (!onDoubleTap) return toggle();
        const now = Date.now();
        if (now - lastTap.current < doubleTapWindow) {
            window.clearTimeout(tapTimer.current);
            lastTap.current = 0;
            onDoubleTap();
            return;
        }
        lastTap.current = now;
        tapTimer.current = window.setTimeout(toggle, doubleTapWindow);
    };

    if (!near) {
        return <img src={poster} alt="" loading="lazy" className="relative max-h-full max-w-full object-contain" />;
    }

    return (
        <div className="absolute inset-0 flex items-center justify-center" onClick={tap}>
            <video
                ref={video}
                src={src}
                poster={poster}
                muted={muted}
                loop
                playsInline
                preload={active ? 'auto' : 'metadata'}
                onPlay={() => setPaused(false)}
                onPause={() => setPaused(true)}
                onTimeUpdate={(event) => {
                    const element = event.currentTarget;
                    setProgress(element.duration ? element.currentTime / element.duration : 0);
                }}
                className="relative max-h-full max-w-full"
            />
            <span
                aria-hidden="true"
                className={`pointer-events-none absolute flex size-20 items-center justify-center rounded-full bg-black/40 text-blush backdrop-blur transition-all duration-300 ${
                    flash || (paused && active) ? 'scale-100 opacity-100' : 'scale-75 opacity-0'
                }`}
            >
                <PlayPauseIcon playing={flash ? flash === 'play' : !paused} size={34} />
            </span>
            <span className="absolute inset-x-0 bottom-0 h-0.5 bg-white/10" aria-hidden="true">
                <span className="block h-full satin-rose" style={{ width: `${progress * 100}%` }} />
            </span>
        </div>
    );
}

export function PlayPauseIcon({ playing, size = 20 }: { playing: boolean; size?: number }) {
    return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            {playing ? <path d="M7 5h3.5v14H7zM13.5 5H17v14h-3.5z" /> : <path d="M8 5.5v13l10.5-6.5z" />}
        </svg>
    );
}

function clock(seconds: number) {
    if (!Number.isFinite(seconds)) return '0:00';
    const whole = Math.floor(seconds);

    return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, '0')}`;
}

// ReelControls sits in the reel's bottom bar: play or pause, a scrubber you can drag with a
// thumb, the time, and sound. It drives whichever clip is on screen.
export function ReelControls({
    video,
    muted,
    onMute,
}: {
    video: HTMLVideoElement | null;
    muted: boolean;
    onMute: () => void;
}) {
    const [, rerender] = useState(0);
    const [dragging, setDragging] = useState(false);
    const track = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!video) return;
        const update = () => rerender((value) => value + 1);
        const events = ['timeupdate', 'play', 'pause', 'durationchange', 'loadedmetadata'];
        events.forEach((name) => video.addEventListener(name, update));

        return () => events.forEach((name) => video.removeEventListener(name, update));
    }, [video]);

    if (!video) return null;

    const duration = video.duration || 0;
    const fraction = duration ? video.currentTime / duration : 0;

    const seek = (clientX: number) => {
        const bounds = track.current?.getBoundingClientRect();
        if (!bounds || !duration) return;
        const at = Math.min(1, Math.max(0, (clientX - bounds.left) / bounds.width));
        video.currentTime = at * duration;
        rerender((value) => value + 1);
    };

    const stop = (event: React.SyntheticEvent) => event.stopPropagation();

    return (
        <div className="flex items-center gap-2" onClick={stop} onTouchStart={stop} onTouchEnd={stop}>
            <button
                type="button"
                onClick={() => {
                    if (video.paused) {
                        delete video.dataset.held;
                        video.play().catch(() => undefined);
                    } else {
                        video.dataset.held = '1';
                        video.pause();
                    }
                }}
                aria-label={video.paused ? 'Play' : 'Pause'}
                className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10"
            >
                <PlayPauseIcon playing={!video.paused} />
            </button>
            <span className="w-10 shrink-0 text-right text-xs text-blush/80 tabular-nums">
                {clock(video.currentTime)}
            </span>
            <div
                ref={track}
                role="slider"
                tabIndex={0}
                aria-label="Position"
                aria-valuemin={0}
                aria-valuemax={Math.round(duration)}
                aria-valuenow={Math.round(video.currentTime)}
                aria-valuetext={`${clock(video.currentTime)} of ${clock(duration)}`}
                onKeyDown={(event) => {
                    if (event.key === 'ArrowLeft') video.currentTime = Math.max(0, video.currentTime - 5);
                    if (event.key === 'ArrowRight') video.currentTime = Math.min(duration, video.currentTime + 5);
                    event.stopPropagation();
                }}
                onPointerDown={(event) => {
                    event.currentTarget.setPointerCapture(event.pointerId);
                    setDragging(true);
                    seek(event.clientX);
                }}
                onPointerMove={(event) => dragging && seek(event.clientX)}
                onPointerUp={() => setDragging(false)}
                onPointerCancel={() => setDragging(false)}
                className="relative flex h-11 min-w-0 flex-1 touch-none items-center"
            >
                <span
                    className={`relative w-full rounded-full bg-white/20 transition-all ${dragging ? 'h-1.5' : 'h-1'}`}
                >
                    <span
                        className="absolute inset-y-0 left-0 rounded-full satin-rose"
                        style={{ width: `${fraction * 100}%` }}
                    />
                </span>
                <span
                    aria-hidden="true"
                    className={`absolute top-1/2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-blush shadow transition-all ${dragging ? 'size-5' : 'size-3.5'}`}
                    style={{ left: `${fraction * 100}%` }}
                />
            </div>
            <span className="w-10 shrink-0 text-xs text-blush/60 tabular-nums">{clock(duration)}</span>
            <button
                type="button"
                onClick={onMute}
                aria-label={muted ? 'Turn sound on' : 'Mute'}
                className="flex size-11 shrink-0 items-center justify-center rounded-full text-blush/90 hover:bg-white/10"
            >
                <svg
                    width="20"
                    height="20"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.7"
                    aria-hidden="true"
                >
                    <path d="M4 9.5h3.5L12 6v12l-4.5-3.5H4z" />
                    {muted ? (
                        <path d="M16 9.5l5 5M21 9.5l-5 5" />
                    ) : (
                        <path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a7.5 7.5 0 0 1 0 11" />
                    )}
                </svg>
            </button>
        </div>
    );
}
