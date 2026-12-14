import { Head, Link } from '@inertiajs/react';
import { catalogueLabels } from '../../components/CatalogueTabs';
import FilterBar from '../../components/FilterBar';
import MediaGrid from '../../components/MediaGrid';
import AppLayout from '../../layouts/AppLayout';
import type { CatalogueKind, CreatorDetails, CursorPage, MediaFilters, MediaItem } from '../../types';

interface Props {
    kind: CatalogueKind;
    subject: CreatorDetails;
    filters: MediaFilters;
    items: CursorPage<MediaItem>;
}

const fixedFilter: Record<CatalogueKind, keyof MediaFilters> = {
    creators: 'creator',
    studios: 'studio',
    tags: 'tag',
};

export default function CatalogueShow({ kind, subject, filters, items }: Props) {
    const label = catalogueLabels[kind];
    const aliases = subject.aliases?.map((alias) => alias.alias) ?? [];

    return (
        <AppLayout title={subject.name} wide>
            <Head title={subject.name} />

            <div className="-mt-4 flex flex-col gap-3">
                <Link href={`/${kind}`} className="self-start text-sm text-mauve-dim hover:text-rose">
                    ← {label.plural}
                </Link>
                {aliases.length > 0 && <p className="text-sm text-mauve">Also known as {aliases.join(', ')}</p>}
                {subject.details && <p className="max-w-3xl text-base leading-relaxed text-mauve">{subject.details}</p>}
                {subject.links && subject.links.length > 0 && (
                    <ul className="flex flex-wrap gap-2">
                        {subject.links.map((link) => (
                            <li key={link.id}>
                                <a
                                    href={link.url}
                                    target="_blank"
                                    rel="noreferrer noopener"
                                    className="flex min-h-9 items-center rounded-full border border-plum-700 px-4 text-sm text-rose hover:border-rose"
                                >
                                    {hostOf(link.url)}
                                </a>
                            </li>
                        ))}
                    </ul>
                )}
            </div>

            <FilterBar filters={filters} fixed={[fixedFilter[kind]]} placeholder={`Search within ${subject.name}`} />
            <MediaGrid
                items={items}
                filters={filters}
                empty={`Nothing from this ${label.singular.toLowerCase()} matches those filters.`}
            />
        </AppLayout>
    );
}

function hostOf(url: string): string {
    try {
        return new URL(url).hostname.replace(/^www\./, '');
    } catch {
        return url;
    }
}
