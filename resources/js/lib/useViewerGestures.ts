import { type CSSProperties, type PointerEvent, useEffect, useRef, useState } from 'react';

interface Options {
    // Photos zoom; videos keep their own controls and only swipe and pull.
    zoomable: boolean;
    onPrevious: () => void;
    onNext: () => void;
    onClose: () => void;
    // Changing the key (the item on screen) resets the zoom.
    resetKey: unknown;
}

interface Point {
    x: number;
    y: number;
}

const maxScale = 4;
const doubleTapScale = 2.5;
const swipeDistance = 60;
const closeDistance = 110;
// Touches that start on a video's bottom strip belong to its scrubber, not to the viewer.
const scrubberHeight = 64;

const distance = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y);

// useViewerGestures gives a full-screen viewer the gestures of the iOS Photos app: double tap or
// pinch to zoom, drag to pan while zoomed, swipe sideways to step, and pull down to close.
export function useViewerGestures({ zoomable, onPrevious, onNext, onClose, resetKey }: Options) {
    const [scale, setScale] = useState(1);
    const [offset, setOffset] = useState<Point>({ x: 0, y: 0 });
    const [pull, setPull] = useState(0);
    const [settling, setSettling] = useState(false);
    const pointers = useRef(new Map<number, Point>());
    const start = useRef<{ point: Point; at: number; offset: Point; ignored: boolean } | null>(null);
    const pinch = useRef<{ distance: number; scale: number } | null>(null);
    const lastTap = useRef<{ point: Point; at: number } | null>(null);

    useEffect(() => {
        setScale(1);
        setOffset({ x: 0, y: 0 });
        setPull(0);
    }, [resetKey]);

    const clampOffset = (next: Point, atScale: number, box: DOMRect) => {
        const maxX = ((atScale - 1) * box.width) / 2;
        const maxY = ((atScale - 1) * box.height) / 2;

        return { x: Math.max(-maxX, Math.min(maxX, next.x)), y: Math.max(-maxY, Math.min(maxY, next.y)) };
    };

    const zoomAt = (point: Point, box: DOMRect) => {
        setSettling(true);
        if (scale > 1) {
            setScale(1);
            setOffset({ x: 0, y: 0 });
            return;
        }
        const center = { x: box.left + box.width / 2, y: box.top + box.height / 2 };
        setScale(doubleTapScale);
        setOffset(
            clampOffset(
                { x: -(doubleTapScale - 1) * (point.x - center.x), y: -(doubleTapScale - 1) * (point.y - center.y) },
                doubleTapScale,
                box,
            ),
        );
    };

    const onPointerDown = (event: PointerEvent<HTMLElement>) => {
        if (event.pointerType === 'mouse') return;
        const point = { x: event.clientX, y: event.clientY };
        pointers.current.set(event.pointerId, point);
        setSettling(false);
        if (pointers.current.size === 1) {
            const target = event.target as HTMLElement;
            const onScrubber =
                target instanceof HTMLVideoElement &&
                event.clientY > target.getBoundingClientRect().bottom - scrubberHeight;
            start.current = { point, at: Date.now(), offset, ignored: onScrubber };
        }
        if (pointers.current.size === 2 && zoomable) {
            const [a, b] = [...pointers.current.values()];
            pinch.current = { distance: distance(a, b), scale };
            setPull(0);
        }
    };

    const onPointerMove = (event: PointerEvent<HTMLElement>) => {
        if (!pointers.current.has(event.pointerId)) return;
        const point = { x: event.clientX, y: event.clientY };
        pointers.current.set(event.pointerId, point);
        const box = event.currentTarget.getBoundingClientRect();

        if (pinch.current && pointers.current.size === 2) {
            const [a, b] = [...pointers.current.values()];
            const next = Math.max(
                1,
                Math.min(maxScale, (pinch.current.scale * distance(a, b)) / pinch.current.distance),
            );
            setScale(next);
            setOffset((current) => clampOffset(current, next, box));
            return;
        }
        const begun = start.current;
        if (!begun || begun.ignored || pointers.current.size !== 1) return;
        const dx = point.x - begun.point.x;
        const dy = point.y - begun.point.y;
        if (scale > 1) {
            setOffset(clampOffset({ x: begun.offset.x + dx, y: begun.offset.y + dy }, scale, box));
        } else if (dy > 0 && dy > Math.abs(dx)) {
            setPull(dy);
        }
    };

    const onPointerUp = (event: PointerEvent<HTMLElement>) => {
        if (!pointers.current.has(event.pointerId)) return;
        const point = { x: event.clientX, y: event.clientY };
        pointers.current.delete(event.pointerId);
        if (pinch.current) {
            if (pointers.current.size === 0) pinch.current = null;
            if (scale <= 1.02) {
                setSettling(true);
                setScale(1);
                setOffset({ x: 0, y: 0 });
            }
            start.current = null;
            return;
        }
        const begun = start.current;
        start.current = null;
        if (!begun || begun.ignored || event.type === 'pointercancel') {
            setPull(0);
            return;
        }

        const dx = point.x - begun.point.x;
        const dy = point.y - begun.point.y;
        const tapped = Math.abs(dx) < 10 && Math.abs(dy) < 10 && Date.now() - begun.at < 300;
        setSettling(true);

        if (tapped) {
            const previousTap = lastTap.current;
            if (
                zoomable &&
                previousTap &&
                Date.now() - previousTap.at < 300 &&
                distance(previousTap.point, point) < 40
            ) {
                lastTap.current = null;
                zoomAt(point, event.currentTarget.getBoundingClientRect());
            } else {
                lastTap.current = { point, at: Date.now() };
            }
            return;
        }
        if (scale > 1) return;
        if (pull > closeDistance) {
            onClose();
            return;
        }
        setPull(0);
        if (Math.abs(dx) >= swipeDistance && Math.abs(dx) > Math.abs(dy) * 1.5) {
            if (dx < 0) onNext();
            else onPrevious();
        }
    };

    const content: CSSProperties = {
        transform: pull
            ? `translateY(${pull}px) scale(${Math.max(0.8, 1 - pull / 1200)})`
            : `translate(${offset.x}px, ${offset.y}px) scale(${scale})`,
        transition: settling ? 'transform 220ms ease-out' : 'none',
    };

    return {
        handlers: { onPointerDown, onPointerMove, onPointerUp, onPointerCancel: onPointerUp },
        content,
        // The backdrop fades as the viewer is pulled away, so it reads as closing.
        backdropOpacity: Math.max(0.2, 1 - pull / 400),
        zoomed: scale > 1,
    };
}

// useDragRightToClose lets a full-screen reel close with a drag to the right, as iOS players do.
export function useDragRightToClose(onClose: () => void) {
    const start = useRef<Point | null>(null);

    return {
        onTouchStart: (event: React.TouchEvent) => {
            const touch = event.touches[0];
            start.current = event.touches.length === 1 ? { x: touch.clientX, y: touch.clientY } : null;
        },
        onTouchEnd: (event: React.TouchEvent) => {
            const begun = start.current;
            start.current = null;
            if (!begun) return;
            const touch = event.changedTouches[0];
            const dx = touch.clientX - begun.x;
            const dy = touch.clientY - begun.y;
            if (dx > 90 && dx > Math.abs(dy) * 1.5) onClose();
        },
    };
}
