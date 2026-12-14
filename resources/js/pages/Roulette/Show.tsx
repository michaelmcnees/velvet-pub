import { Head, useForm } from '@inertiajs/react';
import Button from '../../components/Button';
import AppLayout from '../../layouts/AppLayout';
import type { Heat } from '../../types';

interface Choice {
    show: '' | 'photos' | 'videos';
    length: '' | 'short' | 'long';
    shape: '' | 'vertical' | 'horizontal' | 'square';
    heat: Heat;
}

const shows = [
    { value: '', label: 'Both' },
    { value: 'photos', label: 'Photos' },
    { value: 'videos', label: 'Videos' },
];

const lengths = [
    { value: '', label: 'Any length' },
    { value: 'short', label: 'Short clips' },
    { value: 'long', label: 'Long form' },
];

const shapes = [
    { value: '', label: 'Any shape' },
    { value: 'vertical', label: 'Vertical' },
    { value: 'horizontal', label: 'Horizontal' },
];

const heats = [
    { value: '', label: 'Anything' },
    { value: 'covered', label: 'Not nude' },
    { value: 'bare', label: 'Nude' },
    { value: 'explicit', label: 'Explicit' },
];

export default function RouletteShow({ choice }: { choice: Choice | null }) {
    const form = useForm<Choice>({
        show: choice?.show ?? '',
        length: choice?.length ?? '',
        shape: choice?.shape ?? '',
        heat: choice?.heat ?? '',
    });
    const photosOnly = form.data.show === 'photos';
    const long = !photosOnly && form.data.length === 'long';

    return (
        <AppLayout title="Roulette">
            <Head title="Roulette" />
            <p className="-mt-3 max-w-xl text-base leading-relaxed text-mauve">
                Choose a mood and Velvet plays a shuffled reel. Long form serves a single surprise instead. Your choice
                is remembered, so next time a tap on the V starts straight away. Hold the V to come back here.
            </p>

            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.post('/roulette');
                }}
                className="flex max-w-xl flex-col gap-6"
            >
                <Options
                    label="Show me"
                    value={form.data.show}
                    options={shows}
                    onChange={(value) => form.setData('show', value as Choice['show'])}
                />
                {!photosOnly && (
                    <Options
                        label="Videos"
                        value={form.data.length}
                        options={lengths}
                        onChange={(value) => form.setData('length', value as Choice['length'])}
                    />
                )}
                <Options
                    label="Shape"
                    value={form.data.shape}
                    options={shapes}
                    onChange={(value) => form.setData('shape', value as Choice['shape'])}
                />
                <Options
                    label="Heat"
                    value={form.data.heat}
                    options={heats}
                    onChange={(value) => form.setData('heat', value as Heat)}
                />
                <Button type="submit" disabled={form.processing} className="min-h-14 text-lg">
                    <span className="font-serif text-2xl italic">V</span>
                    {long ? 'Surprise me' : 'Spin'}
                </Button>
            </form>
        </AppLayout>
    );
}

function Options({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: string;
    options: { value: string; label: string }[];
    onChange: (value: string) => void;
}) {
    return (
        <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 text-xs font-semibold tracking-widest text-mauve-dim uppercase">{label}</legend>
            <div className="grid grid-cols-3 gap-2">
                {options.map((option) => (
                    <button
                        key={option.value}
                        type="button"
                        aria-pressed={value === option.value}
                        onClick={() => onChange(option.value)}
                        className="flex min-h-12 items-center justify-center rounded-2xl border border-plum-700 px-2 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                    >
                        {option.label}
                    </button>
                ))}
            </div>
        </fieldset>
    );
}
