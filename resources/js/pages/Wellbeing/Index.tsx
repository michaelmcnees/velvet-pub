import { Head, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import { selfCheckGuides, sinceLastCheck } from '../../lib/selfChecks';
import type { SelfCheckStatus } from '../../types';

export default function WellbeingIndex({ checks }: { checks: SelfCheckStatus[] }) {
    return (
        <AppLayout back="/together" title="Wellbeing">
            <Head title="Wellbeing" />
            <p className="-mt-3 max-w-xl text-base leading-relaxed text-mauve">
                Guided monthly self-checks, so you get to know what’s normal for your body. Your checks and reminders
                are yours alone; your partner never sees them.
            </p>

            <ul className="flex flex-col gap-3">
                {checks.map((check) => {
                    const guide = selfCheckGuides[check.kind];

                    return (
                        <li key={check.kind}>
                            <Link
                                href={`/together/wellbeing/${check.kind}`}
                                className="flex flex-col gap-2 velvet-surface rounded-3xl p-5 hover:ring-1 hover:ring-rose/50"
                            >
                                <span className="flex items-center justify-between gap-3">
                                    <span className="font-serif text-3xl text-rose">{guide.title}</span>
                                    {check.due && (
                                        <span className="shrink-0 satin-rose rounded-full px-3 py-1 text-xs font-semibold text-night">
                                            Due
                                        </span>
                                    )}
                                </span>
                                <span className="text-sm leading-relaxed text-mauve">{guide.intro}</span>
                                <span className="text-xs text-mauve-dim">
                                    {sinceLastCheck(check.last_checked)}
                                    {check.remind ? ' · Monthly reminder on' : ''}
                                </span>
                            </Link>
                        </li>
                    );
                })}
            </ul>

            <Disclaimer />
        </AppLayout>
    );
}

export function Disclaimer() {
    return (
        <p className="max-w-xl text-xs leading-relaxed text-mauve-dim">
            This is general information to help you check yourself, not medical advice, and it can’t rule anything out.
            If you notice a change, or something worries you, see a doctor. Most changes aren’t cancer, but it’s always
            worth getting checked. In an emergency, call your local emergency number.
        </p>
    );
}
