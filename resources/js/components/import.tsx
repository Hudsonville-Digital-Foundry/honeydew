import { router } from '@inertiajs/react';
import { useState } from 'react';

/** Brings in a house file, as soon as one is chosen. */
export function ImportHouse() {
    const [error, setError] = useState('');
    const [sending, setSending] = useState<number | null>(null);

    return (
        <div>
            <label htmlFor="house-file" className="mb-1 block font-semibold">
                House file
            </label>
            <input
                id="house-file"
                type="file"
                accept=".zip"
                className="field"
                disabled={sending !== null}
                onChange={(event) => {
                    const file = event.target.files?.[0];
                    if (!file) return;
                    router.post(
                        '/houses/import',
                        { file },
                        {
                            forceFormData: true,
                            onStart: () => setSending(0),
                            onProgress: (progress) => setSending(progress?.percentage ?? 0),
                            onError: (errors) => setError(errors.file ?? ''),
                            onFinish: () => setSending(null),
                        },
                    );
                }}
            />
            {sending !== null && <p role="status">Uploading, {Math.round(sending)}%</p>}
            {error && (
                <p role="alert" className="mt-1 text-alarm">
                    {error}
                </p>
            )}
        </div>
    );
}
