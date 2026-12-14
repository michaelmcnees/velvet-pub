import { useForm } from '@inertiajs/react';
import type { Explicitness, MediaItem } from '../types';
import ChipInput from './ChipInput';
import HeatPicker from './HeatPicker';
import StarPicker from './StarPicker';

export default function EditDetails({ item, onClose }: { item: MediaItem; onClose: () => void }) {
    const form = useForm({
        title: item.title ?? '',
        details: item.details ?? '',
        date: item.date ? item.date.slice(0, 10) : '',
        rating: item.rating ? Math.round(item.rating / 20) : 0,
        studio: item.studio?.name ?? '',
        creators: item.creators?.map((creator) => creator.name) ?? [],
        tags: item.tags?.map((tag) => tag.name) ?? [],
        explicitness: (item.explicitness_manual && item.explicitness ? item.explicitness : 'auto') as
            | Explicitness
            | 'auto',
    });

    const field =
        'min-h-11 w-full rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none';

    return (
        <div className="fixed inset-0 z-30 flex items-end justify-center bg-black/60 backdrop-blur-sm sm:items-center">
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put(`/media/${item.id}`, { preserveScroll: true, preserveState: true, onSuccess: onClose });
                }}
                className="flex max-h-[92dvh] w-full max-w-lg flex-col gap-4 overflow-y-auto velvet-surface rounded-t-3xl px-5 pt-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:rounded-3xl"
            >
                <div className="flex items-center justify-between">
                    <h2 className="font-serif text-2xl text-rose italic">Edit details</h2>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close"
                        className="flex size-11 items-center justify-center rounded-full text-mauve hover:bg-white/10"
                    >
                        ×
                    </button>
                </div>

                <label className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-mauve">Title</span>
                    <input
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        placeholder={item.path.split('/').pop()}
                        className={field}
                    />
                    {form.errors.title && <span className="text-sm text-danger">{form.errors.title}</span>}
                </label>

                <ChipInput
                    label="Creators"
                    kind="creators"
                    values={form.data.creators}
                    onChange={(creators) => form.setData('creators', creators)}
                    placeholder="Type a name and press Enter"
                />
                <ChipInput
                    label="Tags"
                    kind="tags"
                    values={form.data.tags}
                    onChange={(tags) => form.setData('tags', tags)}
                    placeholder="Add tags"
                />
                <ChipInput
                    label="Studio"
                    kind="studios"
                    values={form.data.studio ? [form.data.studio] : []}
                    onChange={(studios) => form.setData('studio', studios.at(-1) ?? '')}
                />

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <label className="flex flex-col gap-1.5">
                        <span className="text-sm font-medium text-mauve">Date</span>
                        <input
                            type="date"
                            value={form.data.date}
                            onChange={(event) => form.setData('date', event.target.value)}
                            className={field}
                        />
                        {form.errors.date && <span className="text-sm text-danger">{form.errors.date}</span>}
                    </label>
                    <div className="flex flex-col gap-1.5">
                        <span className="text-sm font-medium text-mauve">Rating</span>
                        <StarPicker value={form.data.rating} onChange={(stars) => form.setData('rating', stars)} />
                    </div>
                </div>

                <div className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-mauve">Heat</span>
                    <HeatPicker
                        value={form.data.explicitness}
                        detected={item.explicitness_manual ? null : item.explicitness}
                        onChange={(value) => form.setData('explicitness', value)}
                    />
                </div>

                <label className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-mauve">Notes</span>
                    <textarea
                        value={form.data.details}
                        onChange={(event) => form.setData('details', event.target.value)}
                        rows={3}
                        className={`${field} py-3`}
                    />
                </label>

                <button
                    type="submit"
                    disabled={form.processing}
                    className="min-h-12 satin-rose rounded-full text-base font-semibold text-night disabled:opacity-60"
                >
                    Save
                </button>
            </form>
        </div>
    );
}
