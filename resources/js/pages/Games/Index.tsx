import { Head, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

export default function GamesIndex({ answered, total }: { answered: number; total: number }) {
    const games = [
        {
            href: '/together/games/wishes',
            title: 'Yes, no, maybe',
            blurb: 'Answer privately. You only ever see the things you both said yes to, never a no.',
            note: answered < total ? `${answered} of ${total} answered` : 'All answered',
        },
        {
            href: '/together/games/wishes/matches',
            title: 'Your matches',
            blurb: 'What you both want, and what is worth a conversation.',
            note: 'Mutual only',
        },
        {
            href: '/together/games/cards',
            title: 'Prompt cards',
            blurb: 'Questions to talk through, small dares, and plans to dream about. Add your own cards.',
            note: 'Talk · Tease · Dream',
        },
        {
            href: '/together/games/dice',
            title: 'Dice',
            blurb: 'One die for what, one for where. Write your own faces if you like.',
            note: 'Tap to roll',
        },
    ];

    return (
        <AppLayout back="/together" title="Games">
            <Head title="Games" />
            <ul className="grid gap-3 sm:grid-cols-2">
                {games.map((game) => (
                    <li key={game.href}>
                        <Link
                            href={game.href}
                            className="flex h-full flex-col gap-1 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
                        >
                            <span className="font-serif text-2xl text-blush">{game.title}</span>
                            <span className="text-sm leading-relaxed text-mauve">{game.blurb}</span>
                            <span className="mt-2 text-xs font-semibold tracking-widest text-rose uppercase">
                                {game.note}
                            </span>
                        </Link>
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}
