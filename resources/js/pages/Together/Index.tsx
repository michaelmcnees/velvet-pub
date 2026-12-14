import { Head, Link } from '@inertiajs/react';
import DiaryCard from '../../components/DiaryCard';
import DateCard from '../../components/DateCard';
import ToyCard from '../../components/ToyCard';
import AppLayout from '../../layouts/AppLayout';
import type { DateNight, DiaryEntry, Toy } from '../../types';

export default function TogetherIndex({
    recent,
    toys,
    dates,
    diaryLocked,
}: {
    recent: DiaryEntry[];
    toys: Toy[];
    dates: DateNight[];
    diaryLocked: boolean;
}) {
    return (
        <AppLayout title="Together">
            <Head title="Together" />
            <p className="-mt-3 max-w-xl text-base leading-relaxed text-mauve">
                A corner for the two of you. Everything starts private, and you choose what to share.
            </p>

            <section className="flex flex-col gap-3">
                <div className="flex items-end justify-between gap-4">
                    <h2 className="font-serif text-3xl text-rose">Date nights</h2>
                    <div className="flex gap-4 text-sm">
                        <Link href="/together/dates" className="text-mauve hover:text-rose">
                            All
                        </Link>
                        <Link href="/together/dates/create" className="font-semibold text-rose">
                            Plan one
                        </Link>
                    </div>
                </div>
                {dates.length === 0 ? (
                    <Link
                        href="/together/dates/create"
                        className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                    >
                        Nothing planned. Pick a night, what to wear, which toys to bring, and ideas you both said yes
                        to.
                    </Link>
                ) : (
                    dates.map((night) => <DateCard key={night.id} night={night} />)
                )}
            </section>

            <section className="flex flex-col gap-3">
                <div className="flex items-end justify-between gap-4">
                    <h2 className="font-serif text-3xl text-rose">Diary</h2>
                    <div className="flex gap-4 text-sm">
                        <Link href="/together/diary" className="text-mauve hover:text-rose">
                            All entries
                        </Link>
                        <Link href="/together/diary/create" className="font-semibold text-rose">
                            Write
                        </Link>
                    </div>
                </div>
                {diaryLocked ? (
                    <Link
                        href="/together/diary"
                        className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                    >
                        Your diary is locked. Tap to enter your PIN.
                    </Link>
                ) : recent.length === 0 ? (
                    <Link
                        href="/together/diary/create"
                        className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                    >
                        Nothing written yet. Note down a night worth remembering: the mood, what made it, and the photos
                        or videos that go with it.
                    </Link>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {recent.map((entry) => (
                            <li key={entry.id}>
                                <DiaryCard entry={entry} />
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="flex flex-col gap-3">
                <div className="flex items-end justify-between gap-4">
                    <h2 className="font-serif text-3xl text-rose">Toy box</h2>
                    <div className="flex gap-4 text-sm">
                        <Link href="/together/toys?wishlist=true" className="text-mauve hover:text-rose">
                            Wishlist
                        </Link>
                        <Link href="/together/toys" className="font-semibold text-rose">
                            All toys
                        </Link>
                    </div>
                </div>
                {toys.length === 0 ? (
                    <Link
                        href="/together/toys/create"
                        className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                    >
                        Keep track of what you have, what it is made of, how to care for it, and when you last used it.
                    </Link>
                ) : (
                    <ul
                        scroll-region=""
                        className="-mx-4 flex snap-x scroll-px-4 gap-3 overflow-x-auto px-4 pb-1 [scrollbar-width:none] sm:mx-0 sm:px-0"
                    >
                        {toys.map((toy) => (
                            <li key={toy.id} className="w-40 shrink-0 snap-start">
                                <ToyCard toy={toy} />
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <Link
                href="/together/wellbeing"
                className="flex flex-col gap-1 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
            >
                <span className="font-serif text-3xl text-rose">Wellbeing</span>
                <span className="text-sm leading-relaxed text-mauve">
                    Guided monthly breast and testicle self-checks, with a private reminder. Only you see yours.
                </span>
            </Link>

            <Link
                href="/together/explore"
                className="flex flex-col gap-1 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
            >
                <span className="font-serif text-3xl text-rose">Explore</span>
                <span className="text-sm leading-relaxed text-mauve">
                    Positions and intimacy guides. Mark what you want to try; you only see the ones you both want.
                </span>
            </Link>

            <Link
                href="/together/games"
                className="flex flex-col gap-1 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
            >
                <span className="font-serif text-3xl text-rose">Games</span>
                <span className="text-sm leading-relaxed text-mauve">
                    Yes, no, maybe lists that only reveal what you both want, and dice for when you can&rsquo;t decide.
                </span>
            </Link>
        </AppLayout>
    );
}
