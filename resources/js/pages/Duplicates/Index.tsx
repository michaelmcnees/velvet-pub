import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import { formatDuration, formatSize } from '../../lib/format';
import type { MediaItem } from '../../types';

interface Group {
    items: MediaItem[];
    keep: number;
}

interface Props {
    match: 'exact' | 'close' | 'loose';
    page: number;
    pages: number;
    total: number;
    groups: Group[];
    exact: { groups: number; copies: number };
}

const matches = [
    { value: 'exact', label: 'Exact copies' },
    { value: 'close', label: 'Look the same' },
    { value: 'loose', label: 'Look similar' },
];

export default function DuplicatesIndex({ match, page, pages, total, groups, exact }: Props) {
    const [resolving, setResolving] = useState(false);
    const resolveExact = () => {
        const groupsLabel = `${exact.groups} ${exact.groups === 1 ? 'group' : 'groups'}`;
        const copiesLabel = `${exact.copies} ${exact.copies === 1 ? 'copy' : 'copies'}`;
        if (
            !confirm(
                `Keep the best file in each of ${groupsLabel} of exact copies and move ${copiesLabel} to the trash? Tags, favorites, lists and collections move to the file that's kept, and you can restore anything from Trash.`,
            )
        ) {
            return;
        }
        setResolving(true);
        router.post('/duplicates/exact-resolutions', {}, { preserveScroll: true, onFinish: () => setResolving(false) });
    };
    const visit = (params: Record<string, string | number>) =>
        router.get('/duplicates', params, { preserveState: false, preserveScroll: false });

    return (
        <AppLayout title="Duplicates" wide>
            <Head title="Duplicates" />
            <p className="-mt-3 max-w-2xl text-base leading-relaxed text-mauve">
                Pick the copy to keep. The others go to the trash, and their tags, creators, favorites, lists and
                collections move to the one you keep.
            </p>

            <nav scroll-region="" aria-label="Match" className="-mx-5 flex gap-2 overflow-x-auto px-5 lg:mx-0 lg:px-0">
                {matches.map((option) => (
                    <button
                        key={option.value}
                        type="button"
                        onClick={() => visit(option.value === 'close' ? {} : { match: option.value })}
                        aria-current={match === option.value ? 'page' : undefined}
                        className="flex min-h-11 shrink-0 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve hover:border-rose aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:text-night"
                    >
                        {option.label}
                    </button>
                ))}
            </nav>

            {exact.copies > 0 && (
                <section className="flex flex-col gap-3 velvet-surface rounded-3xl p-4 sm:flex-row sm:items-center sm:justify-between">
                    <p className="text-sm leading-relaxed text-mauve">
                        <span className="text-blush">
                            {exact.copies} exact {exact.copies === 1 ? 'copy' : 'copies'}
                        </span>{' '}
                        across {exact.groups} {exact.groups === 1 ? 'group' : 'groups'}. These are the same file byte
                        for byte, so it's safe to keep the best one of each.
                    </p>
                    <button
                        type="button"
                        disabled={resolving}
                        onClick={resolveExact}
                        className="min-h-11 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                    >
                        {resolving ? 'Resolving…' : 'Resolve all exact copies'}
                    </button>
                </section>
            )}

            <p className="text-sm text-mauve-dim">
                {total === 0 ? 'No duplicates found.' : `${total} ${total === 1 ? 'group' : 'groups'} found.`}
            </p>

            <ul className="flex flex-col gap-4">
                {groups.map((group) => (
                    <GroupCard key={group.items.map((item) => item.id).join('-')} group={group} />
                ))}
            </ul>

            {pages > 1 && (
                <nav aria-label="Pages" className="flex items-center justify-center gap-4 text-sm">
                    <button
                        type="button"
                        disabled={page <= 1}
                        onClick={() => visit({ match, page: page - 1 })}
                        className="min-h-11 px-4 text-mauve hover:text-rose disabled:invisible"
                    >
                        ← Previous
                    </button>
                    <span className="text-mauve-dim">
                        Page {page} of {pages}
                    </span>
                    <button
                        type="button"
                        disabled={page >= pages}
                        onClick={() => visit({ match, page: page + 1 })}
                        className="min-h-11 px-4 text-mauve hover:text-rose disabled:invisible"
                    >
                        Next →
                    </button>
                </nav>
            )}
        </AppLayout>
    );
}

function GroupCard({ group }: { group: Group }) {
    const [keep, setKeep] = useState(group.keep);
    const [busy, setBusy] = useState(false);
    const ids = group.items.map((item) => item.id);
    const done = { preserveScroll: true, onFinish: () => setBusy(false) };

    return (
        <li className="flex flex-col gap-3 velvet-surface rounded-3xl p-4">
            <div scroll-region="" className="-mx-1 flex gap-3 overflow-x-auto px-1 pb-1">
                {group.items.map((item) => {
                    const kept = item.id === keep;

                    return (
                        <label
                            key={item.id}
                            className={`flex w-40 shrink-0 cursor-pointer flex-col gap-2 rounded-2xl p-2 transition-colors sm:w-48 ${kept ? 'ring-2 ring-rose' : 'ring-1 ring-plum-700 hover:ring-mauve-dim'}`}
                        >
                            <span className="relative block aspect-[3/4] overflow-hidden rounded-xl bg-plum-900">
                                <img
                                    src={`/media/${item.id}/thumbnail`}
                                    alt=""
                                    loading="lazy"
                                    className="size-full object-cover"
                                />
                                <span
                                    className={`absolute top-1.5 left-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold ${kept ? 'satin-rose text-night' : 'bg-night/75 text-mauve backdrop-blur'}`}
                                >
                                    {kept ? 'Keep' : 'Trash'}
                                </span>
                                <Link
                                    href={`/media/${item.id}`}
                                    className="absolute right-1.5 bottom-1.5 rounded-full bg-night/75 px-2 py-0.5 text-xs text-blush backdrop-blur hover:text-rose"
                                >
                                    View
                                </Link>
                            </span>
                            <span className="flex items-center gap-2 text-sm text-blush">
                                <input
                                    type="radio"
                                    name={`keep-${ids.join('-')}`}
                                    checked={kept}
                                    onChange={() => setKeep(item.id)}
                                    className="size-4 accent-rose"
                                />
                                {kept ? 'Keep' : 'Trash'}
                            </span>
                            <span className="flex flex-col text-xs leading-relaxed text-mauve-dim">
                                {item.width && item.height && (
                                    <span>
                                        {item.width} × {item.height}
                                    </span>
                                )}
                                <span>
                                    {formatSize(item.size)}
                                    {item.kind === 'video' && ` · ${formatDuration(item.duration_ms)}`}
                                </span>
                                <span className="truncate" title={item.path}>
                                    {item.library?.name} / {item.path}
                                </span>
                            </span>
                        </label>
                    );
                })}
            </div>
            <div className="flex flex-wrap gap-2">
                <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                        if (
                            ids.length > 4 &&
                            !confirm(`Move ${ids.length - 1} files to the trash and keep just this one?`)
                        ) {
                            return;
                        }
                        setBusy(true);
                        router.post('/duplicates/resolutions', { keep, media_item_ids: ids }, done);
                    }}
                    className="min-h-11 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                >
                    Keep one, trash {ids.length - 1}
                </button>
                <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                        setBusy(true);
                        router.post('/duplicates/dismissals', { media_item_ids: ids }, done);
                    }}
                    className="min-h-11 rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve hover:border-rose hover:text-rose"
                >
                    Not duplicates
                </button>
            </div>
        </li>
    );
}
