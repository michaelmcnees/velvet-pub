import { Head, router, useForm, usePage } from '@inertiajs/react';
import ChipInput from '../../components/ChipInput';
import AppLayout from '../../layouts/AppLayout';
import type { Bookmark } from '../../types';

export default function BookmarkShow({
    bookmark,
    thumbnail,
    canDelete,
}: {
    bookmark: Bookmark;
    thumbnail: boolean;
    canDelete: boolean;
}) {
    const { user } = usePage().props.auth;
    const mine = bookmark.user_id === user?.id;
    const form = useForm({
        title: bookmark.title,
        notes: bookmark.notes ?? '',
        tags: (bookmark.tags ?? []).map((tag) => tag.name),
        creators: (bookmark.creators ?? []).map((creator) => creator.name),
        private: bookmark.private,
    });

    const save = (event: React.FormEvent) => {
        event.preventDefault();
        form.put(`/bookmarks/${bookmark.id}`, { preserveScroll: true });
    };

    const remove = () => {
        if (window.confirm('Remove this bookmark? The video itself is not affected.')) {
            router.delete(`/bookmarks/${bookmark.id}`);
        }
    };

    return (
        <AppLayout title={bookmark.title}>
            <Head title={bookmark.title} />

            {bookmark.embed_url ? (
                <div className="aspect-video overflow-hidden rounded-3xl bg-night">
                    <iframe
                        src={bookmark.embed_url}
                        title={bookmark.title}
                        allow="fullscreen; picture-in-picture; encrypted-media"
                        allowFullScreen
                        referrerPolicy="no-referrer"
                        sandbox="allow-scripts allow-same-origin allow-presentation allow-popups"
                        className="size-full"
                    />
                </div>
            ) : (
                <a
                    href={bookmark.url}
                    target="_blank"
                    rel="noreferrer noopener"
                    className="group relative block aspect-video overflow-hidden rounded-3xl bg-plum-900"
                >
                    {thumbnail && (
                        <img
                            src={`/bookmarks/${bookmark.id}/thumbnail`}
                            alt=""
                            className="size-full object-cover opacity-80 transition-opacity group-hover:opacity-100"
                        />
                    )}
                    <span className="absolute inset-0 flex items-center justify-center">
                        <span className="satin-rose rounded-full px-6 py-3 text-sm font-semibold text-night">
                            Watch on {bookmark.site} ↗
                        </span>
                    </span>
                </a>
            )}

            <p className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-mauve">
                <a href={bookmark.url} target="_blank" rel="noreferrer noopener" className="text-rose hover:underline">
                    Open on {bookmark.site} ↗
                </a>
                {!mine && bookmark.user && <span>Saved by {bookmark.user.name}</span>}
            </p>

            <form onSubmit={save} className="flex max-w-xl flex-col gap-4">
                <label className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-mauve">Title</span>
                    <input
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        required
                        className="min-h-11 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush focus:border-rose focus:outline-none"
                    />
                    {form.errors.title && <span className="text-sm text-danger">{form.errors.title}</span>}
                </label>
                <label className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-mauve">Notes</span>
                    <textarea
                        value={form.data.notes}
                        onChange={(event) => form.setData('notes', event.target.value)}
                        rows={4}
                        placeholder="Where it's from, why it's good, what to remember"
                        className="rounded-2xl border border-plum-700 bg-plum-950 px-4 py-3 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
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
                {mine && (
                    <label className="flex min-h-11 items-center gap-3 text-base text-blush">
                        <input
                            type="checkbox"
                            checked={!form.data.private}
                            onChange={(event) => form.setData('private', !event.target.checked)}
                            className="size-5 accent-rose"
                        />
                        Share with everyone in Velvet
                    </label>
                )}
                <div className="flex flex-wrap gap-2">
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="min-h-11 satin-rose rounded-full px-6 text-sm font-semibold text-night disabled:opacity-60"
                    >
                        Save
                    </button>
                    {canDelete && (
                        <button
                            type="button"
                            onClick={remove}
                            className="min-h-11 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800"
                        >
                            Remove bookmark
                        </button>
                    )}
                </div>
            </form>
        </AppLayout>
    );
}
