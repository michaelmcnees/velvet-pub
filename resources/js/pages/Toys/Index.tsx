import { Head, Link } from '@inertiajs/react';
import ToyCard from '../../components/ToyCard';
import AppLayout from '../../layouts/AppLayout';
import type { Toy } from '../../types';

export default function ToysIndex({ toys, search }: { toys: Toy[]; search: { wishlist: boolean } }) {
    const tab = (wishlist: boolean, label: string) => (
        <Link
            href={wishlist ? '/together/toys?wishlist=true' : '/together/toys'}
            aria-current={search.wishlist === wishlist ? 'page' : undefined}
            className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm text-blush aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:font-semibold aria-[current=page]:text-night"
        >
            {label}
        </Link>
    );

    return (
        <AppLayout back="/together" title="Toy box">
            <Head title="Toy box" />
            <div className="flex flex-wrap items-center gap-2">
                {tab(false, 'Collection')}
                {tab(true, 'Wishlist')}
                <Link
                    href={`/together/toys/create${search.wishlist ? '?wishlist=true' : ''}`}
                    className="ml-auto text-sm font-semibold text-rose"
                >
                    Add {search.wishlist ? 'a wish' : 'a toy'}
                </Link>
            </div>

            {toys.length === 0 ? (
                <Link
                    href={`/together/toys/create${search.wishlist ? '?wishlist=true' : ''}`}
                    className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve hover:text-blush"
                >
                    {search.wishlist
                        ? 'Nothing on the wishlist yet. Save something you have your eye on, with a link to where it is sold.'
                        : 'The toy box is empty. Add what you have, with a photo, what it is made of and how to care for it.'}
                </Link>
            ) : (
                <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                    {toys.map((toy) => (
                        <li key={toy.id}>
                            <ToyCard toy={toy} />
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
