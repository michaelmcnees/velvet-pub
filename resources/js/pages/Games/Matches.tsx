import { Head, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

interface Match {
    id: number;
    category: string;
    text: string;
    both: boolean;
}

interface Props {
    partners: { id: number; name: string }[];
    partner: { id: number; name: string } | null;
    matches: Match[];
    theirs: number;
}

function MatchList({ title, blurb, matches }: { title: string; blurb: string; matches: Match[] }) {
    if (matches.length === 0) return null;

    return (
        <section className="flex flex-col gap-3">
            <div>
                <h2 className="font-serif text-3xl text-rose">{title}</h2>
                <p className="text-sm text-mauve">{blurb}</p>
            </div>
            <ul className="flex flex-col gap-2">
                {matches.map((match) => (
                    <li key={match.id} className="flex flex-col velvet-surface rounded-2xl px-5 py-3">
                        <span className="text-xs font-semibold tracking-widest text-mauve uppercase">
                            {match.category}
                        </span>
                        <span className="font-serif text-xl text-blush">{match.text}</span>
                    </li>
                ))}
            </ul>
        </section>
    );
}

export default function Matches({ partners, partner, matches, theirs }: Props) {
    const both = matches.filter((match) => match.both);
    const talk = matches.filter((match) => !match.both);

    return (
        <AppLayout back="/together/games/wishes" title="Your matches">
            <Head title="Matches" />
            {!partner ? (
                <p className="velvet-surface rounded-3xl p-6 text-base text-mauve">
                    Matches need a second person in Velvet. Once your partner has an account and answers, they show up
                    here.
                </p>
            ) : (
                <>
                    {partners.length > 1 && (
                        <div className="flex flex-wrap gap-2">
                            {partners.map((p) => (
                                <Link
                                    key={p.id}
                                    href={`/together/games/wishes/matches?with=${p.id}`}
                                    aria-current={p.id === partner.id ? 'page' : undefined}
                                    className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm text-blush aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:font-semibold aria-[current=page]:text-night"
                                >
                                    {p.name}
                                </Link>
                            ))}
                        </div>
                    )}
                    <p className="-mt-1 max-w-xl text-base leading-relaxed text-mauve">
                        With {partner.name}. They have answered {theirs}. Only shared yeses and maybes appear here, so
                        neither of you sees the other&rsquo;s no.
                    </p>

                    {matches.length === 0 ? (
                        <Link
                            href="/together/games/wishes"
                            className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                        >
                            No matches yet. The more you both answer, the more you will find here. Keep answering.
                        </Link>
                    ) : (
                        <>
                            <MatchList title="You both said yes" blurb="Go for it." matches={both} />
                            <MatchList title="Worth a talk" blurb="At least one of you said maybe." matches={talk} />
                        </>
                    )}
                </>
            )}
        </AppLayout>
    );
}
