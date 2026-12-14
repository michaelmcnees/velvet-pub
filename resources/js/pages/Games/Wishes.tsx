import { Head, Link, router } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Answer = 'yes' | 'maybe' | 'no';

interface Wish {
    id: number;
    category: string;
    text: string;
    mine: boolean;
    answer: Answer | null;
}

const choices: { answer: Answer; label: string; style: string }[] = [
    { answer: 'yes', label: 'Yes', style: 'satin-rose text-night font-semibold' },
    { answer: 'maybe', label: 'Maybe', style: 'border border-rose/60 text-rose' },
    { answer: 'no', label: 'No', style: 'border border-plum-700 text-mauve' },
];

export default function Wishes({ wishes }: { wishes: Wish[] }) {
    const [mode, setMode] = useState<'answer' | 'list'>(wishes.some((wish) => !wish.answer) ? 'answer' : 'list');
    const [skipped, setSkipped] = useState<number[]>([]);
    const [adding, setAdding] = useState({ category: '', text: '' });
    const categories = useMemo(() => [...new Set(wishes.map((wish) => wish.category))], [wishes]);
    const answered = wishes.filter((wish) => wish.answer).length;
    const next = wishes.find((wish) => !wish.answer && !skipped.includes(wish.id));

    const answer = (wish: Wish, value: Answer | '') =>
        router.post(
            '/together/games/wishes/answers',
            { wish_id: wish.id, answer: value },
            { preserveScroll: true, preserveState: true, only: ['wishes'] },
        );

    const add = (event: React.FormEvent) => {
        event.preventDefault();
        router.post('/together/games/wishes', adding, {
            preserveScroll: true,
            only: ['wishes'],
            onSuccess: () => setAdding({ category: adding.category, text: '' }),
        });
    };

    return (
        <AppLayout back="/together/games" title="Yes, no, maybe">
            <Head title="Yes, no, maybe" />
            <p className="-mt-3 max-w-xl text-base leading-relaxed text-mauve">
                Your answers are yours alone. Your partner only sees where you both said yes or maybe, never a no.
            </p>

            <div className="flex flex-wrap items-center gap-2">
                {(['answer', 'list'] as const).map((value) => (
                    <button
                        key={value}
                        type="button"
                        aria-pressed={mode === value}
                        onClick={() => setMode(value)}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                    >
                        {value === 'answer' ? 'Answer' : 'My answers'}
                    </button>
                ))}
                <span className="ml-auto text-sm text-mauve">
                    {answered} of {wishes.length}
                </span>
            </div>

            {mode === 'answer' &&
                (next ? (
                    <section className="flex min-h-[18rem] flex-col justify-between gap-6 velvet-surface rounded-[2rem] p-6">
                        <span className="text-xs font-semibold tracking-widest text-rose uppercase">
                            {next.category}
                        </span>
                        <p className="font-serif text-4xl leading-tight text-blush">{next.text}</p>
                        <div className="flex flex-col gap-2">
                            <div className="grid grid-cols-3 gap-2">
                                {choices.map((choice) => (
                                    <button
                                        key={choice.answer}
                                        type="button"
                                        onClick={() => answer(next, choice.answer)}
                                        className={`min-h-14 rounded-full text-base ${choice.style}`}
                                    >
                                        {choice.label}
                                    </button>
                                ))}
                            </div>
                            <button
                                type="button"
                                onClick={() => setSkipped([...skipped, next.id])}
                                className="min-h-11 text-sm text-mauve-dim hover:text-mauve"
                            >
                                Skip for now
                            </button>
                        </div>
                    </section>
                ) : (
                    <section className="flex flex-col gap-3 velvet-surface rounded-3xl p-6">
                        <p className="font-serif text-2xl text-blush">
                            {skipped.length > 0 ? 'Only the skipped ones are left.' : 'You have answered everything.'}
                        </p>
                        <div className="flex flex-wrap gap-4 text-sm">
                            <Link href="/together/games/wishes/matches" className="font-semibold text-rose">
                                See your matches
                            </Link>
                            {skipped.length > 0 && (
                                <button
                                    type="button"
                                    onClick={() => setSkipped([])}
                                    className="text-mauve hover:text-rose"
                                >
                                    Go back to skipped
                                </button>
                            )}
                        </div>
                    </section>
                ))}

            {mode === 'list' && (
                <div className="flex flex-col gap-6">
                    {categories.map((category) => (
                        <section key={category} className="flex flex-col gap-2">
                            <h2 className="font-serif text-2xl text-rose">{category}</h2>
                            <ul className="flex flex-col divide-y divide-plum-800">
                                {wishes
                                    .filter((wish) => wish.category === category)
                                    .map((wish) => (
                                        <li key={wish.id} className="flex flex-wrap items-center gap-3 py-2.5">
                                            <span className="min-w-0 flex-1 text-base text-blush">{wish.text}</span>
                                            <div className="flex gap-1">
                                                {choices.map((choice) => (
                                                    <button
                                                        key={choice.answer}
                                                        type="button"
                                                        aria-pressed={wish.answer === choice.answer}
                                                        onClick={() =>
                                                            answer(
                                                                wish,
                                                                wish.answer === choice.answer ? '' : choice.answer,
                                                            )
                                                        }
                                                        className="min-h-9 rounded-full border border-plum-700 px-3 text-xs text-mauve aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                                                    >
                                                        {choice.label}
                                                    </button>
                                                ))}
                                                {wish.mine && (
                                                    <button
                                                        type="button"
                                                        aria-label="Remove this idea"
                                                        onClick={() =>
                                                            router.delete(`/together/games/wishes/${wish.id}`, {
                                                                preserveScroll: true,
                                                                only: ['wishes'],
                                                            })
                                                        }
                                                        className="min-h-9 px-2 text-xs text-mauve-dim hover:text-danger"
                                                    >
                                                        ✕
                                                    </button>
                                                )}
                                            </div>
                                        </li>
                                    ))}
                            </ul>
                        </section>
                    ))}
                </div>
            )}

            <form onSubmit={add} className="flex flex-col gap-3 velvet-surface rounded-3xl p-5">
                <h2 className="font-serif text-2xl text-rose">Add your own idea</h2>
                <p className="-mt-2 text-sm text-mauve">
                    It goes on the list for both of you, without saying who added it or how you answered.
                </p>
                <div className="flex flex-wrap gap-2">
                    {categories.map((category) => (
                        <button
                            key={category}
                            type="button"
                            aria-pressed={adding.category === category}
                            onClick={() => setAdding({ ...adding, category })}
                            className="min-h-10 rounded-full border border-plum-700 px-4 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                        >
                            {category}
                        </button>
                    ))}
                </div>
                <div className="flex gap-2">
                    <input
                        value={adding.text}
                        onChange={(event) => setAdding({ ...adding, text: event.target.value })}
                        placeholder="Something you would like to try"
                        maxLength={200}
                        className="h-12 min-w-0 flex-1 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                    <button
                        type="submit"
                        disabled={!adding.category || !adding.text.trim()}
                        className="h-12 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-50"
                    >
                        Add
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
