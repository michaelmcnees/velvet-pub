import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import FolderRuleSelect from '../../components/FolderRuleSelect';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/format';
import type { FolderRule, Library } from '../../types';

const total = (library: Library) =>
    (library.items_count ?? 0) + (library.folders ?? []).reduce((sum, folder) => sum + (folder.items_count ?? 0), 0);

export default function LibrariesIndex({ libraries }: { libraries: Library[] }) {
    const { activity } = usePage().props;

    useEffect(() => {
        if (activity && (activity.scanning.length > 0 || activity.waiting > 0)) {
            router.reload({ only: ['libraries'] });
        }
    }, [activity]);

    const rescan = (library: Library) => {
        router.post(`/libraries/${library.id}/scans`, {}, { preserveScroll: true });
    };

    const setFolderRule = (library: Library, rule: FolderRule) => {
        if (
            rule !== 'none' &&
            !window.confirm(
                `File everything in ${library.name} by its folders? This adds creators and shoot collections and never removes any.`,
            )
        ) {
            return;
        }
        router.put(`/libraries/${library.id}`, { name: library.name, folder_rule: rule }, { preserveScroll: true });
    };

    const removeFolder = (library: Library, folder: Library) => {
        if (
            window.confirm(
                `Take ${folder.path} out of ${library.name}? Velvet forgets its files, but they stay on disk.`,
            )
        ) {
            router.delete(`/libraries/${library.id}/locations/${folder.id}`, { preserveScroll: true });
        }
    };

    const remove = (library: Library) => {
        if (
            window.confirm(
                `Delete the ${library.name} library? Velvet forgets it and every folder in it, but the files on disk stay where they are.`,
            )
        ) {
            router.delete(`/libraries/${library.id}`, { preserveScroll: true });
        }
    };

    return (
        <AppLayout title="Libraries">
            <Head title="Libraries" />
            {libraries.length === 0 ? (
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    No libraries yet. Add a folder from your media volume to get started.
                </p>
            ) : (
                <ul className="flex flex-col gap-3">
                    {libraries.map((library) => (
                        <li key={library.id} className="flex flex-col gap-3 velvet-surface rounded-3xl p-5">
                            <div className="flex items-start justify-between gap-3">
                                <div className="flex min-w-0 flex-col gap-1">
                                    <h2 className="truncate font-serif text-2xl font-medium text-rose">
                                        {library.name}
                                    </h2>
                                </div>
                                {library.kind === 'homemade' && (
                                    <span className="shrink-0 rounded-full border border-rose/50 px-3 py-1 text-xs font-medium text-rose">
                                        Homemade
                                    </span>
                                )}
                            </div>
                            <ul className="flex flex-col gap-1.5">
                                {[library, ...(library.folders ?? [])].map((folder) => (
                                    <li key={folder.id} className="flex min-h-11 items-center gap-2">
                                        <span className="min-w-0 flex-1 truncate font-mono text-sm text-mauve-dim">
                                            {folder.path}
                                        </span>
                                        {folder.scan_started_at && <span className="text-xs text-rose">Scanning…</span>}
                                        {folder.id !== library.id && (
                                            <button
                                                type="button"
                                                onClick={() => removeFolder(library, folder)}
                                                aria-label={`Remove ${folder.path}`}
                                                className="flex size-11 shrink-0 items-center justify-center rounded-full text-mauve hover:text-danger"
                                            >
                                                ×
                                            </button>
                                        )}
                                    </li>
                                ))}
                            </ul>
                            <p className="text-sm text-mauve">
                                {total(library)} {total(library) === 1 ? 'file' : 'files'} ·{' '}
                                {library.scan_started_at ? (
                                    <span className="text-rose">Scanning now…</span>
                                ) : (
                                    <>Last scanned {formatDate(library.scanned_at)}</>
                                )}
                            </p>
                            <details open={library.folder_rule !== 'none'} className="flex flex-col gap-2">
                                <summary className="min-h-11 cursor-pointer content-center text-sm text-mauve-dim">
                                    Advanced
                                </summary>
                                <FolderRuleSelect
                                    value={library.folder_rule}
                                    onChange={(rule) => setFolderRule(library, rule)}
                                />
                            </details>
                            <div className="flex flex-wrap gap-2">
                                <button
                                    type="button"
                                    onClick={() => rescan(library)}
                                    className="min-h-11 rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                                >
                                    Scan now
                                </button>
                                <Link
                                    href={`/libraries/create?to=${library.id}`}
                                    className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                                >
                                    Add a folder
                                </Link>
                                <button
                                    type="button"
                                    onClick={() => remove(library)}
                                    className="min-h-11 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800"
                                >
                                    Delete library
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
            <Link
                href="/libraries/create"
                className="inline-flex min-h-12 items-center justify-center satin-rose rounded-full px-6 text-base font-semibold text-night hover:brightness-105"
            >
                Add a library
            </Link>
        </AppLayout>
    );
}
