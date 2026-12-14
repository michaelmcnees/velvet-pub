import { Head, useForm } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import type { Library } from '../../types';

interface Props {
    settings: { library_id: number | null; folder: string };
    libraries: Library[];
}

export default function RedgifsShow({ settings, libraries }: Props) {
    const form = useForm({ library_id: settings.library_id, folder: settings.folder || 'RedGIFs' });

    return (
        <AppLayout back="/manage" title="RedGIFs">
            <Head title="RedGIFs" />
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put('/redgifs', { preserveScroll: true });
                }}
                className="flex max-w-2xl flex-col gap-4 velvet-surface rounded-3xl p-5"
            >
                <h2 className="font-serif text-2xl text-rose">Saving to the library</h2>
                <p className="text-sm leading-relaxed text-mauve">
                    Posts you save from Following, and new posts from profiles set to save automatically, download here
                    as <span className="text-blush">folder › creator › post</span>, with the creator, tags and a link
                    back to RedGIFs.
                </p>
                <label className="flex flex-col gap-2">
                    <span className="text-sm font-medium text-mauve">Library</span>
                    <select
                        value={form.data.library_id ? String(form.data.library_id) : ''}
                        onChange={(event) =>
                            form.setData('library_id', event.target.value ? Number(event.target.value) : null)
                        }
                        className="h-12 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush focus:border-rose focus:outline-none"
                    >
                        <option value="">Don't save posts</option>
                        {libraries.map((library) => (
                            <option key={library.id} value={library.id}>
                                {library.name} · {library.path}
                            </option>
                        ))}
                    </select>
                    {form.errors.library_id && <span className="text-sm text-danger">{form.errors.library_id}</span>}
                </label>
                <Field
                    label="Folder inside that library"
                    name="folder"
                    placeholder="RedGIFs"
                    value={form.data.folder}
                    onChange={(event) => form.setData('folder', event.target.value)}
                    error={form.errors.folder}
                />
                <p className="text-sm leading-relaxed text-mauve-dim">
                    Only general libraries are listed. Homemade libraries never connect to RedGIFs.
                </p>
                <div>
                    <Button type="submit" disabled={form.processing}>
                        Save
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}
