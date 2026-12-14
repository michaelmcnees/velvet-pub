import { Head, Link, usePage } from '@inertiajs/react';
import DateCard from '../components/DateCard';
import DiaryCard from '../components/DiaryCard';
import Shelf from '../components/Shelf';
import AppLayout from '../layouts/AppLayout';
import { toyPhoto } from '../lib/toys';
import { selfCheckGuides, sinceLastCheck } from '../lib/selfChecks';
import type {
    DateNight,
    DiaryEntry,
    MediaFilters,
    MediaItem,
    PromptCard,
    SelfCheckStatus,
    ShelfCard,
    Toy,
} from '../types';

interface PartnerNews {
    id: number;
    name: string;
    answered: number;
    new_matches: number;
}

interface Props {
    dates: DateNight[];
    shelf: ShelfCard[];
    latest: MediaItem[];
    added: number;
    partners: PartnerNews[];
    unanswered: number;
    sales: Toy[];
    diary: DiaryEntry[];
    checks: SelfCheckStatus[];
    prompts: PromptCard[];
}

const quickActions = [
    { href: '/together/dates/create', label: 'Plan a date' },
    { href: '/together/diary/create', label: 'Write in the diary' },
    { href: '/together/games/cards', label: 'Prompt cards' },
    { href: '/together/games/dice', label: 'Roll the dice' },
    { href: '/together/games/wishes', label: 'Yes, no, maybe' },
    { href: '/together/toys', label: 'Toy box' },
];

const everything: MediaFilters = {
    show: '',
    sort: '',
    seed: '',
    q: '',
    rating: 0,
    shape: '',
    library: 0,
    folder: '',
    tag: 0,
    creator: 0,
    studio: 0,
    list: 0,
    liked: false,
    collection: 0,
    heat: '',
};

function greeting(): string {
    const hour = new Date().getHours();
    if (hour < 5 || hour >= 21) return 'Good night';
    if (hour < 12) return 'Good morning';
    if (hour < 17) return 'Good afternoon';
    return 'Good evening';
}

function money(cents: number | null, currency: string | null): string {
    if (cents === null) return '';
    try {
        return new Intl.NumberFormat(undefined, { style: 'currency', currency: currency ?? 'USD' }).format(cents / 100);
    } catch {
        return (cents / 100).toFixed(2);
    }
}

function Section({
    title,
    link,
    children,
}: {
    title: string;
    link?: { href: string; label: string };
    children: React.ReactNode;
}) {
    return (
        <section className="flex flex-col gap-3">
            <div className="flex items-end justify-between gap-4">
                <h2 className="font-serif text-3xl text-rose">{title}</h2>
                {link && (
                    <Link href={link.href} className="text-sm font-semibold text-rose">
                        {link.label}
                    </Link>
                )}
            </div>
            {children}
        </section>
    );
}

