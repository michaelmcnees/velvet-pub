import { Form, Head } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

export default function CreateUser() {
    return (
        <AppLayout title="Add someone">
            <Head title="Add someone" />
            <Form action="/users" method="post" className="flex max-w-md flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" name="name" autoComplete="off" required error={errors.name} />
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="off"
                            autoCapitalize="none"
                            required
                            error={errors.email}
                        />
                        <fieldset className="flex flex-col gap-2">
                            <legend className="mb-2 text-sm font-medium text-mauve">Role</legend>
                            <label className="flex min-h-11 items-center gap-3 text-base">
                                <input
                                    type="radio"
                                    name="role"
                                    value="member"
                                    defaultChecked
                                    className="size-5 accent-rose"
                                />
                                Member: browses and shares collections
                            </label>
                            <label className="flex min-h-11 items-center gap-3 text-base">
                                <input type="radio" name="role" value="admin" className="size-5 accent-rose" />
                                Admin: also manages people and settings
                            </label>
                            {errors.role && <p className="text-sm text-danger">{errors.role}</p>}
                        </fieldset>
                        <Field
                            label="Temporary password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            minLength={8}
                            required
                            error={errors.password}
                        />
                        <Button type="submit" disabled={processing}>
                            Add to Velvet
                        </Button>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
