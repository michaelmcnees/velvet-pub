import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Card {
    id: number;
    deck: string;
    text: string;
    user_id: number | null;
}

const deckNames: Record<string, { name: string; blurb: string }> = {
    talk: { name: 'Talk', blurb: 'Questions to answer out loud' },
    tease: { name: 'Tease', blurb: 'Small dares, right now' },
    dream: { name: 'Dream', blurb: 'Plans and fantasies' },
};

function shuffle<T>(items: T[]): T[] {
    const copy = [...items];
    for (let i = copy.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [copy[i], copy[j]] = [copy[j], copy[i]];
    }
    return copy;
}

export default function Cards({
    cards,
    deck,
    decks,
    me,
}: {
    cards: Card[];
    deck: string;
    decks: string[];
    me: number;
}) {
    const [order, setOrder] = useState<Card[]>(cards);
    const [index, setIndex] = useState(0);
    const [text, setText] = useState('');

    useEffect(() => {
        setOrder(shuffle(cards));
        setIndex(0);
    }, [cards]);

    const card = order[index % Math.max(order.length, 1)];

    const add = (event: React.FormEvent) => {
        event.preventDefault();
        router.post(
            '/together/games/cards',
            { deck, text },
            { preserveScroll: true, only: ['cards'], onSuccess: () => setText('') },
        );
    };

    return (
        <AppLayout back="/together/games" title="Prompt cards">
            <Head title="Prompt cards" />
            <div className="flex flex-wrap gap-2">
                {decks.map((name) => (
                    <Link
                        key={name}
                        href={`/together/games/cards?deck=${name}`}
                        aria-current={name === deck ? 'page' : undefined}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm text-blush aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:font-semibold aria-[current=page]:text-night"
                    >
                        {deckNames[name]?.name ?? name}
                    </Link>
                ))}
            </div>

            {card ? (
                <button
                    type="button"
                    onClick={() => setIndex(index + 1)}
                    className="flex min-h-[20rem] flex-col justify-between gap-6 velvet-surface rounded-[2rem] p-7 text-left"
                >
                    <span className="text-xs font-semibold tracking-widest text-rose uppercase">
                        {deckNames[deck]?.blurb}
                    </span>
                    <span className="font-serif text-4xl leading-tight text-blush">{card.text}</span>
                    <span className="flex items-center justify-between text-sm text-mauve">
                        <span>
                            {(index % order.length) + 1} of {order.length}
                        </span>
                        <span className="font-semibold text-rose">Tap for the next card</span>
                    </span>
                </button>
            ) : (
                <p className="velvet-surface rounded-3xl p-6 text-mauve">
                    This deck is empty. Write the first card below.
                </p>
            )}

            {card && card.user_id === me && (
                <button
                    type="button"
                    onClick={() =>
                        router.delete(`/together/games/cards/${card.id}`, { preserveScroll: true, only: ['cards'] })
                    }
                    className="self-start text-sm text-mauve-dim hover:text-danger"
                >
                    Remove this card (you wrote it)
                </button>
            )}

            <form onSubmit={add} className="flex gap-2">
                <input
                    value={text}
                    onChange={(event) => setText(event.target.value)}
                    maxLength={300}
                    placeholder={`Write your own ${deckNames[deck]?.name.toLowerCase() ?? ''} card`}
                    className="h-12 min-w-0 flex-1 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                />
                <button
                    type="submit"
                    disabled={!text.trim()}
                    className="h-12 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-50"
                >
                    Add
                </button>
            </form>
        </AppLayout>
    );
}
