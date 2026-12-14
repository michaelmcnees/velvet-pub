import { Head, router } from '@inertiajs/react';
import ExploreGlyph from '../../components/ExploreGlyph';
import AppLayout from '../../layouts/AppLayout';
import { effortLabels, findItem, moodLabels } from '../../lib/explore';
import type { IntimacyMark } from './Index';

interface Props {
    slug: string;
    marks: IntimacyMark[];
    shared: string[];
}

export default function ExploreShow({ slug, marks, shared }: Props) {
    const { position, guide } = findItem(slug);
    const mark = marks[0] ?? { slug, want: false, loved: false };
    const title = position?.name ?? guide?.title ?? 'Not found';

    const set = (change: Partial<IntimacyMark>) =>
        router.put(
            `/together/explore/${slug}/marks`,
            { want: mark.want, loved: mark.loved, ...change },
            { preserveScroll: true },
        );

    const toggle = 'min-h-11 flex-1 rounded-full border px-4 text-sm font-semibold transition-colors';

    return (
        <AppLayout back="/together/explore" title={title}>
            <Head title={title} />

            {!position && !guide ? (
                <p className="text-base text-mauve">That isn’t in the library any more.</p>
            ) : (
                <>
                    <header className="flex items-start gap-4">
                        {position && <ExploreGlyph glyph={position.glyph} className="size-16 shrink-0" />}
                        <div className="flex flex-col gap-1">
                            {position?.aka && (
                                <span className="text-sm text-mauve-dim">Also called {position.aka}</span>
                            )}
                            <p className="text-base leading-relaxed text-blush">
                                {position?.summary ?? guide?.summary}
                            </p>
                            <span className="text-xs text-mauve-dim">
                                {position ? effortLabels[position.effort] : `${guide?.minutes} min read`} ·{' '}
                                {(position?.moods ?? guide?.moods ?? []).map((mood) => moodLabels[mood]).join(', ')}
                            </span>
                        </div>
                    </header>

                    {shared.includes(slug) && (
                        <p className="satin-rose rounded-3xl px-5 py-3 text-sm font-semibold text-night">
                            You both want to try this.
                        </p>
                    )}

                    <div className="flex gap-2">
                        <button
                            type="button"
                            aria-pressed={mark.want}
                            onClick={() => set({ want: !mark.want })}
                            className={`${toggle} ${mark.want ? 'border-transparent satin-rose text-night' : 'border-plum-700 text-mauve'}`}
                        >
                            {mark.want ? 'Want to try ✓' : 'Want to try'}
                        </button>
                        <button
                            type="button"
                            aria-pressed={mark.loved}
                            onClick={() => set({ loved: !mark.loved })}
                            className={`${toggle} ${mark.loved ? 'border-transparent satin-rose text-night' : 'border-plum-700 text-mauve'}`}
                        >
                            {mark.loved ? 'Loved ✓' : 'Loved it'}
                        </button>
                    </div>

                    {position && (
                        <>
                            <section className="flex flex-col gap-2">
                                <h2 className="font-serif text-2xl text-rose">How</h2>
                                <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-base leading-relaxed text-blush">
                                    {position.how.map((line) => (
                                        <li key={line}>{line}</li>
                                    ))}
                                </ol>
                            </section>
                            <section className="flex flex-col gap-2">
                                <h2 className="font-serif text-2xl text-rose">Tips</h2>
                                <ul className="flex list-disc flex-col gap-1.5 pl-5 text-sm leading-relaxed text-mauve">
                                    {position.tips.map((line) => (
                                        <li key={line}>{line}</li>
                                    ))}
                                </ul>
                            </section>
                        </>
                    )}

                    {guide?.sections.map((section) => (
                        <section key={section.heading} className="flex flex-col gap-1.5">
                            <h2 className="font-serif text-2xl text-rose">{section.heading}</h2>
                            <p className="text-base leading-relaxed text-blush">{section.body}</p>
                        </section>
                    ))}

                    <p className="text-xs text-mauve-dim">
                        Go at your own pace, stop if anything hurts, and talk about it. Your marks are private; your
                        partner only sees the ones you both want.
                    </p>
                </>
            )}
        </AppLayout>
    );
}
