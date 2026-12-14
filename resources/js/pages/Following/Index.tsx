import { Deferred, Head, InfiniteScroll, Link, router, useForm } from '@inertiajs/react';
import CatalogueTabs from '../../components/CatalogueTabs';
import AppLayout from '../../layouts/AppLayout';
import type { CursorPage, RedgifsFollow, RedgifsPost } from '../../types';

export interface FollowingFilters {
    follow: number;
    shape: '' | 'vertical' | 'horizontal';
}

interface Suggestion {
    name: string;
    posts: number;
    cover: number;
}

interface Props {
    filters: FollowingFilters;
    follows: RedgifsFollow[];
    posts: CursorPage<RedgifsPost>;
    suggestions?: Suggestion[];
    canSave: boolean;
}

const prefixes: Record<RedgifsFollow['kind'], string> = { creator: '@', tag: '#', niche: '✦ ' };

const placeholders: Record<RedgifsFollow['kind'], string> = {
    creator: 'RedGIFs username or profile link',
    tag: 'A RedGIFs tag',
    niche: 'Niche name or link',
};

export function followingQuery(filters: FollowingFilters, extra: Record<string, string | number> = {}) {
    const params = new URLSearchParams();
    if (filters.follow) params.set('follow', String(filters.follow));
    if (filters.shape) params.set('shape', filters.shape);
    for (const [key, value] of Object.entries(extra)) params.set(key, String(value));
    const query = params.toString();

    return query ? `?${query}` : '';
}

export function duration(ms: number | null) {
    if (!ms) return '';
    const seconds = Math.round(ms / 1000);

    return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

const shapes: { value: FollowingFilters['shape']; label: string }[] = [
    { value: '', label: 'All' },
    { value: 'vertical', label: 'Vertical' },
    { value: 'horizontal', label: 'Horizontal' },
];

const pill =
    'flex min-h-11 shrink-0 items-center rounded-full border border-plum-700 px-4 text-sm font-medium text-mauve transition-colors hover:border-rose aria-[current=true]:border-transparent aria-[current=true]:satin-rose aria-[current=true]:text-night';

export default function FollowingIndex({ filters, follows, posts, suggestions }: Props) {
    const form = useForm({ kind: 'creator' as RedgifsFollow['kind'], name: '' });
    const selected = follows.find((follow) => follow.id === filters.follow);
    const go = (next: Partial<FollowingFilters>) =>
        router.get(`/following${followingQuery({ ...filters, ...next })}`, {}, { preserveScroll: true, replace: true });

    return (
        <AppLayout back="/collections" title="Browse" wide>
            <Head title="Following" />
            <CatalogueTabs current="following" />

            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.post('/following/follows', { preserveScroll: true, onSuccess: () => form.reset('name') });
                }}
                className="flex max-w-xl flex-col gap-1"
            >
                <div className="flex gap-2">
                    <select
                        aria-label="Follow a"
                        value={form.data.kind}
                        onChange={(event) => form.setData('kind', event.target.value as RedgifsFollow['kind'])}
                        className="min-h-11 shrink-0 rounded-full border border-plum-700 bg-plum-950 px-4 text-sm text-blush focus:border-rose focus:outline-none"
                    >
                        <option value="creator">Profile</option>
                        <option value="niche">Niche</option>
                        <option value="tag">Tag</option>
                    </select>
                    <label className="flex min-w-0 flex-1">
                        <span className="sr-only">{placeholders[form.data.kind]}</span>
                        <input
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                            required
                            placeholder={
                                form.data.kind === 'tag' ? 'A RedGIFs tag' : 'RedGIFs username or profile link'
                            }
                            className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                        />
                    </label>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="min-h-11 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-60"
                    >
                        Follow
                    </button>
                </div>
                {form.errors.name && <span className="px-5 text-sm text-danger">{form.errors.name}</span>}
            </form>

            {follows.length > 0 && (
                <div scroll-region="" className="-mx-5 flex gap-2 overflow-x-auto px-5 lg:mx-0 lg:flex-wrap lg:px-0">
                    <button type="button" aria-current={!selected} onClick={() => go({ follow: 0 })} className={pill}>
                        Everyone
                    </button>
                    {follows.map((follow) => (
                        <button
                            key={follow.id}
                            type="button"
                            aria-current={selected?.id === follow.id}
                            onClick={() => go({ follow: follow.id })}
                            className={pill}
                        >
                            {prefixes[follow.kind]}
                            {follow.name}
                        </button>
                    ))}
                </div>
            )}

            <Deferred data="suggestions" fallback={<></>}>
                <Suggestions suggestions={suggestions ?? []} />
            </Deferred>

            <div className="flex flex-wrap items-center gap-2">
                {shapes.map((shape) => (
                    <button
                        key={shape.label}
                        type="button"
                        aria-current={filters.shape === shape.value}
                        onClick={() => go({ shape: shape.value })}
                        className={pill}
                    >
                        {shape.label}
                    </button>
                ))}
                {posts.data.length > 0 && (
                    <Link
                        href={`/following/reel${followingQuery(filters)}`}
                        className="flex min-h-11 items-center px-3 text-sm text-mauve-dim hover:text-rose"
                    >
                        Play as reel
                    </Link>
                )}
                {selected && (
                    <span className="ml-auto flex items-center gap-2">
                        <label className="flex min-h-11 items-center gap-2 rounded-full px-3 text-sm text-mauve">
                            <input
                                type="checkbox"
                                checked={selected.auto_save}
                                onChange={(event) =>
                                    router.put(
                                        `/following/follows/${selected.id}`,
                                        { auto_save: event.target.checked },
                                        { preserveScroll: true },
                                    )
                                }
                                className="size-4 accent-rose"
                            />
                            Save new posts to the library
                        </label>
                        <button
                            type="button"
                            onClick={() =>
                                router.delete(`/following/follows/${selected.id}`, {
                                    onSuccess: () => go({ follow: 0 }),
                                })
                            }
                            className="min-h-11 rounded-full px-4 text-sm text-mauve-dim hover:text-danger"
                        >
                            Unfollow
                        </button>
                    </span>
                )}
            </div>

            {posts.data.length === 0 ? (
                <p className="velvet-surface rounded-3xl p-6 text-base leading-relaxed text-mauve">
                    {follows.length === 0 ? (
                        <>
                            Follow RedGIFs profiles, niches and tags to see their newest posts here. Velvet checks every
                            half hour and can save the ones you like into your library.{' '}
                            <Link href="/following/discover" className="text-rose hover:underline">
                                Discover niches and creators
                            </Link>
                        </>
                    ) : (
                        'Nothing here yet. New posts appear within a few minutes of following, then every half hour.'
                    )}
                </p>
            ) : (
                <InfiniteScroll
                    data="posts"
                    onlyNext
                    buffer={800}
                    className="grid grid-cols-3 gap-2 sm:grid-cols-4 lg:grid-cols-6"
                    loading={<p className="col-span-full py-6 text-center text-sm text-mauve">Loading more…</p>}
                >
                    {posts.data.map((post) => (
                        <Link
                            key={post.id}
                            href={`/following/posts/${post.id}${followingQuery(filters)}`}
                            className="group relative block aspect-[9/16] overflow-hidden rounded-2xl bg-plum-900"
                        >
                            <img
                                src={`/following/posts/${post.id}/thumbnail`}
                                alt={post.description ?? `@${post.user_name}`}
                                loading="lazy"
                                onError={(event) => (event.currentTarget.style.visibility = 'hidden')}
                                className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                            />
                            <span className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-1 bg-gradient-to-t from-night/80 to-transparent px-2 pt-8 pb-2">
                                <span className="truncate font-serif text-sm text-rose italic">@{post.user_name}</span>
                                <span className="shrink-0 text-xs text-blush/80">{duration(post.duration_ms)}</span>
                            </span>
                            {post.media_item_id && (
                                <span className="absolute top-2 right-2 rounded-full bg-night/70 px-2 py-0.5 text-xs text-rose backdrop-blur">
                                    Saved
                                </span>
                            )}
                        </Link>
                    ))}
                </InfiniteScroll>
            )}
        </AppLayout>
    );
}

