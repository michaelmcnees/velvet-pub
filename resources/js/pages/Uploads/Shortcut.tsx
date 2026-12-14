import { Form, Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import Copyable from '../../components/Copyable';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/format';
import type { APIToken, Library } from '../../types';

const steps = [
    'Open the Shortcuts app, tap +, and name the shortcut “Send to Velvet”.',
    'Add “Select Photos”. Tap its arrow and turn on Select Multiple.',
    'Add “Repeat with Each”, and let it repeat with Photos.',
    'Inside the repeat, add “Get Contents of URL”. Paste the upload URL below, tap the arrow, and set Method to POST.',
    'Under Headers, add Authorization with the value “Bearer ” followed by your key (one space after Bearer).',
    'Set Request Body to Form. Add a File field named file, and set its value to Repeat Item.',
    'After the repeat, add “Show Notification” with “Sent to Velvet” so you know it finished.',
];

export default function UploadShortcut({ libraries, keys }: { libraries: Library[]; keys: APIToken[] }) {
    const { flash } = usePage();
    const token = flash.token;
    const [libraryId, setLibraryId] = useState<number | null>(libraries[0]?.id ?? null);
    const url = libraryId === null ? '' : `${window.location.origin}/api/uploads/${libraryId}`;

    const revoke = (item: APIToken) => {
        if (window.confirm(`Turn off ${item.name}? A Shortcut using it stops working straight away.`)) {
            router.delete(`/account/tokens/${item.id}`, { preserveScroll: true });
        }
    };

    return (
        <AppLayout title="iPhone Shortcut" back="/uploads/create">
            <Head title="iPhone Shortcut" />
            <p className="max-w-xl text-base leading-relaxed text-mauve">
                Safari&apos;s photo picker stalls on big selections, especially videos kept in iCloud. A Shortcut sends
                photos and videos to Velvet one by one, as many as you like, and keeps going while you use other apps.
            </p>

            <section className="flex max-w-xl flex-col gap-4 velvet-surface rounded-3xl p-5">
                <h2 className="font-serif text-2xl text-rose">1. Make an upload key</h2>
                <p className="text-sm leading-relaxed text-mauve">
                    An upload key can only add photos and videos. It can&apos;t see or change anything else.
                </p>
                {token ? (
                    <>
                        <p className="text-sm text-mauve">
                            Copy it now. Velvet only keeps a fingerprint, so it can&apos;t show it again.
                        </p>
                        <Copyable label="Authorization" value={`Bearer ${token}`} />
                    </>
                ) : (
                    <Form action="/uploads/shortcut" method="post" className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Name" name="name" defaultValue="My iPhone" required error={errors.name} />
                                <Button type="submit" disabled={processing}>
                                    Make a key
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </section>

            <section className="flex max-w-xl flex-col gap-4 velvet-surface rounded-3xl p-5">
                <h2 className="font-serif text-2xl text-rose">2. Pick where files go</h2>
                <div scroll-region="" className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-1">
                    {libraries.map((library) => (
                        <label
                            key={library.id}
                            className="flex min-h-11 shrink-0 cursor-pointer items-center rounded-full border border-plum-700 px-5 text-sm font-medium text-mauve has-checked:border-transparent has-checked:satin-rose has-checked:text-night"
                        >
                            <input
                                type="radio"
                                name="library"
                                checked={libraryId === library.id}
                                onChange={() => setLibraryId(library.id)}
                                className="sr-only"
                            />
                            {library.name}
                            {library.kind === 'homemade' && (
                                <span className="ml-1.5 text-xs opacity-80">· homemade</span>
                            )}
                        </label>
                    ))}
                </div>
                {url && <Copyable label="Upload URL" value={url} />}
                <p className="text-sm text-mauve-dim">
                    Files land in the library&apos;s Uploads folder, sorted by month, the same as the Upload page.
                </p>
            </section>

            <section className="flex max-w-xl flex-col gap-4 velvet-surface rounded-3xl p-5">
                <h2 className="font-serif text-2xl text-rose">3. Build the Shortcut</h2>
                <ol className="flex list-decimal flex-col gap-3 pl-5 text-sm leading-relaxed text-blush marker:text-rose">
                    {steps.map((step) => (
                        <li key={step}>{step}</li>
                    ))}
                </ol>
                <p className="text-sm leading-relaxed text-mauve">
                    Run it from the Shortcuts app or a Home Screen icon, pick your photos and videos, and leave it be.
                    Want it in the Share sheet too? Turn on Show in Share Sheet in the shortcut&apos;s details, and swap
                    “Select Photos” for the Shortcut Input. Very large videos are steadier from the app than the Share
                    sheet.
                </p>
            </section>

            {keys.length > 0 && (
                <section className="flex max-w-xl flex-col gap-2">
                    <h2 className="text-sm font-medium text-mauve">Upload keys</h2>
                    <ul className="flex flex-col gap-2">
                        {keys.map((item) => (
                            <li
                                key={item.id}
                                className="flex items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3"
                            >
                                <span className="flex min-w-0 flex-col">
                                    <span className="truncate text-base text-blush">{item.name}</span>
                                    <span className="text-xs text-mauve-dim">
                                        {item.last_used_at
                                            ? `Last used ${formatDate(item.last_used_at)}`
                                            : 'Never used'}
                                    </span>
                                </span>
                                <button
                                    type="button"
                                    onClick={() => revoke(item)}
                                    className="min-h-11 shrink-0 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800"
                                >
                                    Turn off
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
