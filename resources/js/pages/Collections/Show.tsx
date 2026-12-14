import { Form, Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import FilterBar from '../../components/FilterBar';
import MediaGrid from '../../components/MediaGrid';
import AppLayout from '../../layouts/AppLayout';
import type { Collection, CursorPage, MediaFilters, MediaItem, SharePermission } from '../../types';

interface Props {
    collection: Collection;
    filters: MediaFilters;
    can: { contribute: boolean; manage: boolean; own: boolean };
    people: { id: number; name: string }[];
    items: CursorPage<MediaItem>;
}

const permissions: { value: SharePermission | ''; label: string }[] = [
    { value: '', label: 'Not shared' },
    { value: 'view', label: 'Can view' },
    { value: 'contribute', label: 'Can add and remove' },
    { value: 'manage', label: 'Can also rename' },
];

export default function CollectionShow({ collection, filters, can, people, items }: Props) {
    const [panel, setPanel] = useState<'edit' | 'share' | null>(null);
    const smart = collection.smart_filters !== null;

    return (
        <AppLayout title={collection.name} wide>
            <Head title={collection.name} />

            <div className="-mt-4 flex flex-col gap-3">
                <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
                    <Link href="/collections" className="text-mauve-dim hover:text-rose">
                        ← Collections
                    </Link>
                    {!can.own && collection.owner && <span className="text-mauve">From {collection.owner.name}</span>}
                    {smart && <span className="text-rose">Smart collection · fills itself from saved filters</span>}
                    {can.manage && (
                        <button
                            type="button"
                            onClick={() => setPanel(panel === 'edit' ? null : 'edit')}
                            className="text-mauve-dim hover:text-rose"
                        >
                            Edit
                        </button>
                    )}
                    {can.own && (
                        <>
                            <button
                                type="button"
                                onClick={() => setPanel(panel === 'share' ? null : 'share')}
                                className="text-mauve-dim hover:text-rose"
                            >
                                Share
                                {collection.shares && collection.shares.length > 0
                                    ? ` · ${collection.shares.length}`
                                    : ''}
                            </button>
                            <button
                                type="button"
                                onClick={() =>
                                    confirm(
                                        `Delete “${collection.name}”? The photos and videos stay in your library.`,
                                    ) && router.delete(`/collections/${collection.id}`)
                                }
                                className="text-mauve-dim hover:text-danger"
                            >
                                Delete
                            </button>
                        </>
                    )}
                </div>
                {collection.description && (
                    <p className="max-w-3xl text-base leading-relaxed text-mauve">{collection.description}</p>
                )}
            </div>

            {panel === 'edit' && (
                <Form
                    action={`/collections/${collection.id}`}
                    method="put"
                    onSuccess={() => setPanel(null)}
                    className="flex max-w-lg flex-col gap-3 velvet-surface rounded-3xl p-5"
                >
                    <input
                        name="name"
                        defaultValue={collection.name}
                        required
                        maxLength={120}
                        aria-label="Name"
                        className="min-h-11 rounded-full border border-plum-700 bg-plum-950 px-5 text-base text-blush focus:border-rose focus:outline-none"
                    />
                    <textarea
                        name="description"
                        defaultValue={collection.description ?? ''}
                        rows={3}
                        placeholder="What's this collection about?"
                        aria-label="Description"
                        className="rounded-2xl border border-plum-700 bg-plum-950 px-5 py-3 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                    <button type="submit" className="min-h-11 satin-rose rounded-full text-sm font-semibold text-night">
                        Save
                    </button>
                </Form>
            )}

            {panel === 'share' && <SharePanel collection={collection} people={people} onDone={() => setPanel(null)} />}

            <FilterBar filters={filters} fixed={['collection']} placeholder={`Search ${collection.name}`} />
            <MediaGrid
                items={items}
                filters={smart ? filters : { ...filters, collection: collection.id }}
                empty={
                    smart
                        ? 'Nothing matches these saved filters yet.'
                        : 'Nothing here yet. Use Select on any grid, or the bookmark button in the viewer, to add photos and videos.'
                }
            />
        </AppLayout>
    );
}

function SharePanel({
    collection,
    people,
    onDone,
}: {
    collection: Collection;
    people: { id: number; name: string }[];
    onDone: () => void;
}) {
    const [choices, setChoices] = useState<Record<number, SharePermission | ''>>(() =>
        Object.fromEntries(
            people.map((person) => [
                person.id,
                collection.shares?.find((share) => share.user_id === person.id)?.permission ?? '',
            ]),
        ),
    );

    const save = () => {
        const shares = Object.entries(choices)
            .filter(([, permission]) => permission !== '')
            .map(([user_id, permission]) => ({ user_id: Number(user_id), permission }));
        router.put(`/collections/${collection.id}/shares`, { shares }, { preserveScroll: true, onSuccess: onDone });
    };

    return (
        <div className="flex max-w-lg flex-col gap-3 velvet-surface rounded-3xl p-5">
            <h2 className="font-serif text-xl text-rose italic">Share “{collection.name}”</h2>
            {people.length === 0 ? (
                <p className="text-sm text-mauve">Nobody else has an account yet. Add people from the People page.</p>
            ) : (
                <ul className="flex flex-col gap-2">
                    {people.map((person) => (
                        <li key={person.id} className="flex items-center justify-between gap-3">
                            <span className="text-base text-blush">{person.name}</span>
                            <select
                                value={choices[person.id]}
                                onChange={(event) =>
                                    setChoices({ ...choices, [person.id]: event.target.value as SharePermission | '' })
                                }
                                aria-label={`Sharing with ${person.name}`}
                                className="min-h-11 rounded-full border border-plum-700 bg-plum-900 px-4 text-sm text-blush focus:border-rose focus:outline-none"
                            >
                                {permissions.map((permission) => (
                                    <option key={permission.value} value={permission.value}>
                                        {permission.label}
                                    </option>
                                ))}
                            </select>
                        </li>
                    ))}
                </ul>
            )}
            <button
                type="button"
                onClick={save}
                className="min-h-11 satin-rose rounded-full text-sm font-semibold text-night"
            >
                Save sharing
            </button>
        </div>
    );
}
