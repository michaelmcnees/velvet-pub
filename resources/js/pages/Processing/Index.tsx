import { Head, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/format';

interface JobCount {
    job: string;
    waiting: number;
    running: number;
}

interface RunningJob {
    id: number;
    job: string;
    attempts: number;
    reserved_at: string;
    media_item_id: number | null;
    path: string | null;
}

interface FailedItem {
    id: number;
    path: string;
    library: string;
    kind: string;
    failed_at: string;
    error: string | null;
}

interface FailedJob {
    job_id: string;
    job: string;
    error: string;
    failed_at: string;
}

interface Processing {
    queues: JobCount[];
    running: RunningJob[];
    lost: number;
    failed: FailedItem[];
    failed_jobs: FailedJob[];
}

const jobNames: Record<string, string> = {
    'app/jobs.ProcessMediaItem': 'Making thumbnails',
    'app/jobs.ClassifyMedia': 'Rating heat',
    'app/jobs.IdentifyMedia': 'Matching on StashDB',
    'app/jobs.IdentifyNewMedia': 'Finding videos to match',
    'app/jobs.ClassifyNewMedia': 'Finding items to rate',
    'app/jobs.CheckRedgifs': 'Checking RedGIFs follows',
    'app/jobs.CheckRedgifsFollow': 'Checking a new RedGIFs follow',
    'app/jobs.SaveRedgifsPost': 'Saving from RedGIFs',
    'app/jobs.ScanLibrary': 'Scanning a library',
    'app/jobs.ScanAllLibraries': 'Nightly scan',
    'app/jobs.ApplyFolderRule': 'Filing by folders',
    'app/jobs.EmptyExpiredTrash': 'Emptying old trash',
    'app/jobs.RequeueLostItems': 'Finding lost files',
};

const jobName = (job: string) => jobNames[job] ?? job.split('.').pop() ?? job;

// The first line of an error is the useful part; the rest is usually a long ffmpeg or libvips dump.
const firstLine = (error: string | null) => (error ?? 'No error was recorded.').split('\n')[0].slice(0, 300);

const minutesSince = (iso: string) => Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 60000));

const quietButton =
    'min-h-11 rounded-full border border-plum-700 px-4 text-sm font-medium text-blush hover:border-rose disabled:opacity-50';
const dangerButton = 'min-h-11 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800';