export default function Dashboard({
    dates,
    shelf,
    latest,
    added,
    partners,
    unanswered,
    sales,
    diary,
    checks,
    prompts,
}: Props) {
    const { auth } = usePage().props;
    const news = partners.filter((partner) => partner.answered > 0 || partner.new_matches > 0);

    return (
        <AppLayout title={`${greeting()}, ${auth.user?.name ?? ''}`} wide>
            <Head title="Home" />

            {dates.map((night) => (
                <DateCard key={night.id} night={night} />
            ))}

            <Section title="Together" link={{ href: '/together', label: 'Open' }}>
                <div className="flex flex-col gap-2">
                    <ul
                        scroll-region=""
                        className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-1 [scrollbar-width:none] lg:mx-0 lg:flex-wrap lg:px-0"
                    >
                        {quickActions.map((action) => (
                            <li key={action.href} className="shrink-0">
                                <Link
                                    href={action.href}
                                    className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-mauve hover:border-rose hover:text-blush"
                                >
                                    {action.label}
                                </Link>
                            </li>
                        ))}
                    </ul>
                    {prompts.map((card) => (
                        <Link
                            key={card.id}
                            href={`/together/games/cards?deck=${card.deck}`}
                            className="flex flex-col gap-1 velvet-surface rounded-3xl px-5 py-4"
                        >
                            <span className="text-xs tracking-wide text-mauve-dim uppercase">
                                Today’s card · {card.deck}
                            </span>
                            <span className="font-serif text-xl leading-snug text-blush italic">{card.text}</span>
                        </Link>
                    ))}
                    {news.map((partner) => (
                        <Link
                            key={partner.id}
                            href={`/together/games/wishes/matches?with=${partner.id}`}
                            className="flex items-center justify-between gap-3 velvet-surface rounded-3xl px-5 py-4"
                        >
                            <span className="text-base text-blush">
                                {partner.name} answered {partner.answered} in yes, no, maybe this week
                            </span>
                            {partner.new_matches > 0 && (
                                <span className="shrink-0 satin-rose rounded-full px-3 py-1 text-sm font-semibold text-night">
                                    {partner.new_matches} new {partner.new_matches === 1 ? 'match' : 'matches'}
                                </span>
                            )}
                        </Link>
                    ))}
                    {unanswered > 0 && (
                        <Link
                            href="/together/games/wishes"
                            className="velvet-surface rounded-3xl px-5 py-4 text-base text-mauve hover:text-blush"
                        >
                            {unanswered} {unanswered === 1 ? 'question is' : 'questions are'} waiting for your answer.
                        </Link>
                    )}
                </div>
            </Section>

            <Section title="Wellbeing" link={{ href: '/together/wellbeing', label: 'Open' }}>
                <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                    {checks.map((check) => (
                        <li key={check.kind}>
                            <Link
                                href={`/together/wellbeing/${check.kind}`}
                                className="flex items-center justify-between gap-3 velvet-surface rounded-3xl px-5 py-4"
                            >
                                <span className="flex min-w-0 flex-col">
                                    <span className="text-base text-blush">{selfCheckGuides[check.kind].title}</span>
                                    <span className="text-xs text-mauve-dim">{sinceLastCheck(check.last_checked)}</span>
                                </span>
                                {check.due && (
                                    <span className="shrink-0 satin-rose rounded-full px-3 py-1 text-sm font-semibold text-night">
                                        Due
                                    </span>
                                )}
                            </Link>
                        </li>
                    ))}
                </ul>
            </Section>

            {sales.length > 0 && (
                <Section title="Price drops" link={{ href: '/together/toys?wishlist=true', label: 'Wishlist' }}>
                    <ul className="flex flex-col gap-2">
                        {sales.map((toy) => {
                            const photo = toyPhoto(toy);

                            return (
                                <li key={toy.id}>
                                    <Link
                                        href={`/together/toys/${toy.id}`}
                                        className="flex items-center gap-4 velvet-surface rounded-3xl p-3"
                                    >
                                        <span className="size-14 shrink-0 overflow-hidden rounded-2xl bg-plum-900">
                                            {photo && <img src={photo} alt="" className="size-full object-cover" />}
                                        </span>
                                        <span className="min-w-0 flex-1 truncate font-serif text-xl text-blush">
                                            {toy.name}
                                        </span>
                                        <span className="flex shrink-0 flex-col items-end text-sm">
                                            <span className="font-semibold text-rose">
                                                {money(toy.price_cents, toy.currency)}
                                            </span>
                                            <span className="text-mauve-dim line-through">
                                                {money(toy.previous_price_cents, toy.currency)}
                                            </span>
                                        </span>
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </Section>
            )}

            <Section
                title={added > 0 ? `New this week · ${added.toLocaleString()}` : 'Latest'}
                link={{ href: '/library', label: 'See everything' }}
            >
                {latest.length === 0 ? (
                    <Link href="/library" className="velvet-surface rounded-3xl p-6 text-base text-mauve">
                        Nothing here yet. Open the library to get started.
                    </Link>
                ) : (
                    <ul
                        scroll-region=""
                        className="-mx-5 flex snap-x scroll-px-5 gap-2 overflow-x-auto px-5 pb-1 [scrollbar-width:none] lg:mx-0 lg:px-0"
                    >
                        {latest.map((item) => (
                            <li key={item.id} className="w-28 shrink-0 snap-start sm:w-36">
                                <Link
                                    href={`/media/${item.id}`}
                                    className="block aspect-[3/4] overflow-hidden rounded-xl bg-plum-900"
                                >
                                    <img
                                        src={`/media/${item.id}/thumbnail`}
                                        alt=""
                                        loading="lazy"
                                        className="size-full object-cover"
                                    />
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </Section>

            {shelf.length > 0 && (
                <Section title="Libraries">
                    <Shelf cards={shelf} filters={everything} libraries={[]} />
                </Section>
            )}

            {diary.length > 0 && (
                <Section title="From the diary" link={{ href: '/together/diary?whose=shared', label: 'All' }}>
                    <ul className="flex flex-col gap-3">
                        {diary.map((entry) => (
                            <li key={entry.id}>
                                <DiaryCard entry={entry} />
                            </li>
                        ))}
                    </ul>
                </Section>
            )}
        </AppLayout>
    );
}