// Suggestions are profiles that keep turning up in followed niches and tags, one tap to follow.
function Suggestions({ suggestions }: { suggestions: Suggestion[] }) {
    if (suggestions.length === 0) return null;

    return (
        <section aria-label="Creators to discover" className="flex flex-col gap-2">
            <h2 className="font-serif text-xl text-rose italic">Creators to discover</h2>
            <ul
                scroll-region=""
                className="-mx-5 flex snap-x gap-3 overflow-x-auto px-5 pb-1 [scrollbar-width:none] lg:mx-0 lg:px-0"
            >
                {suggestions.map((creator) => (
                    <li
                        key={creator.name}
                        className="relative w-28 shrink-0 snap-start overflow-hidden rounded-2xl bg-plum-900"
                    >
                        <img
                            src={`/following/posts/${creator.cover}/thumbnail`}
                            alt=""
                            loading="lazy"
                            className="aspect-[3/4] w-full object-cover"
                        />
                        <span className="absolute inset-0 bg-gradient-to-t from-night via-night/30 to-transparent" />
                        <span className="absolute inset-x-2 bottom-2 flex flex-col gap-1.5">
                            <span className="truncate font-serif text-sm text-blush italic">@{creator.name}</span>
                            <span className="text-[11px] text-mauve">{creator.posts} in your feed</span>
                            <button
                                type="button"
                                onClick={() =>
                                    router.post(
                                        '/following/follows',
                                        { kind: 'creator', name: creator.name },
                                        { preserveScroll: true },
                                    )
                                }
                                className="min-h-8 satin-rose rounded-full text-xs font-semibold text-night"
                            >
                                Follow
                            </button>
                        </span>
                    </li>
                ))}
            </ul>
        </section>
    );
}
