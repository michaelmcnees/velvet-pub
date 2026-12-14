import { Deferred, Head, Link, router } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import CatalogueTabs from '../../components/CatalogueTabs';
import RedgifsViewer, { GifGrid, isFollowing, redgifsImage, toggleFollow } from '../../components/RedgifsViewer';
import AppLayout from '../../layouts/AppLayout';
import type { DiscoveredGif, DiscoverShelf, RedgifsFollow } from '../../types';

interface Niche {
    id: string;
    name: string;
    posts: number;
    subscribers: number;
    image: string;
}

interface Creator {
    name: string;
    posts: number;
    followers: number;
    verified: boolean;
    image: string;
}

interface Tag {
    name: string;
    posts: number;
}

interface Props {
    query: string;
    follows: RedgifsFollow[];
    canSave: boolean;
    niches?: DiscoverShelf<Niche>;
    creators?: DiscoverShelf<Creator>;
    tags?: DiscoverShelf<Tag>;
    gifs?: DiscoverShelf<DiscoveredGif>;
}

const compact = new Intl.NumberFormat(undefined, { notation: 'compact', maximumFractionDigits: 1 });

export function count(value: number, noun: string) {
    return `${compact.format(value)} ${noun}`;
}

export function FollowButton({ following, onClick }: { following: boolean; onClick: () => void }) {
    return (
        <button
            type="button"
            onClick={(event) => {
                event.preventDefault();
                event.stopPropagation();
                onClick();
            }}
            className={`min-h-8 w-full rounded-full text-xs font-semibold ${following ? 'border border-plum-700 text-mauve' : 'satin-rose text-night'}`}
        >
            {following ? 'Following' : 'Follow'}
        </button>
    );
}

