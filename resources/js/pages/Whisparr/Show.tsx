import { Deferred, Head, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import Copyable from '../../components/Copyable';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import type { Library } from '../../types';

interface Settings {
    url: string;
    has_key: boolean;
    library_id: number | null;
    root_folder: string;
    library_folder: string;
    quality_profile_id: number | null;
    webhook_path: string;
    has_stashdb_key: boolean;
}

interface StashTag {
    id: string;
    name: string;
    description: string;
    aliases: string[] | null;
}

interface Feed {
    id: number;
    name: string;
}

interface Connection {
    version: string;
    root_folders: { id: number; path: string }[] | null;
    quality_profiles: { id: number; name: string }[] | null;
    error?: string;
}

type Kind = 'scene' | 'performer' | 'studio';

interface Result {
    foreign_id: string;
    title: string;
    subtitle: string;
    image: string;
    date?: string;
    people?: string[];
    added: boolean;
}

interface Download {
    title: string;
    status: string;
    size: number;
    sizeleft: number;
    timeleft: string;
    errorMessage: string;
}

interface Props {
    settings: Settings | null;
    libraries: Pick<Library, 'id' | 'name' | 'path'>[];
    search: { q: string; kind: Kind; tag: string };
    connection?: Connection;
    downloads?: Download[];
    results?: { items: Result[]; error?: string };
    feeds?: Feed[];
    tags?: { items: StashTag[]; error?: string };
}

export default function WhisparrShow({
    settings,
    libraries,
    search,
    connection,
    downloads,
    results,
    feeds,
    tags,
}: Props) {
    const ready = Boolean(settings?.library_id && settings.root_folder && settings.quality_profile_id);

    return (
        <AppLayout title="Whisparr">
            <Head title="Whisparr" />
            <p className="-mt-3 max-w-2xl text-base leading-relaxed text-mauve">
                Ask Whisparr for scenes, performers or studios, and finished downloads land in Velvet with their title,
                studio and performers filled in.
            </p>

            {settings && (
                <Deferred data="connection" fallback={<p className="text-sm text-mauve-dim">Checking Whisparr…</p>}>
                    <ConnectionState connection={connection} />
                </Deferred>
            )}

            {settings && ready && (
                <>
                    <Requests search={search} results={results} />
                    <TagFeeds settings={settings} search={search} feeds={feeds} tags={tags} />
                    <Deferred data="downloads" fallback={<></>}>
                        <Downloads downloads={downloads ?? []} />
                    </Deferred>
                </>
            )}

            <SettingsForm settings={settings} libraries={libraries} connection={connection} />

            {settings && (
                <section className="flex max-w-2xl flex-col gap-3 velvet-surface rounded-3xl p-5">
                    <h2 className="font-serif text-2xl text-rose">Tell Whisparr about new downloads</h2>
                    <p className="text-sm leading-relaxed text-mauve">
                        In Whisparr, open Settings › Connect, add a Webhook, tick On File Import, On File Upgrade and On
                        Rename, and paste this URL.
                    </p>
                    <Copyable label="Webhook URL" value={`${window.location.origin}${settings.webhook_path}`} />
                    <p className="text-sm leading-relaxed text-mauve">
                        If Whisparr reaches Velvet by an internal address instead, such as a cluster service or the
                        server's IP, keep this path and swap the start for that address. Then add that host to Velvet's{' '}
                        <code className="text-blush">TRUSTED_HOSTS</code> setting, or Velvet turns the request away. The
                        webhook must not pass through a sign-in proxy: the secret in the path is its only key.
                    </p>
                    <Copyable label="Path" value={settings.webhook_path} />
                </section>
            )}
        </AppLayout>
    );
}

function ConnectionState({ connection }: { connection?: Connection }) {
    if (!connection) return null;
    if (connection.error) {
        return (
            <p role="alert" className="max-w-2xl rounded-2xl border border-danger/60 px-4 py-3 text-sm text-blush">
                {connection.error}
            </p>
        );
    }

    return (
        <p className="flex items-center gap-2 text-sm text-mauve">
            <span aria-hidden="true" className="size-2 rounded-full bg-rose" />
            Connected to Whisparr {connection.version}
        </p>
    );
}

function SettingsForm({
    settings,
    libraries,
    connection,
}: {
    settings: Settings | null;
    libraries: Pick<Library, 'id' | 'name' | 'path'>[];
    connection?: Connection;
}) {
    const form = useForm({
        url: settings?.url ?? '',
        api_key: '',
        stashdb_key: '',
        library_id: settings?.library_id ?? null,
        root_folder: settings?.root_folder ?? '',
        library_folder: settings?.library_folder ?? '',
        quality_profile_id: settings?.quality_profile_id ?? null,
    });
    const connected = connection && !connection.error;

    return (
        <form
            onSubmit={(event) => {
                event.preventDefault();
                form.put('/whisparr', {
                    preserveScroll: true,
                    onSuccess: () => form.setData({ ...form.data, api_key: '', stashdb_key: '' }),
                });
            }}
            className="flex max-w-2xl flex-col gap-4 velvet-surface rounded-3xl p-5"
        >
            <h2 className="font-serif text-2xl text-rose">Connection</h2>
            <Field
                label="Whisparr address"
                name="url"
                type="url"
                placeholder="http://whisparr.home.lan:6969"
                value={form.data.url}
                onChange={(event) => form.setData('url', event.target.value)}
                error={form.errors.url}
                required
            />
            <Field
                label={settings?.has_key ? 'API key (leave blank to keep the saved one)' : 'API key'}
                name="api_key"
                type="password"
                autoComplete="off"
                placeholder="From Whisparr's Settings › General"
                value={form.data.api_key}
                onChange={(event) => form.setData('api_key', event.target.value)}
                error={form.errors.api_key}
            />

            {connected && (
                <>
                    <Choice
                        label="Whisparr saves into"
                        value={form.data.root_folder}
                        onChange={(value) => form.setData('root_folder', value)}
                        options={(connection.root_folders ?? []).map((folder) => ({
                            value: folder.path,
                            label: folder.path,
                        }))}
                        empty="Choose a root folder"
                        error={form.errors.root_folder}
                    />
                    <Choice
                        label="Quality profile"
                        value={form.data.quality_profile_id ? String(form.data.quality_profile_id) : ''}
                        onChange={(value) => form.setData('quality_profile_id', value ? Number(value) : null)}
                        options={(connection.quality_profiles ?? []).map((profile) => ({
                            value: String(profile.id),
                            label: profile.name,
                        }))}
                        empty="Choose a profile"
                        error={form.errors.quality_profile_id}
                    />
                    <Choice
                        label="Which Velvet library is that folder in?"
                        value={form.data.library_id ? String(form.data.library_id) : ''}
                        onChange={(value) => form.setData('library_id', value ? Number(value) : null)}
                        options={libraries.map((library) => ({
                            value: String(library.id),
                            label: `${library.name} · ${library.path}`,
                        }))}
                        empty="Choose a library"
                        error={form.errors.library_id}
                    />
                    <Field
                        label="Folder inside that library (blank if it's the library itself)"
                        name="library_folder"
                        placeholder="Whisparr"
                        value={form.data.library_folder}
                        onChange={(event) => form.setData('library_folder', event.target.value)}
                        error={form.errors.library_folder}
                    />
                    <Field
                        label={
                            settings?.has_stashdb_key
                                ? 'StashDB API key (leave blank to keep the saved one)'
                                : 'StashDB API key (optional, for tag feeds)'
                        }
                        name="stashdb_key"
                        type="password"
                        autoComplete="off"
                        placeholder="From stashdb.org › your profile › API key"
                        value={form.data.stashdb_key}
                        onChange={(event) => form.setData('stashdb_key', event.target.value)}
                        error={form.errors.stashdb_key}
                    />
                    <p className="text-sm leading-relaxed text-mauve-dim">
                        Only general libraries are listed. Homemade libraries never connect to Whisparr.
                    </p>
                </>
            )}

            <div>
                <Button type="submit" disabled={form.processing}>
                    {settings ? 'Save' : 'Connect'}
                </Button>
            </div>
        </form>
    );
}

function Choice({
    label,
    value,
    onChange,
    options,
    empty,
    error,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
    options: { value: string; label: string }[];
    empty: string;
    error?: string;
}) {
    return (
        <label className="flex flex-col gap-2">
            <span className="text-sm font-medium text-mauve">{label}</span>
            <select
                value={value}
                onChange={(event) => onChange(event.target.value)}
                className="h-12 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush focus:border-rose focus:outline-none"
            >
                <option value="">{empty}</option>
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.label}
                    </option>
                ))}
            </select>
            {error && <span className="text-sm text-danger">{error}</span>}
        </label>
    );
}