export default function ProcessingIndex({ processing }: { processing: Processing }) {
    const { queues, running, lost, failed, failed_jobs: failedJobs } = processing;
    const [busy, setBusy] = useState(false);
    const waiting = queues.reduce((sum, queue) => sum + queue.waiting, 0);
    const active = waiting > 0 || running.length > 0;

    useEffect(() => {
        if (!active) {
            return;
        }
        const timer = window.setInterval(() => {
            if (!document.hidden) {
                router.reload({ only: ['processing'] });
            }
        }, 4000);

        return () => window.clearInterval(timer);
    }, [active]);

    const send = (method: 'post' | 'delete', url: string, data: Record<string, string | number[]> = {}) => {
        router.visit(url, {
            method,
            data,
            preserveScroll: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        });
    };

    const trash = (item: FailedItem) => send('post', '/trash', { media_item_ids: [item.id] });

    return (
        <AppLayout title="Processing">
            <Head title="Processing" />

            <section className="flex flex-col gap-3">
                <h2 className="font-serif text-2xl text-rose">Queue</h2>
                {queues.length === 0 ? (
                    <p className="text-base text-mauve">Nothing is queued. Velvet is all caught up.</p>
                ) : (
                    <ul className="flex flex-col gap-2">
                        {queues.map((queue) => (
                            <li
                                key={queue.job}
                                className="flex items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3"
                            >
                                <span className="text-base text-blush">{jobName(queue.job)}</span>
                                <span className="text-sm text-mauve">
                                    {queue.running > 0 && <>{queue.running} running · </>}
                                    {queue.waiting.toLocaleString()} waiting
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
                {lost > 0 && (
                    <div className="flex flex-wrap items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3">
                        <p className="text-sm text-mauve">
                            {lost.toLocaleString()} {lost === 1 ? 'file is' : 'files are'} waiting with no job behind
                            them, usually after a restart. Velvet requeues these every 15 minutes.
                        </p>
                        <button
                            type="button"
                            disabled={busy}
                            onClick={() => send('post', '/processing/retries', { which: 'lost' })}
                            className={quietButton}
                        >
                            Requeue now
                        </button>
                    </div>
                )}
            </section>

            {running.length > 0 && (
                <section className="flex flex-col gap-3">
                    <h2 className="font-serif text-2xl text-rose">Running now</h2>
                    <ul className="flex flex-col gap-2">
                        {running.map((job) => {
                            const minutes = minutesSince(job.reserved_at);
                            return (
                                <li key={job.id} className="flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3">
                                    <div className="flex items-baseline justify-between gap-3">
                                        <span className="text-base text-blush">{jobName(job.job)}</span>
                                        <span
                                            className={`shrink-0 text-sm ${minutes >= 10 ? 'text-danger' : 'text-mauve'}`}
                                        >
                                            {minutes < 1 ? 'just started' : `${minutes} min`}
                                            {job.attempts > 1 && ` · try ${job.attempts}`}
                                        </span>
                                    </div>
                                    {job.path && (
                                        <p className="truncate font-mono text-xs text-mauve-dim">{job.path}</p>
                                    )}
                                    <div>
                                        <button
                                            type="button"
                                            disabled={busy}
                                            onClick={() => send('delete', `/processing/jobs/${job.id}`)}
                                            className={dangerButton}
                                        >
                                            Stop
                                        </button>
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                </section>
            )}

            <section className="flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h2 className="font-serif text-2xl text-rose">Files that failed</h2>
                    {failed.length > 1 && (
                        <button
                            type="button"
                            disabled={busy}
                            onClick={() => send('post', '/processing/retries', { which: 'failed' })}
                            className={quietButton}
                        >
                            Retry all
                        </button>
                    )}
                </div>
                {failed.length === 0 ? (
                    <p className="text-base text-mauve">No failures.</p>
                ) : (
                    <ul className="flex flex-col gap-2">
                        {failed.map((item) => (
                            <li key={item.id} className="flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3">
                                <div className="flex items-baseline justify-between gap-3">
                                    <span className="min-w-0 truncate font-mono text-sm text-blush">{item.path}</span>
                                    <span className="shrink-0 text-xs text-mauve-dim">{item.library}</span>
                                </div>
                                <p className="text-sm break-words text-mauve">{firstLine(item.error)}</p>
                                <p className="text-xs text-mauve-dim">Failed {formatDate(item.failed_at)}</p>
                                <div className="flex flex-wrap gap-2">
                                    <button
                                        type="button"
                                        disabled={busy}
                                        onClick={() =>
                                            send('post', '/processing/retries', { media_item_ids: [item.id] })
                                        }
                                        className={quietButton}
                                    >
                                        Retry
                                    </button>
                                    <button
                                        type="button"
                                        disabled={busy}
                                        onClick={() => trash(item)}
                                        className={dangerButton}
                                    >
                                        Move to trash
                                    </button>
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            {failedJobs.length > 0 && (
                <section className="flex flex-col gap-3">
                    <h2 className="font-serif text-2xl text-rose">Other failures</h2>
                    <ul className="flex flex-col gap-2">
                        {failedJobs.map((job) => (
                            <li key={job.job_id} className="flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3">
                                <div className="flex items-baseline justify-between gap-3">
                                    <span className="text-base text-blush">{jobName(job.job)}</span>
                                    <span className="shrink-0 text-xs text-mauve-dim">{formatDate(job.failed_at)}</span>
                                </div>
                                <p className="text-sm break-words text-mauve">{firstLine(job.error)}</p>
                                <div className="flex flex-wrap gap-2">
                                    <button
                                        type="button"
                                        disabled={busy}
                                        onClick={() => send('post', `/processing/failed-jobs/${job.job_id}/retries`)}
                                        className={quietButton}
                                    >
                                        Retry
                                    </button>
                                    <button
                                        type="button"
                                        disabled={busy}
                                        onClick={() => send('delete', `/processing/failed-jobs/${job.job_id}`)}
                                        className={dangerButton}
                                    >
                                        Dismiss
                                    </button>
                                </div>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
