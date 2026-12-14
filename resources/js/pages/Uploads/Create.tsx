import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import { formatSize } from '../../lib/format';
import type { Library } from '../../types';

type Status = 'waiting' | 'uploading' | 'done' | 'failed';

interface QueuedFile {
    key: string;
    file: File;
    status: Status;
    progress: number;
    error?: string;
}

function xsrfToken(): string {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

class DroppedError extends Error {}

interface Started {
    id: number;
    chunk_size: number;
}

function request<T>(url: string, body: FormData | object, onProgress?: (loaded: number) => void): Promise<T> {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open('POST', url);
        xhr.setRequestHeader('Accept', 'application/json');
        xhr.setRequestHeader('X-XSRF-TOKEN', xsrfToken());
        if (!(body instanceof FormData)) xhr.setRequestHeader('Content-Type', 'application/json');
        if (onProgress) xhr.upload.onprogress = (event) => onProgress(event.loaded);
        xhr.onload = () => {
            let json: Record<string, unknown> = {};
            try {
                json = JSON.parse(xhr.responseText);
            } catch {
                // Keep the generic message when the response isn't JSON.
            }
            // 409 means the server already has more of the file; its answer says where to carry on.
            if ((xhr.status >= 200 && xhr.status < 300) || xhr.status === 409) {
                resolve(json as T);
                return;
            }
            if (xhr.status === 0 || xhr.status === 502 || xhr.status === 503 || xhr.status === 504) {
                reject(new DroppedError('The server stopped answering.'));
                return;
            }
            const errors = json.errors as Record<string, string[]> | undefined;
            const message =
                errors?.file?.[0] ??
                errors?.library_id?.[0] ??
                errors?.size?.[0] ??
                (xhr.status === 419 ? 'Your session expired. Reload the page.' : 'Upload failed.');
            reject(new Error(message));
        };
        xhr.onerror = () => reject(new DroppedError('The connection dropped.'));
        xhr.send(body instanceof FormData ? body : JSON.stringify(body));
    });
}

// Waits longer after each dropped request, and gives up after a handful in a row.
async function withRetries<T>(attempt: () => Promise<T>): Promise<T> {
    for (let tries = 1; ; tries++) {
        try {
            return await attempt();
        } catch (error) {
            if (!(error instanceof DroppedError) || tries >= 6) throw error;
            await new Promise((resolve) => setTimeout(resolve, Math.min(tries * 2000, 10000)));
        }
    }
}

// Files go up in small pieces, so no request outlasts a proxy's timeout and a dropped
// connection only costs the piece in flight. The started upload is remembered so Retry
// carries on where it stopped.
async function send(
    file: File,
    libraryId: number,
    started: Map<File, Started>,
    onProgress: (fraction: number) => void,
): Promise<void> {
    let upload = started.get(file);
    if (!upload) {
        upload = await withRetries(() =>
            request<Started>('/uploads/pending', { library_id: libraryId, name: file.name, size: file.size }),
        );
        started.set(file, upload);
    }
    const { id, chunk_size: chunkSize } = upload;
    let offset = 0;
    for (;;) {
        const start = offset;
        const result = await withRetries(() => {
            const body = new FormData();
            body.append('offset', String(start));
            // A sliced copy also works around an iOS Safari bug that sends picked files with an empty body.
            body.append('chunk', file.slice(start, start + chunkSize, file.type), 'chunk');
            return request<{ received: number; id?: number }>(`/uploads/pending/${id}/chunks`, body, (loaded) =>
                onProgress(Math.min(1, (start + loaded) / file.size)),
            );
        });
        offset = result.received;
        onProgress(offset / file.size);
        if (result.id) {
            started.delete(file);
            return;
        }
    }
}

// Naming the original formats lets iOS hand over photos and videos as they are. With only
// image/* and video/*, it converts every picked item first, and a multi-item pick can sit at
// "Preparing" with the checkmark doing nothing.
const libraryAccept = 'image/*,video/*,.heic,.mov,.mp4,.m4v';