const placeholders: Record<Kind, string> = {
    scene: 'Scene title or performer',
    performer: 'Performer name',
    studio: 'Studio name',
};

function Requests({ search, results }: { search: Props['search']; results?: Props['results'] }) {
    const [term, setTerm] = useState(search.q);
    const [requested, setRequested] = useState<string[]>([]);
    const find = (kind: string) =>
        router.get(
            '/whisparr',
            { q: term.trim(), kind, tag: search.tag || undefined },
            { preserveState: true, preserveScroll: true, replace: true },
        );

    const request = (result: Result) =>
        router.post(
            '/whisparr/requests',
            { kind: search.kind, foreign_id: result.foreign_id, name: result.title },
            { preserveScroll: true, onSuccess: () => setRequested((ids) => [...ids, result.foreign_id]) },
        );

    return (
        <section className="flex flex-col gap-4">
            <h2 className="font-serif text-2xl text-rose">Find something new</h2>
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    find(search.kind);
                }}
                className="flex max-w-2xl gap-2"
            >
                <label className="min-w-0 flex-1">
                    <span className="sr-only">Search Whisparr</span>
                    <input
                        type="search"
                        value={term}
                        onChange={(event) => setTerm(event.target.value)}
                        placeholder={placeholders[search.kind]}
                        className="min-h-11 w-full velvet-surface rounded-full border border-plum-700 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>
                <Button type="submit" className="min-h-11 px-5">
                    Search
                </Button>
            </form>
            <nav aria-label="Search for" className="flex gap-2">
                {(['scene', 'performer', 'studio'] as const).map((kind) => (
                    <button
                        key={kind}
                        type="button"
                        onClick={() => find(kind)}
                        aria-current={search.kind === kind ? 'page' : undefined}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve hover:border-rose aria-[current=page]:border-transparent aria-[current=page]:satin-rose aria-[current=page]:text-night"
                    >
                        {kind === 'scene' ? 'Scenes' : kind === 'performer' ? 'Performers' : 'Studios'}
                    </button>
                ))}
            </nav>

            {search.q && (
                <Deferred data="results" fallback={<p className="text-sm text-mauve-dim">Searching…</p>}>
                    <>
                        {results?.error && <p className="text-sm text-danger">{results.error}</p>}
                        {results && results.items.length === 0 && !results.error && (
                            <p className="text-sm text-mauve-dim">Whisparr found nothing for that.</p>
                        )}
                        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                            {results?.items.map((result) => {
                                const done = result.added || requested.includes(result.foreign_id);

                                return (
                                    <li
                                        key={result.foreign_id}
                                        className="flex flex-col gap-2 velvet-surface rounded-2xl p-2"
                                    >
                                        <span
                                            className={`block overflow-hidden rounded-xl bg-plum-900 ${search.kind === 'performer' ? 'aspect-[3/4]' : search.kind === 'studio' ? 'aspect-[2/1]' : 'aspect-video'}`}
                                        >
                                            {result.image && (
                                                <img
                                                    src={result.image}
                                                    alt=""
                                                    loading="lazy"
                                                    referrerPolicy="no-referrer"
                                                    className="size-full object-cover"
                                                />
                                            )}
                                        </span>
                                        <span className="line-clamp-2 px-1 text-sm font-medium text-blush">
                                            {result.title}
                                        </span>
                                        <span className="truncate px-1 text-xs text-mauve-dim">
                                            {[result.subtitle, result.date, result.people?.slice(0, 2).join(', ')]
                                                .filter(Boolean)
                                                .join(' · ')}
                                        </span>
                                        <button
                                            type="button"
                                            disabled={done}
                                            onClick={() => request(result)}
                                            className="mt-auto min-h-11 satin-rose rounded-full px-4 text-sm font-semibold text-night disabled:bg-none disabled:bg-plum-800 disabled:text-mauve"
                                        >
                                            {done
                                                ? search.kind === 'scene'
                                                    ? 'Requested'
                                                    : 'Watching'
                                                : search.kind === 'scene'
                                                  ? 'Request'
                                                  : 'Watch for scenes'}
                                        </button>
                                    </li>
                                );
                            })}
                        </ul>
                    </>
                </Deferred>
            )}
        </section>
    );
}

