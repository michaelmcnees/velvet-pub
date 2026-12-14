import { Head, Link, useForm } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import type { DiaryEntry, MediaItem, Toy } from '../../types';

interface Props {
    entry: DiaryEntry | null;
    media: MediaItem[];
    toys: Toy[];
    moods: string[];
}

function today(): string {
    const now = new Date();
    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}

export default function DiaryEdit({ entry, media, toys, moods }: Props) {
    const form = useForm({
        happened_on: entry ? entry.happened_on.slice(0, 10) : today(),
        title: entry?.title ?? '',
        body: entry?.body ?? '',
        mood: entry?.mood ?? '',
        private: entry?.private ?? true,
        media_item_ids: media.map((item) => item.id),
        toy_ids: (entry?.toys ?? []).map((toy) => toy.id),
    });

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        if (entry) form.put(`/together/diary/${entry.id}`);
        else form.post('/together/diary');
    };

    return (
        <AppLayout back="/together/diary" title={entry ? 'Edit entry' : 'New entry'}>
            <Head title={entry ? 'Edit entry' : 'New entry'} />
            <form onSubmit={submit} className="flex max-w-2xl flex-col gap-5">
                <div className="grid gap-4 sm:grid-cols-[1fr_12rem]">
                    <Field
                        label="Title"
                        name="title"
                        placeholder="A night to remember"
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        error={form.errors.title}
                    />
                    <Field
                        label="Day"
                        name="happened_on"
                        type="date"
                        value={form.data.happened_on}
                        onChange={(event) => form.setData('happened_on', event.target.value)}
                        error={form.errors.happened_on}
                        required
                    />
                </div>

                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-sm font-medium text-mauve">Mood</legend>
                    <div className="flex flex-wrap gap-2">
                        {moods.map((mood) => (
                            <button
                                key={mood}
                                type="button"
                                aria-pressed={form.data.mood === mood}
                                onClick={() => form.setData('mood', form.data.mood === mood ? '' : mood)}
                                className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-blush capitalize aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                            >
                                {mood}
                            </button>
                        ))}
                    </div>
                </fieldset>

                <label className="flex flex-col gap-2">
                    <span className="text-sm font-medium text-mauve">What happened</span>
                    <textarea
                        value={form.data.body}
                        onChange={(event) => form.setData('body', event.target.value)}
                        rows={8}
                        placeholder="Where you were, what made it, what you'd do again"
                        className="rounded-2xl border border-plum-700 bg-plum-950 px-4 py-3 font-serif text-lg leading-relaxed text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                    {form.errors.body && <span className="text-sm text-danger">{form.errors.body}</span>}
                </label>

                {media.length > 0 && (
                    <fieldset className="flex flex-col gap-2">
                        <legend className="mb-2 text-sm font-medium text-mauve">Photos and videos</legend>
                        <ul className="flex flex-wrap gap-2">
                            {media.map((item) => {
                                const kept = form.data.media_item_ids.includes(item.id);

                                return (
                                    <li key={item.id}>
                                        <button
                                            type="button"
                                            aria-pressed={kept}
                                            aria-label={kept ? 'Remove from entry' : 'Keep in entry'}
                                            onClick={() =>
                                                form.setData(
                                                    'media_item_ids',
                                                    kept
                                                        ? form.data.media_item_ids.filter((id) => id !== item.id)
                                                        : [...form.data.media_item_ids, item.id],
                                                )
                                            }
                                            className="relative block size-20 overflow-hidden rounded-xl ring-2 ring-transparent aria-pressed:ring-rose"
                                        >
                                            <img
                                                src={`/media/${item.id}/thumbnail`}
                                                alt=""
                                                className={`size-full object-cover ${kept ? '' : 'grayscale'}`}
                                            />
                                        </button>
                                    </li>
                                );
                            })}
                        </ul>
                    </fieldset>
                )}
                <p className="-mt-2 text-sm text-mauve-dim">
                    To add photos or videos, pick them in any grid with Select, then choose Add to diary.
                </p>

                {toys.length > 0 && (
                    <fieldset className="flex flex-col gap-2">
                        <legend className="mb-2 text-sm font-medium text-mauve">Toys</legend>
                        <div className="flex flex-wrap gap-2">
                            {toys.map((toy) => {
                                const used = form.data.toy_ids.includes(toy.id);

                                return (
                                    <button
                                        key={toy.id}
                                        type="button"
                                        aria-pressed={used}
                                        onClick={() =>
                                            form.setData(
                                                'toy_ids',
                                                used
                                                    ? form.data.toy_ids.filter((id) => id !== toy.id)
                                                    : [...form.data.toy_ids, toy.id],
                                            )
                                        }
                                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                                    >
                                        {toy.name}
                                    </button>
                                );
                            })}
                        </div>
                    </fieldset>
                )}

                <label className="flex min-h-11 items-center gap-3 text-base text-blush">
                    <input
                        type="checkbox"
                        checked={!form.data.private}
                        onChange={(event) => form.setData('private', !event.target.checked)}
                        className="size-5 accent-rose"
                    />
                    Share with everyone in Velvet
                </label>

                <div className="flex items-center gap-4">
                    <Button type="submit" disabled={form.processing}>
                        {entry ? 'Save' : 'Add to diary'}
                    </Button>
                    <Link
                        href={entry ? `/together/diary/${entry.id}` : '/together'}
                        className="text-sm text-mauve hover:text-rose"
                    >
                        Cancel
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
