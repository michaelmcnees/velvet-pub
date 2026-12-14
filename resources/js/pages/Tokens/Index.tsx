import { Form, Head, router, usePage } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import Copyable from '../../components/Copyable';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/format';
import type { APIToken } from '../../types';

const addCommand = (endpoint: string, key: string) =>
    `claude mcp add --transport http velvet ${endpoint} --header "Authorization: Bearer ${key}"`;

export default function TokensIndex({ tokens }: { tokens: APIToken[] }) {
    const { flash } = usePage();
    const token = flash.token;
    const endpoint = `${window.location.origin}/api/mcp`;

    const revoke = (item: APIToken) => {
        if (window.confirm(`Disconnect ${item.name}? Anything using it stops working straight away.`)) {
            router.delete(`/account/tokens/${item.id}`, { preserveScroll: true });
        }
    };

    return (
        <AppLayout title="Connect Claude">
            <Head title="Connect Claude" />
            <p className="max-w-xl text-base leading-relaxed text-mauve">
                Give Claude a key so it can help organize your general libraries: find files missing a creator, merge
                look-alike names, sort folders and clear duplicates. Homemade libraries are never visible to it, and
                every change it makes can be undone.
            </p>

            {token && (
                <section className="flex max-w-xl flex-col gap-4 velvet-surface rounded-3xl border border-rose/50 p-5">
                    <h2 className="font-serif text-2xl text-rose">Your new key</h2>
                    <p className="text-sm text-mauve">
                        Copy it now. Velvet only keeps a fingerprint, so it can't show it again.
                    </p>
                    <Copyable label="Key" value={token} />
                    <Copyable label="Claude Code" value={addCommand(endpoint, token)} />
                    <Copyable label="Or, for apps that only take a URL" value={`${endpoint}/${token}`} />
                </section>
            )}

            <section className="flex max-w-xl flex-col gap-4 velvet-surface rounded-3xl p-5">
                <h2 className="font-serif text-2xl text-rose">Connection details</h2>
                <Copyable label="Server URL" value={endpoint} />
                <p className="text-sm leading-relaxed text-mauve">
                    Send your key as a Bearer token in the Authorization header. Apps that only take a URL can use the
                    server URL followed by <span className="font-mono text-blush">/</span> and the key.
                </p>
                <Copyable label="Claude Code" value={addCommand(endpoint, '<your key>')} />
            </section>

            <Form action="/account/tokens" method="post" resetOnSuccess className="flex max-w-md flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="Name"
                            name="name"
                            placeholder="Claude on my laptop"
                            required
                            error={errors.name}
                        />
                        <Button type="submit" disabled={processing}>
                            Create a key
                        </Button>
                    </>
                )}
            </Form>

            {tokens.length > 0 && (
                <ul className="flex max-w-xl flex-col gap-2">
                    {tokens.map((item) => (
                        <li
                            key={item.id}
                            className="flex items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3"
                        >
                            <span className="flex min-w-0 flex-col">
                                <span className="truncate text-base text-blush">{item.name}</span>
                                <span className="text-xs text-mauve-dim">
                                    {item.last_used_at ? `Last used ${formatDate(item.last_used_at)}` : 'Never used'}
                                </span>
                            </span>
                            <button
                                type="button"
                                onClick={() => revoke(item)}
                                className="min-h-11 shrink-0 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800"
                            >
                                Disconnect
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
