import type { MediaKind } from '../types';

interface Preloadable {
    id: number;
    kind: MediaKind;
    size: number;
}

// Photos past this size are only fetched when someone is about to open them.
const ambientLimit = 12 * 1024 * 1024;
const parallel = 2;

const warmed = new Set<number>();
const waiting: Preloadable[] = [];
const wanted = new Set<number>();
let running = 0;

// Videos keep a few detached elements alive so their metadata stays loaded.
const videos: HTMLVideoElement[] = [];

interface NetworkInformation {
    saveData?: boolean;
    effectiveType?: string;
}

function constrained(): boolean {
    const connection = (navigator as Navigator & { connection?: NetworkInformation }).connection;

    return Boolean(connection?.saveData) || ['slow-2g', '2g', '3g'].includes(connection?.effectiveType ?? '');
}

function fetchItem(item: Preloadable, done: () => void) {
    warmed.add(item.id);
    const src = `/media/${item.id}/file`;

    if (item.kind === 'video') {
        const video = document.createElement('video');
        video.preload = 'metadata';
        video.muted = true;
        video.onloadedmetadata = video.onerror = done;
        video.src = src;
        videos.push(video);
        if (videos.length > 6) videos.shift()?.removeAttribute('src');

        return;
    }

    const image = new Image();
    image.decoding = 'async';
    image.onload = () => {
        image
            .decode()
            .catch(() => {})
            .finally(done);
    };
    image.onerror = done;
    image.src = src;
}

function pump() {
    while (running < parallel && waiting.length > 0) {
        const item = waiting.shift()!;
        if (warmed.has(item.id) || !wanted.has(item.id)) continue;
        running++;
        fetchItem(item, () => {
            running--;
            pump();
        });
    }
}

// Someone is about to open this item (hover, press, focus, or a step away in the viewer).
export function preloadNow(item: Preloadable) {
    if (warmed.has(item.id)) return;
    wanted.add(item.id);
    waiting.unshift(item);
    pump();
}

// The item is on screen: fetch its photo in the background, unless the connection is metered or slow.
export function preloadWhenIdle(item: Preloadable) {
    if (warmed.has(item.id) || item.kind !== 'photo' || item.size > ambientLimit || constrained()) return;
    wanted.add(item.id);
    waiting.push(item);
    pump();
}

// The item scrolled away before its turn came.
export function forgetPreload(id: number) {
    wanted.delete(id);
}
