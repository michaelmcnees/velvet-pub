import { Deferred, Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import CatalogueTabs from '../../components/CatalogueTabs';
import RedgifsViewer, { GifGrid, isFollowing, toggleFollow } from '../../components/RedgifsViewer';
import AppLayout from '../../layouts/AppLayout';
import type { DiscoveredGif, DiscoverShelf, RedgifsFollow } from '../../types';

interface Props {
    kind: RedgifsFollow['kind'];
    name: string;
    follows: RedgifsFollow[];
    canSave: boolean;
    gifs?: DiscoverShelf<DiscoveredGif>;
}

const prefixes: Record<RedgifsFollow['kind'], string> = { creator: '@', tag: '#', niche: '✦ ' };

// Peek shows a profile, tag or niche's latest posts, to try it before following.
export default function Peek({ kind, name, follows, canSave, gifs }: Props) {
    const [playing, setPlaying] = useState<number | null>(null);
    const following = isFollowing(follows, kind, name);

    return (
        <AppLayout back="/following/discover" title="Browse" wide>
            <Head title={`${prefixes[kind]}${name}`} />
            <CatalogueTabs current="discover" />

            <div className="flex flex-wrap items-center gap-3">
                <h1 className="min-w-0 truncate font-serif text-3xl text-rose italic">
                    {prefixes[kind]}
                    {name}
                </h1>
                <button
                    type="button"
                    onClick={() => toggleFollow(follows, kind, name)}
                    className={`min-h-11 rounded-full px-5 text-sm font-semibold ${following ? 'border border-plum-700 text-mauve' : 'satin-rose text-night'}`}
                >
                    {following ? 'Following' : 'Follow'}
                </button>
                {following && (
                    <Link
                        href={`/following?follow=${following.id}`}
                        className="flex min-h-11 items-center px-2 text-sm text-mauve-dim hover:text-rose"
                    >
                        Open in your feed
                    </Link>
                )}
            </div>

            <Deferred data="gifs" fallback={<p className="text-sm text-mauve-dim">Loading…</p>}>
                {gifs?.failed ? (
                    <p className="text-sm text-mauve-dim">RedGIFs didn’t answer. Try again in a moment.</p>
                ) : gifs && gifs.items.length > 0 ? (
                    <>
                        <GifGrid gifs={gifs.items} onOpen={setPlaying} />
                        {playing !== null && (
                            <RedgifsViewer
                                gifs={gifs.items}
                                start={playing}
                                follows={follows}
                                canSave={canSave}
                                onClose={() => setPlaying(null)}
                            />
                        )}
                    </>
                ) : (
                    <p className="text-sm text-mauve-dim">Nothing posted here yet.</p>
                )}
            </Deferred>
        </AppLayout>
    );
}
