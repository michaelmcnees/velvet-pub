import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { filterParams } from '../lib/filters';
import type { Heat, Library, MediaFilters, MediaSort } from '../types';

const shows: { value: MediaFilters['show']; label: string }[] = [
    { value: '', label: 'Everything' },
    { value: 'photos', label: 'Photos' },
    { value: 'videos', label: 'Videos' },
];

const sorts: { value: MediaSort; label: string }[] = [
    { value: '', label: 'Newest added' },
    { value: 'oldest', label: 'Oldest added' },
    { value: 'taken', label: 'Date taken' },
    { value: 'rating', label: 'Highest rated' },
    { value: 'longest', label: 'Longest' },
    { value: 'largest', label: 'Largest' },
    { value: 'random', label: 'Shuffle' },
];

const shapes = [
    { value: '', label: 'Any shape' },
    { value: 'vertical', label: 'Vertical' },
    { value: 'horizontal', label: 'Horizontal' },
    { value: 'square', label: 'Square' },
];

const heats: { value: Heat; label: string }[] = [
    { value: '', label: 'Any heat' },
    { value: 'covered', label: 'Not nude' },
    { value: 'bare', label: 'Nude' },
    { value: 'clothed', label: 'Clothed' },
    { value: 'suggestive', label: 'Suggestive' },
    { value: 'nude', label: 'Nude, not explicit' },
    { value: 'explicit', label: 'Explicit' },
];

const ratings = [
    { value: 0, label: 'Any rating' },
    { value: 3, label: '3 stars and up' },
    { value: 4, label: '4 stars and up' },
    { value: 5, label: '5 stars' },
];

export default function FilterBar({
    filters,
    libraries = [],
    fixed = [],
    placeholder = 'Search',
    canSave = false,
}: {
    filters: MediaFilters;
    libraries?: Pick<Library, 'id' | 'name'>[];
    fixed?: (keyof MediaFilters)[];
    placeholder?: string;
    canSave?: boolean;
}) {
    const [search, setSearch] = useState(filters.q);
    const [open, setOpen] = useState(false);
    const typed = useRef(false);

    const apply = (changes: Partial<MediaFilters>) => {
        const next = { ...filters, q: search, ...changes };
        if (changes.library !== undefined && changes.library !== filters.library) {
            next.folder = '';
        }
        if (next.sort === 'random' && (changes.sort === 'random' || !next.seed)) {
            next.seed = Math.random().toString(36).slice(2, 8);
        }
        if (next.sort !== 'random') {
            next.seed = '';
        }

        router.get(window.location.pathname, filterParams(next, fixed), {
            only: ['items', 'filters', 'shelf'],
            reset: ['items'],
            preserveState: true,
            replace: true,
        });
    };

    useEffect(() => {
        if (!typed.current) return;
        const timer = setTimeout(() => apply({ q: search.trim() }), 300);

        return () => clearTimeout(timer);
    }, [search]);

    const refined = [filters.sort, filters.rating, filters.shape, filters.heat, filters.library].filter(Boolean).length;
    const narrowed = Boolean(
        filters.q || filters.show || filters.rating || filters.shape || filters.heat || filters.library,
    );

    const saveSmart = () => {
        const name = window.prompt('Name this smart collection. It will keep filling itself from these filters.');
        if (name && name.trim()) {
            router.post('/collections', { name: name.trim(), smart: true, filters: { ...filters } });
        }
    };

    return (
        <div className="flex flex-col gap-3">
            <div className="flex gap-2">
                <label className="relative flex min-w-0 flex-1 items-center">
                    <span className="sr-only">Search</span>
                    <svg
                        width="18"
                        height="18"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.8"
                        aria-hidden="true"
                        className="pointer-events-none absolute left-4 text-mauve-dim"
                    >
                        <circle cx="11" cy="11" r="6.5" />
                        <path d="M16 16l4.5 4.5" />
                    </svg>
                    <input
                        type="search"
                        value={search}
                        onChange={(event) => {
                            typed.current = true;
                            setSearch(event.target.value);
                        }}
                        placeholder={placeholder}
                        className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 pr-4 pl-11 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>
                <button
                    type="button"
                    onClick={() => setOpen((value) => !value)}
                    aria-expanded={open}
                    className="flex min-h-11 shrink-0 items-center gap-2 rounded-full border border-plum-700 px-4 text-sm font-medium text-mauve hover:border-rose aria-expanded:border-rose aria-expanded:text-rose lg:hidden"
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
                        <path d="M4 7h10M18 7h2M4 17h4M12 17h8" />
                        <circle cx="16" cy="7" r="2" />
                        <circle cx="10" cy="17" r="2" />
                    </svg>
                    Sort & filter{refined > 0 && <span className="text-rose">· {refined}</span>}
                </button>
                <div className="hidden gap-2 lg:flex">
                    <Controls filters={filters} libraries={libraries} fixed={fixed} apply={apply} />
                </div>
            </div>

            {open && (
                <Sheet
                    filters={filters}
                    libraries={libraries}
                    fixed={fixed}
                    apply={apply}
                    refined={refined}
                    onClose={() => setOpen(false)}
                />
            )}

            {!fixed.includes('show') && (
                <nav
                    scroll-region=""
                    aria-label="Filter"
                    className="-mx-5 flex items-center gap-2 overflow-x-auto px-5 pb-1 lg:mx-0 lg:px-0"
                >
                    {shows.map((show) => (
                        <button
                            key={show.value}
                            type="button"
                            onClick={() => apply({ show: show.value })}
                            aria-current={filters.show === show.value ? 'page' : undefined}
                            className="flex min-h-11 shrink-0 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve transition-colors hover:border-rose aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:text-night"
                        >
                            {show.label}
                        </button>
                    ))}
                    <span aria-hidden="true" className="mx-1 h-6 w-px shrink-0 bg-plum-700" />
                    {heats.slice(1, 3).map((heat) => (
                        <button
                            key={heat.value}
                            type="button"
                            onClick={() => apply({ heat: filters.heat === heat.value ? '' : heat.value })}
                            aria-pressed={filters.heat === heat.value}
                            className="flex min-h-11 shrink-0 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve transition-colors hover:border-rose aria-pressed:border-rose aria-pressed:text-rose"
                        >
                            {heat.label}
                        </button>
                    ))}
                    {canSave && narrowed && (
                        <button
                            type="button"
                            onClick={saveSmart}
                            className="ml-auto flex min-h-11 shrink-0 items-center px-3 text-sm text-mauve-dim hover:text-rose"
                        >
                            Save as smart collection
                        </button>
                    )}
                </nav>
            )}
        </div>
    );
}

