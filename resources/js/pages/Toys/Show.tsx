import { Head, Link, router } from '@inertiajs/react';
import DiaryCard from '../../components/DiaryCard';
import AppLayout from '../../layouts/AppLayout';
import { careByMaterial, kindLabels, lastUsed, materialLabels, price, recentlyDropped, toyPhoto } from '../../lib/toys';
import type { DiaryEntry, Toy } from '../../types';

export default function ToyShow({ toy, entries, mine }: { toy: Toy; entries: DiaryEntry[]; mine: boolean }) {
    const photo = toyPhoto(toy);
    const care = toy.care_notes || (toy.material ? careByMaterial[toy.material] : '');

    const remove = () => {
        if (confirm(`Remove ${toy.name} from the toy box?`)) {
            router.delete(`/together/toys/${toy.id}`);
        }
    };

    const gotIt = () => router.post(`/together/toys/${toy.id}`, { ...editable(toy), wishlist: false });

    return (
        <AppLayout back="/together/toys" title={toy.name}>
            <Head title={toy.name} />
            <p className="-mt-3 text-sm text-mauve">
                <Link
                    href={toy.wishlist ? '/together/toys?wishlist=true' : '/together/toys'}
                    className="hover:text-rose"
                >
                    {toy.wishlist ? 'Wishlist' : 'Toy box'}
                </Link>{' '}
                · {kindLabels[toy.kind] ?? toy.kind}
                {toy.brand && ` · ${toy.brand}`}
                {toy.material && ` · ${materialLabels[toy.material] ?? toy.material}`}
                <span className="text-mauve-dim">
                    {' '}
                    · {mine ? 'added by you' : `added by ${toy.user?.name}`} · {toy.private ? 'just you' : 'shared'}
                </span>
            </p>

            <div className="grid gap-5 sm:grid-cols-[18rem_1fr]">
                {photo && (
                    <img
                        src={photo}
                        alt=""
                        className="aspect-square max-h-72 w-full rounded-3xl object-cover sm:max-h-none"
                    />
                )}
                <div className="flex flex-col gap-4">
                    {!toy.wishlist && (
                        <div className="flex flex-wrap items-center gap-3">
                            <span className="text-base text-blush">{lastUsed(toy.last_used_on)}</span>
                            {lastUsed(toy.last_used_on) !== 'Used today' && (
                                <button
                                    type="button"
                                    onClick={() =>
                                        router.post(`/together/toys/${toy.id}/uses`, {}, { preserveScroll: true })
                                    }
                                    className="min-h-11 satin-rose rounded-full px-5 text-sm font-semibold text-night"
                                >
                                    Mark used today
                                </button>
                            )}
                        </div>
                    )}
                    {care && (
                        <section className="flex flex-col gap-1 velvet-surface rounded-3xl p-5">
                            <h2 className="font-serif text-2xl text-rose">Care</h2>
                            <p className="text-base leading-relaxed whitespace-pre-line text-blush">{care}</p>
                            {!toy.care_notes && (
                                <p className="text-xs text-mauve-dim">General advice for this material.</p>
                            )}
                        </section>
                    )}
                    {toy.wishlist && price(toy) && (
                        <p className="text-base text-blush">
                            {price(toy)}
                            {recentlyDropped(toy) && (
                                <span className="ml-2 font-semibold text-rose">Price dropped</span>
                            )}
                            <span className="block text-xs text-mauve-dim">Checked at the shop every morning.</span>
                        </p>
                    )}
                    {toy.url && (
                        <a
                            href={toy.url}
                            target="_blank"
                            rel="noreferrer noopener"
                            className="self-start text-sm font-semibold text-rose hover:underline"
                        >
                            {toy.wishlist ? 'Where to buy it' : 'Product page'} ↗
                        </a>
                    )}
                    {mine && (
                        <div className="flex flex-wrap gap-2">
                            {toy.wishlist && (
                                <button
                                    type="button"
                                    onClick={gotIt}
                                    className="min-h-11 satin-rose rounded-full px-5 text-sm font-semibold text-night"
                                >
                                    We got it
                                </button>
                            )}
                            <Link
                                href={`/together/toys/${toy.id}/edit`}
                                className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-blush hover:border-rose"
                            >
                                Edit
                            </Link>
                            <button
                                type="button"
                                onClick={remove}
                                className="min-h-11 rounded-full px-5 text-sm font-medium text-mauve-dim hover:text-danger"
                            >
                                Remove
                            </button>
                        </div>
                    )}
                </div>
            </div>

            {entries.length > 0 && (
                <section className="flex flex-col gap-3">
                    <h2 className="font-serif text-2xl text-rose">In the diary</h2>
                    <ul className="flex flex-col gap-3">
                        {entries.map((entry) => (
                            <li key={entry.id}>
                                <DiaryCard entry={entry} />
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}

function editable(toy: Toy) {
    return {
        name: toy.name,
        kind: toy.kind,
        brand: toy.brand ?? '',
        material: toy.material ?? '',
        care_notes: toy.care_notes,
        url: toy.url ?? '',
        private: toy.private,
    };
}
