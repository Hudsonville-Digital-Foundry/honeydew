import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';

export default function Reset({ token, email }: { token: string; email: string }) {
    const form = useRecord({ token, email, password: '' });

    return (
        <Front title="Choose a new password">
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', '/reset-password');
                }}
            >
                <Text form={form} name="email" label="Email" type="email" autoComplete="username" />
                <Text
                    form={form}
                    name="password"
                    label="New password"
                    type="password"
                    autoComplete="new-password"
                    hint="At least 10 characters."
                />
                <Button type="submit" className="w-full" disabled={form.saving}>
                    Save and sign in
                </Button>
            </form>
        </Front>
    );
}
