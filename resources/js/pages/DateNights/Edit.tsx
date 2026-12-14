import { Head, Link, useForm } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import type { DateNight, Toy, Wish } from '../../types';

function nextFriday(): string {
    const day = new Date();
    day.setDate(day.getDate() + ((5 - day.getDay() + 7) % 7 || 7));
    return `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, '0')}-${String(day.getDate()).padStart(2, '0')}`;
}

function Toggles<T extends { id: number }>({
    legend,
    hint,
    items,
    label,
    selected,
    onChange,
}: {
    legend: string;
    hint?: string;
    items: T[];
    label: (item: T) => string;
    selected: number[];
    onChange: (ids: number[]) => void;
}) {
    if (items.length === 0) return null;

    return (
        <fieldset className="flex flex-col gap-2">
            <legend className="mb-1 text-sm font-medium text-mauve">{legend}</legend>
            {hint && <p className="-mt-1 text-sm text-mauve-dim">{hint}</p>}
            <div className="flex flex-wrap gap-2">
                {items.map((item) => {
                    const on = selected.includes(item.id);

                    return (
                        <button
                            key={item.id}
                            type="button"
                            aria-pressed={on}
                            onClick={() =>
                                onChange(on ? selected.filter((id) => id !== item.id) : [...selected, item.id])
                            }
                            className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-left text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                        >
                            {label(item)}
                        </button>
                    );
                })}
            </div>
        </fieldset>
    );
}

export default function DateNightEdit({
    night,
    toys,
    wishes,
}: {
    night: DateNight | null;
    toys: Toy[];
    wishes: Wish[];
}) {
    const form = useForm({
        planned_on: night ? night.planned_on.slice(0, 10) : nextFriday(),
        title: night?.title ?? '',
        plan: night?.plan ?? '',
        outfit: night?.outfit ?? '',
        private: night?.private ?? true,
        toy_ids: (night?.toys ?? []).map((toy) => toy.id),
        wish_ids: (night?.wishes ?? []).map((wish) => wish.id),
    });

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        if (night) form.put(`/together/dates/${night.id}`);
        else form.post('/together/dates');
    };

    return (
        <AppLayout back="/together/dates" title={night ? 'Edit date night' : 'Plan a date night'}>
            <Head title="Date night" />
            <form onSubmit={submit} className="flex max-w-2xl flex-col gap-5">
                <div className="grid gap-4 sm:grid-cols-[1fr_12rem]">
                    <Field
                        label="What is it"
                        name="title"
                        placeholder="Dinner, then home early"
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        error={form.errors.title}
                        required
                    />
                    <Field
                        label="Day"
                        name="planned_on"
                        type="date"
                        value={form.data.planned_on}
                        onChange={(event) => form.setData('planned_on', event.target.value)}
                        error={form.errors.planned_on}
                        required
                    />
                </div>
                <label className="flex flex-col gap-2">
                    <span className="text-sm font-medium text-mauve">The plan</span>
                    <textarea
                        value={form.data.plan}
                        onChange={(event) => form.setData('plan', event.target.value)}
                        rows={5}
                        placeholder="Where you are going, what to set up, the playlist, the surprise"
                        className="rounded-2xl border border-plum-700 bg-plum-950 px-4 py-3 text-base leading-relaxed text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>
                <Field
                    label="What to wear"
                    name="outfit"
                    placeholder="The black lace set"
                    value={form.data.outfit}
                    onChange={(event) => form.setData('outfit', event.target.value)}
                    error={form.errors.outfit}
                />
                <Toggles
                    legend="Bring along"
                    items={toys}
                    label={(toy) => toy.name}
                    selected={form.data.toy_ids}
                    onChange={(ids) => form.setData('toy_ids', ids)}
                />
                <Toggles
                    legend="Ideas you both said yes or maybe to"
                    hint="From your yes, no, maybe matches."
                    items={wishes}
                    label={(wish) => wish.text}
                    selected={form.data.wish_ids}
                    onChange={(ids) => form.setData('wish_ids', ids)}
                />
                <label className="flex min-h-11 items-center gap-3 text-base text-blush">
                    <input
                        type="checkbox"
                        checked={!form.data.private}
                        onChange={(event) => form.setData('private', !event.target.checked)}
                        className="size-5 accent-rose"
                    />
                    Share with everyone in Velvet (leave off to keep it a surprise)
                </label>
                <div className="flex items-center gap-4">
                    <Button type="submit" disabled={form.processing}>
                        {night ? 'Save' : 'Plan it'}
                    </Button>
                    <Link
                        href={night ? `/together/dates/${night.id}` : '/together/dates'}
                        className="text-sm text-mauve hover:text-rose"
                    >
                        Cancel
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
