import { Form, Head, Link, usePage } from '@inertiajs/react';
import CatalogueTabs from '../../components/CatalogueTabs';
import AppLayout from '../../layouts/AppLayout';
import type { CollectionCard } from '../../types';

export default function CollectionsIndex({ collections }: { collections: CollectionCard[] }) {
    const { user } = usePage().props.auth;
    const mine = collections.filter((collection) => collection.owner_id === user?.id);
    const shared = collections.filter((collection) => collection.owner_id !== user?.id);

    return (
        <AppLayout title="Browse" wide>
            <Head title="Collections" />
            <CatalogueTabs current="collections" />

            <Form action="/collections" method="post" resetOnSuccess className="flex max-w-md gap-2">
                {({ errors, processing }) => (
                    <>
                        <label className="flex min-w-0 flex-1 flex-col gap-1">
                            <span className="sr-only">New collection name</span>
                            <input
                                name="name"
                                required
                                maxLength={120}
                                placeholder="New collection"
                                className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                            />
                            {errors.name && <span className="px-5 text-sm text-danger">{errors.name}</span>}
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="min-h-11 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                        >
                            Create
                        </button>
                    </>
                )}
            </Form>

            {collections.length === 0 && (
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    Collections are curated sets you can share. Make one here, add to it from any grid with Select, or
                    save a search as a smart collection that fills itself.
                </p>
            )}

            {mine.length > 0 && <Section title="Yours" collections={mine} />}
            {shared.length > 0 && <Section title="Shared with you" collections={shared} />}
        </AppLayout>
    );
}

function Section({ title, collections }: { title: string; collections: CollectionCard[] }) {
    return (
        <section className="flex flex-col gap-3">
            <h2 className="font-serif text-2xl text-rose italic">{title}</h2>
            <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
                {collections.map((collection) => (
                    <li key={collection.id}>
                        <Link href={`/collections/${collection.id}`} className="group flex flex-col gap-2">
                            <span className="relative block aspect-[4/3] overflow-hidden rounded-2xl bg-plum-900">
                                {collection.cover_id ? (
                                    <img
                                        src={`/media/${collection.cover_id}/thumbnail`}
                                        alt=""
                                        loading="lazy"
                                        className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                                    />
                                ) : (
                                    <span className="flex size-full items-center justify-center font-serif text-4xl text-plum-600 italic">
                                        {collection.name.charAt(0)}
                                    </span>
                                )}
                                {collection.smart && (
                                    <span className="absolute top-2 left-2 rounded-full bg-night/70 px-2.5 py-0.5 text-xs text-rose backdrop-blur">
                                        Smart
                                    </span>
                                )}
                            </span>
                            <span className="flex flex-col">
                                <span className="truncate font-serif text-lg text-blush italic">{collection.name}</span>
                                <span className="text-xs text-mauve-dim">
                                    {collection.items} {collection.items === 1 ? 'item' : 'items'}
                                    {title === 'Yours'
                                        ? collection.shared > 0 && ` · shared with ${collection.shared}`
                                        : ` · from ${collection.owner_name}`}
                                </span>
                            </span>
                        </Link>
                    </li>
                ))}
            </ul>
        </section>
    );
}
