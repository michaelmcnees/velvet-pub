import { Head, InfiniteScroll, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import CatalogueTabs, { catalogueLabels } from '../../components/CatalogueTabs';
import AppLayout from '../../layouts/AppLayout';
import type { CatalogueEntry, CatalogueKind, CursorPage } from '../../types';

interface Props {
    kind: CatalogueKind;
    filters: { q: string; sort: '' | 'name' };
    entries: CursorPage<CatalogueEntry>;
}

export default function CatalogueIndex({ kind, filters, entries }: Props) {
    const [search, setSearch] = useState(filters.q);
    const typed = useRef(false);
    const label = catalogueLabels[kind];

    const apply = (changes: Partial<Props['filters']>) => {
        const next = { ...filters, q: search.trim(), ...changes };
        const params: Record<string, string> = {};
        if (next.q) params.q = next.q;
        if (next.sort) params.sort = next.sort;
        router.get(`/${kind}`, params, {
            only: ['entries', 'filters'],
            reset: ['entries'],
            preserveState: true,
            replace: true,
        });
    };

    useEffect(() => {
        if (!typed.current) return;
        const timer = setTimeout(() => apply({}), 300);

        return () => clearTimeout(timer);
    }, [search]);

    return (
        <AppLayout title="Browse" wide>
            <Head title={label.plural} />
            <CatalogueTabs current={kind} />

            <div className="flex gap-2">
                <label className="flex min-w-0 flex-1">
                    <span className="sr-only">Search {label.plural.toLowerCase()}</span>
                    <input
                        type="search"
                        value={search}
                        onChange={(event) => {
                            typed.current = true;
                            setSearch(event.target.value);
                        }}
                        placeholder={`Search ${label.plural.toLowerCase()}`}
                        className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>
                <label>
                    <span className="sr-only">Sort</span>
                    <select
                        value={filters.sort}
                        onChange={(event) => apply({ sort: event.target.value as Props['filters']['sort'] })}
                        className="min-h-11 rounded-full border border-plum-700 bg-plum-900 px-4 text-sm text-blush focus:border-rose focus:outline-none"
                    >
                        <option value="">Most items</option>
                        <option value="name">A to Z</option>
                    </select>
                </label>
            </div>

            {entries.data.length === 0 ? (
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    {filters.q
                        ? `No ${label.plural.toLowerCase()} match “${filters.q}”.`
                        : `No ${label.plural.toLowerCase()} yet. They arrive with the Stash import, and you'll be able to add your own soon.`}
                </p>
            ) : kind === 'tags' ? (
                <InfiniteScroll data="entries" onlyNext buffer={600} className="flex flex-wrap gap-2">
                    {entries.data.map((entry) => (
                        <Link
                            key={entry.id}
                            href={`/tags/${entry.id}`}
                            className="flex min-h-11 items-center gap-2 rounded-full border border-plum-700 px-4 text-sm text-blush transition-colors hover:border-rose"
                        >
                            {entry.name}
                            <span className="text-xs text-mauve-dim">{entry.items}</span>
                        </Link>
                    ))}
                </InfiniteScroll>
            ) : (
                <InfiniteScroll
                    data="entries"
                    onlyNext
                    buffer={800}
                    className={
                        kind === 'creators'
                            ? 'grid grid-cols-3 gap-x-3 gap-y-5 sm:grid-cols-4 lg:grid-cols-6 xl:grid-cols-8'
                            : 'grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6'
                    }
                >
                    {entries.data.map((entry) => (
                        <Card key={entry.id} kind={kind} entry={entry} />
                    ))}
                </InfiniteScroll>
            )}
        </AppLayout>
    );
}

function Card({ kind, entry }: { kind: CatalogueKind; entry: CatalogueEntry }) {
    return (
        <Link
            href={`/${kind}/${entry.id}`}
            className="group flex flex-col gap-2 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-rose"
        >
            <span
                className={`relative block overflow-hidden bg-plum-900 ${kind === 'creators' ? 'aspect-square rounded-full ring-2 ring-rose/50 ring-offset-2 ring-offset-night' : 'aspect-[4/3] rounded-2xl'}`}
            >
                <img
                    src={`/media/${entry.cover_id}/thumbnail`}
                    alt=""
                    loading="lazy"
                    decoding="async"
                    className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                />
            </span>
            <span className={`flex flex-col ${kind === 'creators' ? 'items-center text-center' : ''}`}>
                <span className="max-w-full truncate font-serif text-lg text-blush italic">{entry.name}</span>
                <span className="text-xs text-mauve-dim">
                    {entry.items} {entry.items === 1 ? 'item' : 'items'}
                </span>
            </span>
        </Link>
    );
}
