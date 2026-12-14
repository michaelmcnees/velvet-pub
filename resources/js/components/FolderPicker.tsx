import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import type { FolderLocation } from '../types';

interface Props {
    root: string;
    location: FolderLocation;
}

const folderIcon = (
    <svg
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.7"
        aria-hidden="true"
    >
        <path d="M3 7.5A2.5 2.5 0 0 1 5.5 5H9l2 2.5h7.5A2.5 2.5 0 0 1 21 10v7.5a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 17.5z" />
    </svg>
);

export function browseTo(path: string) {
    const to = new URLSearchParams(window.location.search).get('to');
    router.get(
        '/libraries/create',
        { ...(path ? { in: path } : {}), ...(to ? { to } : {}) },
        {
            only: ['browse'],
            preserveState: true,
            preserveScroll: true,
            replace: true,
        },
    );
}

export default function FolderPicker({ root, location }: Props) {
    const [creating, setCreating] = useState(false);
    const crumbs = location.path ? location.path.split('/') : [];

    return (
        <div className="flex flex-col gap-3">
            <nav aria-label="Folder path" className="flex flex-wrap items-center gap-1 text-sm">
                <button
                    type="button"
                    onClick={() => browseTo('')}
                    className="min-h-9 rounded-full px-2 font-mono text-mauve hover:text-rose"
                >
                    {root}
                </button>
                {crumbs.map((crumb, index) => (
                    <span key={index} className="flex items-center gap-1">
                        <span aria-hidden="true" className="text-mauve-dim">
                            /
                        </span>
                        <button
                            type="button"
                            onClick={() => browseTo(crumbs.slice(0, index + 1).join('/'))}
                            aria-current={index === crumbs.length - 1 ? 'location' : undefined}
                            className="min-h-9 rounded-full px-2 font-mono text-mauve hover:text-rose aria-[current=location]:text-rose"
                        >
                            {crumb}
                        </button>
                    </span>
                ))}
            </nav>

            <ul className="flex max-h-80 flex-col overflow-y-auto rounded-2xl border border-plum-700 bg-plum-950 shadow-[inset_0_2px_6px_rgb(0_0_0_/0.45)]">
                {location.parent !== null && (
                    <li>
                        <button
                            type="button"
                            onClick={() => browseTo(location.parent ?? '')}
                            className="flex min-h-12 w-full items-center gap-3 px-4 text-left text-mauve hover:bg-plum-900"
                        >
                            <svg
                                width="20"
                                height="20"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="1.8"
                                aria-hidden="true"
                            >
                                <path d="M15 5l-7 7 7 7" />
                            </svg>
                            Up one level
                        </button>
                    </li>
                )}
                {location.folders.map((folder) => (
                    <li key={folder.path} className="border-t border-plum-800 first:border-t-0">
                        <button
                            type="button"
                            onClick={() => browseTo(folder.path)}
                            className="flex min-h-12 w-full items-center gap-3 px-4 text-left text-blush hover:bg-plum-900"
                        >
                            <span className="text-rose">{folderIcon}</span>
                            <span className="min-w-0 flex-1 truncate">{folder.name}</span>
                            {folder.library && (
                                <span className="shrink-0 rounded-full border border-rose/40 px-2.5 py-0.5 text-xs text-rose">
                                    {folder.library}
                                </span>
                            )}
                        </button>
                    </li>
                ))}
                {location.folders.length === 0 && (
                    <li className="px-4 py-3 text-sm text-mauve-dim">No folders in here yet.</li>
                )}
            </ul>

            {creating ? (
                <Form
                    action="/libraries/folders"
                    method="post"
                    onSuccess={() => setCreating(false)}
                    className="flex flex-col gap-2"
                >
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="in" value={location.path} />
                            <div className="flex gap-2">
                                <input
                                    name="name"
                                    aria-label="New folder name"
                                    placeholder="New folder name"
                                    autoComplete="off"
                                    autoFocus
                                    required
                                    aria-invalid={errors.name ? true : undefined}
                                    className="h-11 min-w-0 flex-1 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none aria-invalid:border-danger"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="min-h-11 rounded-full border border-rose/60 px-4 text-sm font-medium text-rose hover:bg-plum-900 disabled:opacity-60"
                                >
                                    Create
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setCreating(false)}
                                    className="min-h-11 rounded-full px-3 text-sm text-mauve hover:text-blush"
                                >
                                    Cancel
                                </button>
                            </div>
                            {errors.name && <p className="text-sm text-danger">{errors.name}</p>}
                        </>
                    )}
                </Form>
            ) : (
                <button
                    type="button"
                    onClick={() => setCreating(true)}
                    className="flex min-h-11 items-center gap-2 self-start rounded-full px-2 text-sm font-medium text-rose hover:text-rose-light"
                >
                    <svg
                        width="18"
                        height="18"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.8"
                        aria-hidden="true"
                    >
                        <path d="M12 5v14M5 12h14" />
                    </svg>
                    New folder here
                </button>
            )}
        </div>
    );
}
