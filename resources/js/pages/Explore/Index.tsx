import { Head, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import ExploreGlyph from '../../components/ExploreGlyph';
import AppLayout from '../../layouts/AppLayout';
import { effortLabels, guides, type Mood, moodLabels, positions } from '../../lib/explore';

export interface IntimacyMark {
    slug: string;
    want: boolean;
    loved: boolean;
}

interface Props {
    marks: IntimacyMark[];
    shared: string[];
}

type Show = 'all' | 'want' | 'loved' | 'both';

const pill =
    'flex min-h-10 shrink-0 items-center rounded-full border border-plum-700 px-4 text-sm text-mauve transition-colors hover:border-rose aria-[current=true]:border-transparent aria-[current=true]:satin-rose aria-[current=true]:text-night';

// Explore is Velvet's own library of positions and intimacy guides. Marks are private; only a
// want you both share shows up for the other person.
export default function ExploreIndex({ marks, shared }: Props) {
    const [tab, setTab] = useState<'positions' | 'guides'>('positions');
    const [mood, setMood] = useState<Mood | ''>('');
    const [show, setShow] = useState<Show>('all');
    const bySlug = useMemo(() => new Map(marks.map((mark) => [mark.slug, mark])), [marks]);

    const keep = (slug: string, moods: Mood[]) => {
        if (mood && !moods.includes(mood)) return false;
        if (show === 'want') return bySlug.get(slug)?.want;
        if (show === 'loved') return bySlug.get(slug)?.loved;
        if (show === 'both') return shared.includes(slug);
        return true;
    };

    const badges = (slug: string) => (
        <span className="flex gap-1 text-[11px]">
            {shared.includes(slug) && (
                <span className="satin-rose rounded-full px-2 py-0.5 font-semibold text-night">You both want</span>
            )}
            {!shared.includes(slug) && bySlug.get(slug)?.want && (
                <span className="rounded-full border border-plum-700 px-2 py-0.5 text-mauve">Want to try</span>
            )}
            {bySlug.get(slug)?.loved && (
                <span className="rounded-full border border-rose/60 px-2 py-0.5 text-rose">Loved</span>
            )}
        </span>
    );

    return (
        <AppLayout back="/together" title="Explore">
            <Head title="Explore" />
            <p className="-mt-3 max-w-xl text-base leading-relaxed text-mauve">
                Positions and guides to try together. Mark what you want to try or loved; your partner only sees the
                ones you both want.
            </p>

            <div className="flex gap-2">
                <button
                    type="button"
                    aria-current={tab === 'positions'}
                    onClick={() => setTab('positions')}
                    className={pill}
                >
                    Positions
                </button>
                <button type="button" aria-current={tab === 'guides'} onClick={() => setTab('guides')} className={pill}>
                    Guides
                </button>
            </div>

            <div scroll-region="" className="-mx-5 flex gap-2 overflow-x-auto px-5 lg:mx-0 lg:flex-wrap lg:px-0">
                {(['all', 'both', 'want', 'loved'] as Show[]).map((value) => (
                    <button
                        key={value}
                        type="button"
                        aria-current={show === value}
                        onClick={() => setShow(value)}
                        className={pill}
                    >
                        {{ all: 'Everything', both: 'You both want', want: 'My want to try', loved: 'Loved' }[value]}
                    </button>
                ))}
                <span className="mx-1 w-px shrink-0 bg-plum-800" aria-hidden="true" />
                {(Object.keys(moodLabels) as Mood[]).map((value) => (
                    <button
                        key={value}
                        type="button"
                        aria-current={mood === value}
                        onClick={() => setMood(mood === value ? '' : value)}
                        className={pill}
                    >
                        {moodLabels[value]}
                    </button>
                ))}
            </div>

            {tab === 'positions' ? (
                <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                    {positions
                        .filter((position) => keep(position.slug, position.moods))
                        .map((position) => (
                            <li key={position.slug}>
                                <Link
                                    href={`/together/explore/${position.slug}`}
                                    className="flex h-full flex-col gap-2 velvet-surface rounded-3xl p-4 hover:ring-1 hover:ring-rose/50"
                                >
                                    <ExploreGlyph glyph={position.glyph} className="size-12" />
                                    <span className="font-serif text-xl leading-tight text-blush">{position.name}</span>
                                    <span className="text-xs text-mauve-dim">{effortLabels[position.effort]}</span>
                                    {badges(position.slug)}
                                </Link>
                            </li>
                        ))}
                </ul>
            ) : (
                <ul className="flex flex-col gap-3">
                    {guides
                        .filter((guide) => keep(guide.slug, guide.moods))
                        .map((guide) => (
                            <li key={guide.slug}>
                                <Link
                                    href={`/together/explore/${guide.slug}`}
                                    className="flex flex-col gap-1 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
                                >
                                    <span className="font-serif text-2xl text-rose">{guide.title}</span>
                                    <span className="text-sm leading-relaxed text-mauve">{guide.summary}</span>
                                    <span className="flex items-center gap-2 text-xs text-mauve-dim">
                                        {guide.minutes} min read {badges(guide.slug)}
                                    </span>
                                </Link>
                            </li>
                        ))}
                </ul>
            )}
        </AppLayout>
    );
}