function Downloads({ downloads }: { downloads: Download[] }) {
    if (downloads.length === 0) return null;

    return (
        <section className="flex max-w-2xl flex-col gap-3">
            <h2 className="font-serif text-2xl text-rose">Downloading</h2>
            <ul className="flex flex-col gap-2">
                {downloads.map((download, index) => {
                    const done = download.size > 0 ? 1 - download.sizeleft / download.size : 0;

                    return (
                        <li
                            key={`${download.title}-${index}`}
                            className="flex flex-col gap-2 velvet-surface rounded-2xl px-4 py-3"
                        >
                            <div className="flex items-center gap-3 text-sm">
                                <span className="min-w-0 flex-1 truncate text-blush">{download.title}</span>
                                <span className="shrink-0 text-mauve-dim">
                                    {download.errorMessage ? 'Problem' : download.timeleft || download.status}
                                </span>
                            </div>
                            <div className="h-1 overflow-hidden rounded-full bg-plum-800" aria-hidden="true">
                                <div className="h-full satin-rose" style={{ width: `${Math.round(done * 100)}%` }} />
                            </div>
                            {download.errorMessage && <p className="text-xs text-danger">{download.errorMessage}</p>}
                        </li>
                    );
                })}
            </ul>
        </section>
    );
}

function TagFeeds({
    settings,
    search,
    feeds,
    tags,
}: {
    settings: Settings;
    search: Props['search'];
    feeds?: Feed[];
    tags?: Props['tags'];
}) {
    const [term, setTerm] = useState(search.tag || 'vertical');
    const [followed, setFollowed] = useState<string[]>([]);
    const find = () =>
        router.get(
            '/whisparr',
            { q: search.q || undefined, kind: search.kind, tag: term.trim() },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    const follow = (tag: StashTag) =>
        router.post(
            '/whisparr/feeds',
            { tag_id: tag.id, tag_name: tag.name },
            { preserveScroll: true, onSuccess: () => setFollowed((ids) => [...ids, tag.id]) },
        );
    const stop = (feed: Feed) => router.delete(`/whisparr/feeds/${feed.id}`, { preserveScroll: true });

    return (
        <section className="flex max-w-2xl flex-col gap-4 velvet-surface rounded-3xl p-5">
            <h2 className="font-serif text-2xl text-rose">Follow a tag</h2>
            <p className="text-sm leading-relaxed text-mauve">
                Whisparr can grab new scenes that carry a StashDB tag, such as vertical video, checking every hour. Only
                scenes tagged on StashDB are found, so following studios that shoot vertical catches the rest.
            </p>
            {!settings.has_stashdb_key ? (
                <p className="text-sm leading-relaxed text-mauve-dim">
                    Add your StashDB API key in Connection below to look tags up.
                </p>
            ) : (
                <>
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            find();
                        }}
                        className="flex gap-2"
                    >
                        <label className="min-w-0 flex-1">
                            <span className="sr-only">StashDB tag</span>
                            <input
                                type="search"
                                value={term}
                                onChange={(event) => setTerm(event.target.value)}
                                placeholder="Tag name"
                                className="min-h-11 w-full rounded-full border border-plum-700 bg-plum-950 px-5 text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                            />
                        </label>
                        <Button type="submit" className="min-h-11 px-5">
                            Find tags
                        </Button>
                    </form>
                    {search.tag && (
                        <Deferred data="tags" fallback={<p className="text-sm text-mauve-dim">Asking StashDB…</p>}>
                            <>
                                {tags?.error && <p className="text-sm text-danger">{tags.error}</p>}
                                {tags && tags.items.length === 0 && !tags.error && (
                                    <p className="text-sm text-mauve-dim">StashDB has no tag like that.</p>
                                )}
                                <ul className="flex flex-col gap-2">
                                    {tags?.items.map((tag) => {
                                        const done =
                                            followed.includes(tag.id) ||
                                            (feeds ?? []).some((feed) => feed.name === tag.name);

                                        return (
                                            <li
                                                key={tag.id}
                                                className="flex items-center gap-3 rounded-2xl border border-plum-800 p-3"
                                            >
                                                <span className="flex min-w-0 flex-1 flex-col">
                                                    <span className="text-sm font-medium text-blush">{tag.name}</span>
                                                    {tag.description && (
                                                        <span className="line-clamp-2 text-xs text-mauve-dim">
                                                            {tag.description}
                                                        </span>
                                                    )}
                                                </span>
                                                <button
                                                    type="button"
                                                    disabled={done}
                                                    onClick={() => follow(tag)}
                                                    className="min-h-11 shrink-0 satin-rose rounded-full px-4 text-sm font-semibold text-night disabled:bg-none disabled:bg-plum-800 disabled:text-mauve"
                                                >
                                                    {done ? 'Following' : 'Follow'}
                                                </button>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </>
                        </Deferred>
                    )}
                </>
            )}
            <Deferred data="feeds" fallback={<></>}>
                <>
                    {feeds && feeds.length > 0 && (
                        <div className="flex flex-col gap-2">
                            <span className="text-xs font-semibold tracking-widest text-mauve-dim uppercase">
                                Following
                            </span>
                            <ul className="flex flex-wrap gap-2">
                                {feeds.map((feed) => (
                                    <li
                                        key={feed.id}
                                        className="flex min-h-11 items-center gap-2 rounded-full border border-plum-700 pr-1 pl-4 text-sm text-blush"
                                    >
                                        {feed.name}
                                        <button
                                            type="button"
                                            onClick={() => stop(feed)}
                                            aria-label={`Stop following ${feed.name}`}
                                            className="flex size-9 items-center justify-center rounded-full text-mauve hover:text-rose"
                                        >
                                            ×
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </>
            </Deferred>
        </section>
    );
}
