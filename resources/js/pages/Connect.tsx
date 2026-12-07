import { router } from '@inertiajs/react';
import { Button } from '@/components/form';
import { Front } from '@/components/front';

interface Props {
    app: string | null;
    host?: string;
    request?: Record<string, string>;
}

export default function Connect({ app, host, request }: Props) {
    if (!app || !request) {
        return (
            <Front title="That app can't connect">
                <p>It isn't registered here. Remove the connection in the app and add it again.</p>
            </Front>
        );
    }

    const decide = (approve: boolean) => router.post('/oauth/authorize', { ...request, approve });

    return (
        <Front title={`Let ${app} into the house?`}>
            <div className="space-y-4">
                <p>
                    It will be able to read the whole record and add to it as you: rooms, things, upkeep, jobs, plans,
                    costs and people. It can't delete anything.
                </p>
                <p>You can disconnect it in Settings. After you answer, you'll go back to {host}.</p>
                <div className="flex gap-3">
                    <Button onClick={() => decide(true)}>Let it in</Button>
                    <Button look="plain" onClick={() => decide(false)}>
                        No
                    </Button>
                </div>
            </div>
        </Front>
    );
}
