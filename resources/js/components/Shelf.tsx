import { router } from '@inertiajs/react';
import type { MouseEvent } from 'react';
import { filterQuery } from '../lib/filters';
import type { Library, MediaFilters, ShelfCard } from '../types';

// Link can't reset a merged scroll prop, so it would append the folder's items to the grid that
// was already there. Each card visits through the router instead, which can.
function open(event: MouseEvent<HTMLAnchorElement>) {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
    event.preventDefault();
    router.get(
        event.currentTarget.href,
        {},
        { only: ['items', 'filters', 'shelf'], reset: ['items'], preserveState: true },
    );
}

// Shelf is the row of libraries or folders above the grid: tap one to step inside it.
export default function Shelf({
    cards,
    filters,
    libraries,
}: {
    cards: ShelfCard[];
    filters: MediaFilters;
    libraries: Pick<Library, 'id' | 'name'>[];
}) {
    const href = (library: number, folder: string) => '/library' + filterQuery({ ...filters, library, folder });

    const here = filters.folder || libraries.find((library) => library.id === filters.library)?.name;
    const parent = filters.folder.includes('/') ? filters.folder.slice(0, filters.folder.lastIndexOf('/')) : '';
    const back = filters.folder
        ? parent || libraries.length > 1
            ? href(filters.library, parent)
            : href(0, '')
        : filters.library
          ? href(0, '')
          : null;

    if (cards.length === 0 && !back) return null;

    return (
        <nav aria-label="Libraries and folders" className="-mx-4 flex flex-col gap-2 sm:mx-0">
            {here && (
                <p className="truncate px-4 font-serif text-xl text-rose italic sm:px-0">{here.split('/').pop()}</p>
            )}
            <div
                scroll-region=""
                key={`${filters.library}:${filters.folder}`}
                className="flex snap-x scroll-px-4 gap-3 overflow-x-auto px-4 pb-1 [scrollbar-width:none] sm:px-0"
            >
                {back && (
                    <a
                        href={back}
                        onClick={open}
                        className="flex w-20 shrink-0 snap-start flex-col items-center justify-center gap-1 rounded-2xl border border-plum-700 text-sm text-mauve hover:border-rose hover:text-rose"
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
                            <path d="M15 18l-6-6 6-6" strokeLinecap="round" strokeLinejoin="round" />
                        </svg>
                        Back
                    </a>
                )}
                {cards.map((card) => (
                    <a
                        key={`${card.library}:${card.folder}`}
                        href={href(card.library, card.folder)}
                        onClick={open}
                        className="group relative block aspect-[4/3] w-36 shrink-0 snap-start overflow-hidden rounded-2xl bg-plum-900 sm:w-44"
                    >
                        {card.cover && (
                            <img
                                src={`/media/${card.cover}/thumbnail`}
                                alt=""
                                loading="lazy"
                                decoding="async"
                                className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                            />
                        )}
                        <span className="absolute inset-0 bg-gradient-to-t from-night via-night/30 to-transparent" />
                        <span className="absolute inset-x-3 bottom-2 flex flex-col">
                            <span className="truncate font-serif text-lg leading-tight text-blush">{card.name}</span>
                            <span className="text-xs text-mauve">{card.files.toLocaleString()} items</span>
                        </span>
                    </a>
                ))}
            </div>
        </nav>
    );
}
