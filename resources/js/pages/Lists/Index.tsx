import { Form, Head, Link } from '@inertiajs/react';
import CatalogueTabs from '../../components/CatalogueTabs';
import AppLayout from '../../layouts/AppLayout';
import type { ListCard } from '../../types';

interface Props {
    lists: ListCard[];
    favorites: ListCard;
}

export default function ListsIndex({ lists, favorites }: Props) {
    return (
        <AppLayout title="Browse" wide>
            <Head title="Lists" />
            <CatalogueTabs current="lists" />
            <p className="-mt-3 max-w-2xl text-base leading-relaxed text-mauve">
                Favorites and lists are yours alone. Nobody else sees what's on them.
            </p>

            <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
                <li>
                    <Card
                        href="/lists/favorites"
                        name="Favorites"
                        items={favorites.items}
                        coverId={favorites.cover_id}
                        heart
                    />
                </li>
                {lists.map((list) => (
                    <li key={list.id}>
                        <Card href={`/lists/${list.id}`} name={list.name} items={list.items} coverId={list.cover_id} />
                    </li>
                ))}
            </ul>

            <Form action="/lists" method="post" resetOnSuccess className="flex max-w-md gap-2">
                {({ errors, processing }) => (
                    <>
                        <label className="flex min-w-0 flex-1 flex-col gap-1">
                            <span className="sr-only">New list name</span>
                            <input
                                name="name"
                                required
                                maxLength={120}
                                placeholder="New list, like “Watch later”"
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
        </AppLayout>
    );
}

function Card({
    href,
    name,
    items,
    coverId,
    heart = false,
}: {
    href: string;
    name: string;
    items: number;
    coverId: number | null;
    heart?: boolean;
}) {
    return (
        <Link href={href} className="group flex flex-col gap-2">
            <span className="relative block aspect-[4/3] overflow-hidden rounded-2xl bg-plum-900 velvet-surface">
                {coverId ? (
                    <img
                        src={`/media/${coverId}/thumbnail`}
                        alt=""
                        loading="lazy"
                        className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                    />
                ) : (
                    <span className="flex size-full items-center justify-center font-serif text-4xl text-plum-600 italic">
                        {heart ? '♥' : name.charAt(0)}
                    </span>
                )}
                {heart && (
                    <span className="absolute top-2 left-2 flex size-8 items-center justify-center rounded-full bg-night/70 text-rose backdrop-blur">
                        ♥
                    </span>
                )}
            </span>
            <span className="flex flex-col">
                <span className="truncate font-serif text-lg text-blush italic">{name}</span>
                <span className="text-xs text-mauve-dim">
                    {items} {items === 1 ? 'item' : 'items'}
                </span>
            </span>
        </Link>
    );
}