// On phones the controls open as a sheet from the bottom edge, in thumb reach, with every option
// visible as a tap target instead of a dropdown.
function Sheet({
    filters,
    libraries,
    fixed,
    apply,
    refined,
    onClose,
}: {
    filters: MediaFilters;
    libraries: Pick<Library, 'id' | 'name'>[];
    fixed: (keyof MediaFilters)[];
    apply: (changes: Partial<MediaFilters>) => void;
    refined: number;
    onClose: () => void;
}) {
    useEffect(() => {
        const close = (event: KeyboardEvent) => event.key === 'Escape' && onClose();
        window.addEventListener('keydown', close);
        const overflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';

        return () => {
            window.removeEventListener('keydown', close);
            document.body.style.overflow = overflow;
        };
    }, [onClose]);

    return createPortal(
        <div className="fixed inset-0 z-50 flex flex-col justify-end lg:hidden">
            <button
                type="button"
                aria-label="Close"
                onClick={onClose}
                className="absolute inset-0 bg-night/70 backdrop-blur-sm"
            />
            <div
                role="dialog"
                aria-modal="true"
                aria-label="Sort and filter"
                className="relative flex max-h-[85dvh] flex-col rounded-t-3xl border-t border-plum-700 bg-plum-950 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
            >
                <span aria-hidden="true" className="mx-auto mt-3 h-1 w-10 shrink-0 rounded-full bg-plum-700" />
                <div className="flex min-h-0 flex-col gap-4 overflow-y-auto overscroll-contain px-5 pt-3 pb-4">
                    <Choices
                        label="Sort"
                        value={filters.sort}
                        options={sorts}
                        onChange={(value) => apply({ sort: value as MediaSort })}
                    />
                    <Choices
                        label="Shape"
                        value={filters.shape ?? ''}
                        options={shapes}
                        onChange={(value) => apply({ shape: value as MediaFilters['shape'] })}
                    />
                    <Choices
                        label="Heat"
                        value={filters.heat ?? ''}
                        options={heats}
                        onChange={(value) => apply({ heat: value as Heat })}
                    />
                    <Choices
                        label="Rating"
                        value={String(filters.rating)}
                        options={ratings.map((rating) => ({ value: String(rating.value), label: rating.label }))}
                        onChange={(value) => apply({ rating: Number(value) })}
                    />
                    {libraries.length > 1 && !fixed.includes('library') && (
                        <Choices
                            label="Library"
                            value={String(filters.library)}
                            options={[
                                { value: '0', label: 'All libraries' },
                                ...libraries.map((library) => ({ value: String(library.id), label: library.name })),
                            ]}
                            onChange={(value) => apply({ library: Number(value) })}
                        />
                    )}
                </div>
                <div className="flex shrink-0 gap-2 border-t border-plum-800 px-5 pt-3">
                    {refined > 0 && (
                        <button
                            type="button"
                            onClick={() =>
                                apply({
                                    sort: '',
                                    shape: '',
                                    heat: '',
                                    rating: 0,
                                    library: fixed.includes('library') ? filters.library : 0,
                                })
                            }
                            className="min-h-12 flex-1 rounded-full border border-plum-700 text-base font-medium text-mauve"
                        >
                            Reset
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={onClose}
                        className="min-h-12 flex-[2] satin-rose rounded-full text-base font-semibold text-night"
                    >
                        Done
                    </button>
                </div>
            </div>
        </div>,
        document.body,
    );
}

function Choices({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: string;
    options: { value: string; label: string }[];
    onChange: (value: string) => void;
}) {
    return (
        <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 text-xs font-semibold tracking-widest text-mauve-dim uppercase">{label}</legend>
            <div className="flex flex-wrap gap-2">
                {options.map((option) => (
                    <button
                        key={option.value}
                        type="button"
                        aria-pressed={value === option.value}
                        onClick={() => onChange(option.value)}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                    >
                        {option.label}
                    </button>
                ))}
            </div>
        </fieldset>
    );
}

function Controls({
    filters,
    libraries,
    fixed,
    apply,
}: {
    filters: MediaFilters;
    libraries: Pick<Library, 'id' | 'name'>[];
    fixed: (keyof MediaFilters)[];
    apply: (changes: Partial<MediaFilters>) => void;
}) {
    return (
        <>
            <Select
                label="Sort"
                value={filters.sort}
                onChange={(value) => apply({ sort: value as MediaSort })}
                options={sorts}
            />
            <Select
                label="Rating"
                value={String(filters.rating)}
                onChange={(value) => apply({ rating: Number(value) })}
                options={ratings.map((rating) => ({ value: String(rating.value), label: rating.label }))}
            />
            <Select
                label="Shape"
                value={filters.shape ?? ''}
                onChange={(value) => apply({ shape: value as MediaFilters['shape'] })}
                options={shapes}
            />
            <Select
                label="Heat"
                value={filters.heat ?? ''}
                onChange={(value) => apply({ heat: value as Heat })}
                options={heats}
            />
            {libraries.length > 1 && !fixed.includes('library') && (
                <Select
                    label="Library"
                    value={String(filters.library)}
                    onChange={(value) => apply({ library: Number(value) })}
                    options={[
                        { value: '0', label: 'All libraries' },
                        ...libraries.map((library) => ({ value: String(library.id), label: library.name })),
                    ]}
                />
            )}
        </>
    );
}

function Select({
    label,
    value,
    onChange,
    options,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
    options: { value: string; label: string }[];
}) {
    return (
        <label className="flex flex-col">
            <span className="sr-only">{label}</span>
            <select
                value={value}
                onChange={(event) => onChange(event.target.value)}
                className="min-h-11 rounded-full border border-plum-700 bg-plum-900 px-4 text-sm text-blush focus:border-rose focus:outline-none"
            >
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.label}
                    </option>
                ))}
            </select>
        </label>
    );
}
