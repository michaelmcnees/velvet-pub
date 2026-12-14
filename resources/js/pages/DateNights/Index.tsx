import { Head, Link } from '@inertiajs/react';
import DateCard from '../../components/DateCard';
import AppLayout from '../../layouts/AppLayout';
import type { DateNight } from '../../types';

export default function DateNightsIndex({ upcoming, past }: { upcoming: DateNight[]; past: DateNight[] }) {
    return (
        <AppLayout back="/together" title="Date nights">
            <Head title="Date nights" />
            <Link
                href="/together/dates/create"
                className="self-start satin-rose rounded-full px-5 py-3 text-sm font-semibold text-night"
            >
                Plan a date night
            </Link>
            <section className="flex flex-col gap-3">
                <h2 className="font-serif text-3xl text-rose">Coming up</h2>
                {upcoming.length === 0 ? (
                    <p className="text-base text-mauve">Nothing planned yet.</p>
                ) : (
                    upcoming.map((night) => <DateCard key={night.id} night={night} />)
                )}
            </section>
            {past.length > 0 && (
                <section className="flex flex-col gap-3">
                    <h2 className="font-serif text-3xl text-rose">Before</h2>
                    {past.map((night) => (
                        <DateCard key={night.id} night={night} />
                    ))}
                </section>
            )}
        </AppLayout>
    );
}