// Safari stops uploads when the screen locks, so keep it awake while files are going up.
function useWakeLock(active: boolean) {
    useEffect(() => {
        if (!active || !('wakeLock' in navigator)) return;
        let lock: WakeLockSentinel | null = null;
        let released = false;
        const acquire = () => {
            if (document.visibilityState !== 'visible') return;
            navigator.wakeLock
                .request('screen')
                .then((sentinel) => {
                    if (released) void sentinel.release();
                    else lock = sentinel;
                })
                .catch(() => {});
        };
        acquire();
        document.addEventListener('visibilitychange', acquire);
        return () => {
            released = true;
            document.removeEventListener('visibilitychange', acquire);
            void lock?.release();
        };
    }, [active]);
}

function useLeaveWarning(active: boolean) {
    useEffect(() => {
        if (!active) return;
        const warn = (event: BeforeUnloadEvent) => event.preventDefault();
        window.addEventListener('beforeunload', warn);
        return () => window.removeEventListener('beforeunload', warn);
    }, [active]);
}

const statusLabel: Record<Status, string> = {
    waiting: 'Waiting',
    uploading: 'Uploading',
    done: 'Added',
    failed: 'Failed',
};

export default function CreateUpload({ libraries }: { libraries: Library[] }) {
    const { permissions } = usePage().props.auth;
    const [libraryId, setLibraryId] = useState<number | null>(libraries[0]?.id ?? null);
    const [queue, setQueue] = useState<QueuedFile[]>([]);
    const running = useRef(false);
    const pending = useRef<QueuedFile[]>([]);
    const started = useRef(new Map<File, Started>());

    const update = (key: string, changes: Partial<QueuedFile>) =>
        setQueue((items) => items.map((item) => (item.key === key ? { ...item, ...changes } : item)));

    const run = async (library: number) => {
        if (running.current) return;
        running.current = true;
        while (pending.current.length > 0) {
            const next = pending.current.shift()!;
            update(next.key, { status: 'uploading', progress: 0 });
            try {
                await send(next.file, library, started.current, (progress) => update(next.key, { progress }));
                update(next.key, { status: 'done', progress: 1 });
            } catch (error) {
                const message = (error as Error).message;
                update(next.key, {
                    status: 'failed',
                    error: error instanceof DroppedError ? `${message} Tap Retry to try again.` : message,
                });
            }
        }
        running.current = false;
    };

    const add = (files: FileList | null) => {
        if (!files || libraryId === null) return;
        const added = Array.from(files).map((file) => ({
            key: `${file.name}-${file.size}-${file.lastModified}-${Math.random()}`,
            file,
            status: 'waiting' as Status,
            progress: 0,
        }));
        pending.current.push(...added);
        setQueue((items) => [...added, ...items]);
        void run(libraryId);
    };

    const retry = () => {
        if (libraryId === null) return;
        const failed = queue.filter((item) => item.status === 'failed');
        failed.forEach((item) => update(item.key, { status: 'waiting', progress: 0, error: undefined }));
        pending.current.push(...failed);
        void run(libraryId);
    };

    const finished = queue.filter((item) => item.status === 'done').length;
    const failedCount = queue.filter((item) => item.status === 'failed').length;
    const busy = queue.some((item) => item.status === 'waiting' || item.status === 'uploading');
    useWakeLock(busy);
    useLeaveWarning(busy);

    if (libraries.length === 0) {
        return (
            <AppLayout title="Upload">
                <Head title="Upload" />
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    Uploads go into a library, and there isn't one yet.{' '}
                    {permissions.libraries.manage ? (
                        <Link href="/libraries/create" className="text-rose underline">
                            Add a library
                        </Link>
                    ) : (
                        'Ask an admin to add one.'
                    )}
                </p>
            </AppLayout>
        );
    }

    return (
        <AppLayout title="Upload">
            <Head title="Upload" />

            <fieldset className="flex flex-col gap-2">
                <legend className="mb-2 text-sm font-medium text-mauve">Add to</legend>
                <div scroll-region="" className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-1">
                    {libraries.map((library) => (
                        <label
                            key={library.id}
                            className="flex min-h-11 shrink-0 cursor-pointer items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve has-checked:border-transparent has-checked:satin-rose has-checked:text-night"
                        >
                            <input
                                type="radio"
                                name="library"
                                value={library.id}
                                checked={libraryId === library.id}
                                onChange={() => setLibraryId(library.id)}
                                className="sr-only"
                            />
                            {library.name}
                            {library.kind === 'homemade' && (
                                <span className="ml-1.5 text-xs opacity-80">· homemade</span>
                            )}
                        </label>
                    ))}
                </div>
            </fieldset>

            <div className="grid grid-cols-2 gap-3">
                <label className="flex aspect-[4/3] cursor-pointer flex-col items-center justify-center gap-2 velvet-surface rounded-3xl border border-plum-700 text-center text-sm font-medium text-blush hover:border-rose">
                    <svg
                        width="30"
                        height="30"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        className="text-rose"
                        aria-hidden="true"
                    >
                        <rect x="3" y="4" width="18" height="16" rx="3" />
                        <circle cx="9" cy="10" r="2" />
                        <path d="M21 16l-5-5-9 9" />
                    </svg>
                    Photos & videos
                    <input
                        type="file"
                        accept={libraryAccept}
                        multiple
                        className="sr-only"
                        onChange={(event) => {
                            add(event.target.files);
                            event.target.value = '';
                        }}
                    />
                </label>
                <label className="flex aspect-[4/3] cursor-pointer flex-col items-center justify-center gap-2 velvet-surface rounded-3xl border border-plum-700 text-center text-sm font-medium text-blush hover:border-rose">
                    <svg
                        width="30"
                        height="30"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        className="text-rose"
                        aria-hidden="true"
                    >
                        <path d="M4 8.5A2.5 2.5 0 0 1 6.5 6h1.8l1.4-2h4.6l1.4 2h1.8A2.5 2.5 0 0 1 20 8.5v9a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 17.5z" />
                        <circle cx="12" cy="13" r="3.5" />
                    </svg>
                    Camera
                    <input
                        type="file"
                        accept="image/*,video/*"
                        capture="environment"
                        className="sr-only"
                        onChange={(event) => {
                            add(event.target.files);
                            event.target.value = '';
                        }}
                    />
                </label>
            </div>
            <p className="text-sm text-mauve-dim">
                Files go into an Uploads folder inside the library, sorted by month. Keep this page open until they
                finish.
            </p>
            <Link
                href="/uploads/shortcut"
                className="flex min-h-11 items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3 text-sm text-blush hover:text-rose"
            >
                <span>
                    Sending dozens of photos or long videos? <span className="text-rose">Use the iPhone Shortcut</span>
                </span>
                <span aria-hidden="true">›</span>
            </Link>

            {queue.length > 0 && (
                <section aria-label="Uploads" className="flex flex-col gap-2">
                    <div className="flex min-h-11 items-center justify-between gap-3">
                        <h2 className="text-sm font-medium text-mauve">
                            {finished} of {queue.length} added
                            {failedCount > 0 && <span className="text-danger"> · {failedCount} failed</span>}
                        </h2>
                        {failedCount > 0 && !busy && (
                            <button
                                type="button"
                                onClick={retry}
                                className="min-h-11 rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                            >
                                Retry
                            </button>
                        )}
                    </div>
                    <ul className="flex flex-col gap-2">
                        {queue.map((item) => (
                            <li key={item.key} className="flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3">
                                <div className="flex items-center justify-between gap-3 text-sm">
                                    <span className="min-w-0 truncate text-blush">{item.file.name}</span>
                                    <span
                                        className={`shrink-0 ${item.status === 'failed' ? 'text-danger' : item.status === 'done' ? 'text-rose' : 'text-mauve'}`}
                                    >
                                        {item.status === 'uploading'
                                            ? `${Math.round(item.progress * 100)}%`
                                            : statusLabel[item.status]}
                                    </span>
                                </div>
                                <div className="h-1 overflow-hidden rounded-full bg-plum-800" aria-hidden="true">
                                    <div
                                        className="h-full satin-rose transition-[width]"
                                        style={{ width: `${item.progress * 100}%` }}
                                    />
                                </div>
                                <p className="text-xs text-mauve-dim">
                                    {formatSize(item.file.size)}
                                    {item.error && <span className="text-danger"> · {item.error}</span>}
                                </p>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
