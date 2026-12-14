import { Head, Link, router, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import type { User } from '../../types';

export default function UsersIndex({ users }: { users: User[] }) {
    const me = usePage().props.auth.user;

    const remove = (user: User) => {
        if (window.confirm(`Remove ${user.name}? They won't be able to sign in anymore.`)) {
            router.delete(`/users/${user.id}`, { preserveScroll: true });
        }
    };

    return (
        <AppLayout title="People">
            <Head title="People" />
            <ul className="flex flex-col gap-3">
                {users.map((user) => (
                    <li key={user.id} className="flex items-center gap-4 velvet-surface rounded-3xl p-4">
                        <span
                            aria-hidden="true"
                            className="flex size-12 shrink-0 items-center justify-center rounded-full bg-wine text-lg font-semibold text-rose"
                        >
                            {user.name.charAt(0).toUpperCase()}
                        </span>
                        <span className="flex min-w-0 flex-1 flex-col">
                            <span className="truncate text-base font-semibold">
                                {user.name}
                                {user.id === me?.id && <span className="font-normal text-mauve-dim"> (you)</span>}
                            </span>
                            <span className="truncate text-sm text-mauve">
                                {user.email} · {user.role === 'admin' ? 'Admin' : 'Member'}
                            </span>
                        </span>
                        {user.id !== me?.id && (
                            <button
                                type="button"
                                onClick={() => remove(user)}
                                className="min-h-11 rounded-full px-4 text-sm font-medium text-danger hover:bg-plum-800"
                            >
                                Remove
                            </button>
                        )}
                    </li>
                ))}
            </ul>
            <Link
                href="/users/create"
                className="inline-flex min-h-12 items-center justify-center satin-rose rounded-full px-6 text-base font-semibold text-night hover:brightness-105"
            >
                Add someone
            </Link>
        </AppLayout>
    );
}
