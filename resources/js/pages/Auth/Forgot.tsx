import { usePage } from '@inertiajs/react';
import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';

export default function Forgot({ can_email }: { can_email: boolean }) {
    const { flash } = usePage();
    const form = useRecord({ email: '' });

    return (
        <Front title="Forgot your password?">
            {!can_email && (
                <p>
                    This Honeydew can't send email. Whoever runs the server can give you a new password with the{' '}
                    <strong>member:password</strong> command.
                </p>
            )}
            {can_email && flash.sent === true && <p>If that address has an account, a link is on its way to it.</p>}
            {can_email && !flash.sent && (
                <form
                    className="space-y-5"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.send('post', '/forgot-password');
                    }}
                >
                    <Text form={form} name="email" label="Email" type="email" autoComplete="username" />
                    <Button type="submit" className="w-full" disabled={form.saving}>
                        Email me a link
                    </Button>
                </form>
            )}
        </Front>
    );
}