// Discover browses RedGIFs inside Velvet, to find niches and creators worth following.
export default function Discover({ query, follows, canSave, niches, creators, tags, gifs }: Props) {
    const [search, setSearch] = useState(query);
    const [playing, setPlaying] = useState<number | null>(null);

    return (
        <AppLayout back="/following" title="Browse" wide>
            <Head title="Discover" />
            <CatalogueTabs current="discover" />

            <form
                role="search"
                onSubmit={(event) => {
                    event.preventDefault();
                    router.get('/following/discover', search.trim() ? { q: search.trim() } : {});
                }}
                className="flex max-w-xl gap-2"
            >
                <label className="flex min-w-0 flex-1">
                    <span className="sr-only">Search RedGIFs</span>
                    <input
                        type="search"
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                        placeholder="Search niches, creators and tags"
                        className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>
                <button
                    type="submit"
                    className="min-h-11 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night"
                >
                    Search
                </button>
            </form>

            <Shelf title={query ? 'Niches' : 'Popular niches'} shelf={niches} empty={`No niches match “${query}”.`}>
                {(items: Niche[]) => (
                    <Row>
                        {items.map((niche) => (
                            <li key={niche.id} className="w-32 shrink-0 snap-start">
                                <Link
                                    href={`/following/discover/niche/${niche.id}`}
                                    className="relative block overflow-hidden rounded-2xl bg-plum-900"
                                >
                                    <img
                                        src={redgifsImage(niche.image)}
                                        alt=""
                                        loading="lazy"
                                        className="aspect-[3/4] w-full object-cover"
                                    />
                                    <span className="absolute inset-0 bg-gradient-to-t from-night via-night/30 to-transparent" />
                                    <span className="absolute inset-x-2 bottom-2 flex flex-col gap-1.5">
                                        <span className="line-clamp-2 font-serif text-sm text-blush italic">
                                            {niche.name}
                                        </span>
                                        <span className="text-[11px] text-mauve">
                                            {count(niche.subscribers, 'subscribers')}
                                        </span>
                                        <FollowButton
                                            following={!!isFollowing(follows, 'niche', niche.id)}
                                            onClick={() => toggleFollow(follows, 'niche', niche.id)}
                                        />
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </Row>
                )}
            </Shelf>

            <Shelf
                title={query ? 'Creators' : 'Trending creators'}
                shelf={creators}
                empty={`No creators found for “${query}”.`}
            >
                {(items: Creator[]) => (
                    <Row>
                        {items.map((creator) => (
                            <li key={creator.name} className="w-24 shrink-0 snap-start">
                                <Link
                                    href={`/following/discover/creator/${encodeURIComponent(creator.name)}`}
                                    className="flex flex-col items-center gap-1.5 text-center"
                                >
                                    <span className="satin-rose rounded-full p-[2px]">
                                        <span className="block size-20 overflow-hidden rounded-full border-2 border-night bg-plum-900">
                                            {creator.image && (
                                                <img
                                                    src={redgifsImage(creator.image)}
                                                    alt=""
                                                    loading="lazy"
                                                    className="size-full object-cover"
                                                />
                                            )}
                                        </span>
                                    </span>
                                    <span className="w-full truncate font-serif text-sm text-blush italic">
                                        @{creator.name}
                                        {creator.verified && (
                                            <span className="ml-0.5 text-rose" aria-label="verified">
                                                ✓
                                            </span>
                                        )}
                                    </span>
                                    <span className="text-[11px] text-mauve">
                                        {count(creator.followers, 'followers')}
                                    </span>
                                    <FollowButton
                                        following={!!isFollowing(follows, 'creator', creator.name)}
                                        onClick={() => toggleFollow(follows, 'creator', creator.name)}
                                    />
                                </Link>
                            </li>
                        ))}
                    </Row>
                )}
            </Shelf>

            <Shelf title={query ? 'Tags' : 'Popular tags this week'} shelf={tags} empty={`No tags match “${query}”.`}>
                {(items: Tag[]) => (
                    <ul className="flex flex-wrap gap-2">
                        {items.slice(0, 30).map((tag) => (
                            <li key={tag.name}>
                                <Link
                                    href={`/following/discover/tag/${encodeURIComponent(tag.name)}`}
                                    className="flex min-h-10 items-center gap-2 rounded-full border border-plum-700 px-4 text-sm text-mauve hover:border-rose hover:text-blush"
                                >
                                    #{tag.name}
                                    {tag.posts > 0 && (
                                        <span className="text-xs text-mauve-dim">{compact.format(tag.posts)}</span>
                                    )}
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </Shelf>

            <Shelf title={query ? `Top “${query}” posts` : 'Top this week'} shelf={gifs} empty="No posts to show.">
                {(items: DiscoveredGif[]) => (
                    <>
                        <GifGrid gifs={items} onOpen={setPlaying} />
                        {playing !== null && (
                            <RedgifsViewer
                                gifs={items}
                                start={playing}
                                follows={follows}
                                canSave={canSave}
                                onClose={() => setPlaying(null)}
                            />
                        )}
                    </>
                )}
            </Shelf>
        </AppLayout>
    );
}

function Row({ children }: { children: ReactNode }) {
    return (
        <ul
            scroll-region=""
            className="-mx-5 flex snap-x gap-3 overflow-x-auto px-5 pb-1 [scrollbar-width:none] lg:mx-0 lg:px-0"
        >
            {children}
        </ul>
    );
}

function Shelf<T>({
    title,
    shelf,
    empty,
    children,
}: {
    title: string;
    shelf?: DiscoverShelf<T>;
    empty: string;
    children: (items: T[]) => ReactNode;
}) {
    return (
        <section className="flex flex-col gap-2">
            <h2 className="font-serif text-xl text-rose italic">{title}</h2>
            <Deferred
                data={['niches', 'creators', 'tags', 'gifs']}
                fallback={<p className="text-sm text-mauve-dim">Loading…</p>}
            >
                {shelf?.failed ? (
                    <p className="text-sm text-mauve-dim">RedGIFs didn’t answer. Try again in a moment.</p>
                ) : shelf && shelf.items.length > 0 ? (
                    children(shelf.items)
                ) : (
                    <p className="text-sm text-mauve-dim">{empty}</p>
                )}
            </Deferred>
        </section>
    );
}
