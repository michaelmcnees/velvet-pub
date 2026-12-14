import { Link } from '@inertiajs/react';
import type { CatalogueKind } from '../types';

export const catalogueLabels: Record<CatalogueKind, { plural: string; singular: string }> = {
    creators: { plural: 'Creators', singular: 'Creator' },
    studios: { plural: 'Studios', singular: 'Studio' },
    tags: { plural: 'Tags', singular: 'Tag' },
};

type Tab = CatalogueKind | 'collections' | 'bookmarks' | 'lists' | 'following' | 'discover';

const tabs: { href: string; label: string; key: Tab }[] = [
    { href: '/collections', label: 'Collections', key: 'collections' },
    { href: '/lists', label: 'Lists', key: 'lists' },
    { href: '/following', label: 'Following', key: 'following' },
    { href: '/following/discover', label: 'Discover', key: 'discover' },
    { href: '/bookmarks', label: 'Bookmarks', key: 'bookmarks' },
    { href: '/creators', label: 'Creators', key: 'creators' },
    { href: '/studios', label: 'Studios', key: 'studios' },
    { href: '/tags', label: 'Tags', key: 'tags' },
];

export default function CatalogueTabs({ current }: { current: Tab }) {
    return (
        <nav scroll-region="" aria-label="Browse by" className="-mx-5 flex gap-2 overflow-x-auto px-5 lg:mx-0 lg:px-0">
            {tabs.map((tab) => (
                <Link
                    key={tab.key}
                    href={tab.href}
                    aria-current={current === tab.key ? 'page' : undefined}
                    className="flex min-h-11 shrink-0 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve transition-colors hover:border-rose aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:text-night"
                >
                    {tab.label}
                </Link>
            ))}
        </nav>
    );
}
