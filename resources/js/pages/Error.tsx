import { Link } from '@inertiajs/react';
import { Front } from '@/components/front';

export default function Error({ error }: { error: { status: number; message: string } }) {
    return (
        <Front title={error.status === 404 ? "That isn't here" : 'Something went wrong'}>
            <p className="mb-6">
                {error.status === 404
                    ? 'It may have been deleted, or the link may have run out.'
                    : `The server said: ${error.message} (${error.status}).`}
            </p>
            <Link href="/" className="font-semibold text-leaf underline">
                Go to the house
            </Link>
        </Front>
    );
}
