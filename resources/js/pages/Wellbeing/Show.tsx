import { Head, router, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import { formatDay } from '../../lib/format';
import { localToday, type SelfCheckKind, selfCheckGuides, sinceLastCheck } from '../../lib/selfChecks';
import type { SelfCheck, SelfCheckStatus } from '../../types';
import { Disclaimer } from './Index';

interface Props {
    kind: SelfCheckKind;
    status: SelfCheckStatus;
    history: SelfCheck[];
}

// Show guides one self-check a step at a time, then lets the person note that they did it.
export default function WellbeingShow({ kind, status, history }: Props) {
    const guide = selfCheckGuides[kind];
    const [step, setStep] = useState<number | null>(null);
    const form = useForm({ checked_on: localToday(), note: '' });
    const finished = step === guide.steps.length;

    return (
        <AppLayout back="/together/wellbeing" title={guide.title}>
            <Head title={guide.title} />

            {step === null ? (
                <section className="flex flex-col gap-4">
                    <p className="text-base leading-relaxed text-blush">{guide.intro}</p>
                    <p className="text-sm leading-relaxed text-mauve">{guide.when}</p>
                    <button
                        type="button"
                        onClick={() => setStep(0)}
                        className="min-h-12 satin-rose rounded-full px-6 text-base font-semibold text-night"
                    >
                        Start the guided check
                    </button>
                    <p className="text-xs text-mauve-dim">
                        {sinceLastCheck(status.last_checked)} · {guide.steps.length} steps, about{' '}
                        {Math.ceil(guide.steps.reduce((total, item) => total + (item.seconds ?? 0), 0) / 60)} minutes
                    </p>
                </section>
            ) : finished ? (
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post(`/together/wellbeing/${kind}/checks`, {
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset('note');
                                setStep(null);
                            },
                        });
                    }}
                    className="flex flex-col gap-3 velvet-surface rounded-3xl p-5"
                >
                    <h2 className="font-serif text-3xl text-rose">All done</h2>
                    <p className="text-sm leading-relaxed text-mauve">
                        Note it down so Velvet knows when the next one’s due. Add a note about anything you noticed, to
                        compare next time.
                    </p>
                    <label className="flex flex-col gap-1 text-sm text-mauve">
                        Note (only you see this)
                        <textarea
                            value={form.data.note}
                            onChange={(event) => form.setData('note', event.target.value)}
                            rows={3}
                            className="velvet-surface rounded-2xl border border-plum-700 px-4 py-3 text-base text-blush focus:border-rose focus:outline-none"
                        />
                    </label>
                    <div className="flex gap-2">
                        <button
                            type="button"
                            onClick={() => setStep(guide.steps.length - 1)}
                            className="min-h-11 rounded-full border border-plum-700 px-5 text-sm text-mauve"
                        >
                            Back
                        </button>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="min-h-11 flex-1 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                        >
                            I’ve checked
                        </button>
                    </div>
                </form>
            ) : (
                <Step
                    key={step}
                    index={step}
                    total={guide.steps.length}
                    title={guide.steps[step].title}
                    body={guide.steps[step].body}
                    seconds={guide.steps[step].seconds}
                    onBack={() => setStep(step === 0 ? null : step - 1)}
                    onNext={() => setStep(step + 1)}
                />
            )}

            <label className="flex min-h-11 items-center gap-3 velvet-surface rounded-3xl px-5 py-3 text-sm text-blush">
                <input
                    type="checkbox"
                    checked={status.remind}
                    onChange={(event) =>
                        router.put(
                            `/together/wellbeing/${kind}/reminder`,
                            { remind: event.target.checked },
                            { preserveScroll: true },
                        )
                    }
                    className="size-4 accent-rose"
                />
                Remind me on Home when a monthly check is due
            </label>

            <section className="flex flex-col gap-2">
                <h2 className="font-serif text-2xl text-rose">What’s normal</h2>
                <ul className="flex list-disc flex-col gap-1 pl-5 text-sm leading-relaxed text-mauve">
                    {guide.normal.map((line) => (
                        <li key={line}>{line}</li>
                    ))}
                </ul>
            </section>

            <section className="flex flex-col gap-2">
                <h2 className="font-serif text-2xl text-rose">See a doctor if you notice</h2>
                <ul className="flex list-disc flex-col gap-1 pl-5 text-sm leading-relaxed text-mauve">
                    {guide.seeADoctor.map((line) => (
                        <li key={line}>{line}</li>
                    ))}
                </ul>
                <p className="text-sm leading-relaxed text-mauve">
                    These are common and usually caused by something other than cancer, but getting them checked early
                    matters.
                </p>
            </section>

            {history.length > 0 && (
                <section className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl text-rose">Your checks</h2>
                    <ul className="flex flex-col gap-2">
                        {history.map((check) => (
                            <li key={check.id} className="flex items-start gap-3 velvet-surface rounded-2xl px-4 py-3">
                                <span className="min-w-0 flex-1">
                                    <span className="block text-sm text-blush">{formatDay(check.checked_on)}</span>
                                    {check.note && (
                                        <span className="block text-sm whitespace-pre-line text-mauve">
                                            {check.note}
                                        </span>
                                    )}
                                </span>
                                <button
                                    type="button"
                                    onClick={() =>
                                        router.delete(`/together/wellbeing/checks/${check.id}`, {
                                            preserveScroll: true,
                                        })
                                    }
                                    className="shrink-0 text-xs text-mauve-dim hover:text-danger"
                                >
                                    Remove
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <Disclaimer />
            <p className="text-xs text-mauve-dim">
                Adapted from{' '}
                <a href={guide.source.href} target="_blank" rel="noreferrer noopener" className="underline">
                    {guide.source.label}
                </a>{' '}
                (reviewed {guide.source.reviewed}), Crown copyright, under the{' '}
                <a
                    href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/"
                    target="_blank"
                    rel="noreferrer noopener"
                    className="underline"
                >
                    Open Government Licence v3.0
                </a>
                .
            </p>
        </AppLayout>
    );
}

function Step({
    index,
    total,
    title,
    body,
    seconds,
    onBack,
    onNext,
}: {
    index: number;
    total: number;
    title: string;
    body: string;
    seconds?: number;
    onBack: () => void;
    onNext: () => void;
}) {
    const [left, setLeft] = useState<number | null>(null);

    useEffect(() => {
        if (left === null || left <= 0) return;
        const timer = window.setTimeout(() => setLeft(left - 1), 1000);

        return () => window.clearTimeout(timer);
    }, [left]);

    return (
        <section className="flex flex-col gap-4 velvet-surface rounded-3xl p-5" aria-live="polite">
            <div className="flex gap-1" aria-hidden="true">
                {Array.from({ length: total }, (_, position) => (
                    <span
                        key={position}
                        className={`h-1 flex-1 rounded-full ${position <= index ? 'satin-rose' : 'bg-plum-800'}`}
                    />
                ))}
            </div>
            <p className="text-xs tracking-wide text-mauve-dim uppercase">
                Step {index + 1} of {total}
            </p>
            <h2 className="font-serif text-3xl text-rose">{title}</h2>
            <p className="text-base leading-relaxed text-blush">{body}</p>
            {seconds && (
                <button
                    type="button"
                    onClick={() => setLeft(seconds)}
                    className="self-start rounded-full border border-plum-700 px-4 py-2 text-sm text-mauve hover:border-rose"
                >
                    {left === null ? `Time me · ${seconds}s` : left > 0 ? `${left}s` : 'Time’s up'}
                </button>
            )}
            <div className="flex gap-2">
                <button
                    type="button"
                    onClick={onBack}
                    className="min-h-11 rounded-full border border-plum-700 px-5 text-sm text-mauve"
                >
                    Back
                </button>
                <button
                    type="button"
                    onClick={onNext}
                    className="min-h-11 flex-1 satin-rose rounded-full px-5 text-sm font-semibold text-night"
                >
                    {index + 1 === total ? 'Finish' : 'Next'}
                </button>
            </div>
        </section>
    );
}
