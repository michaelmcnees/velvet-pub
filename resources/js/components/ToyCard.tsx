import { Link } from '@inertiajs/react';
import { kindLabels, lastUsed, price, recentlyDropped, toyPhoto } from '../lib/toys';
import type { Toy } from '../types';

export default function ToyCard({ toy }: { toy: Toy }) {
    const photo = toyPhoto(toy);

    return (
        <Link
            href={`/together/toys/${toy.id}`}
            className="group flex flex-col overflow-hidden velvet-surface rounded-3xl hover:ring-1 hover:ring-rose/50"
        >
            <span className="relative block aspect-square bg-plum-900">
                {photo ? (
                    <img src={photo} alt="" loading="lazy" className="size-full object-cover" />
                ) : (
                    <span className="flex size-full items-center justify-center font-serif text-5xl text-plum-700 italic">
                        {toy.name.charAt(0)}
                    </span>
                )}
                {toy.private && (
                    <span className="absolute top-2 left-2 rounded-full bg-night/75 px-2 py-0.5 text-xs text-mauve backdrop-blur">
                        Just you
                    </span>
                )}
            </span>
            <span className="flex flex-col gap-0.5 px-4 py-3">
                <span className="truncate font-serif text-xl text-blush">{toy.name}</span>
                <span className="truncate text-xs text-mauve">
                    {kindLabels[toy.kind] ?? toy.kind}
                    {toy.brand && ` · ${toy.brand}`}
                </span>
                {!toy.wishlist && <span className="text-xs text-mauve-dim">{lastUsed(toy.last_used_on)}</span>}
                {toy.wishlist && price(toy) && (
                    <span className="text-xs text-mauve">
                        {price(toy)}
                        {recentlyDropped(toy) && <span className="ml-1 font-semibold text-rose">· price drop</span>}
                    </span>
                )}
            </span>
        </Link>
    );
}
