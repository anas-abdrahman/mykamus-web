import { type FormEvent, useState } from 'react';

import Icon from './Icon';

/** Lets a visitor say that something in a word looks wrong. Nothing about the visitor is sent. */
export default function ReportMistake({ entryId }: { entryId: number }) {
    const [open, setOpen] = useState(false);
    const [message, setMessage] = useState('');
    const [website, setWebsite] = useState('');
    const [answer, setAnswer] = useState('');
    const [sent, setSent] = useState(false);
    const [sending, setSending] = useState(false);

    async function send(event: FormEvent) {
        event.preventDefault();
        setSending(true);
        try {
            const response = await fetch(`/word/${entryId}/report`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify({ message, website }),
            });
            const body = (await response.json()) as { message?: string };
            setSent(response.ok);
            setAnswer(
                response.status === 429
                    ? 'Please wait a minute and try again.'
                    : (body.message ?? 'Something went wrong.'),
            );
        } catch {
            setAnswer('You seem to be offline. Please try again later.');
        } finally {
            setSending(false);
        }
    }

    if (sent) {
        return (
            <p className="report-done" role="status">
                <Icon name="check" /> {answer}
            </p>
        );
    }

    if (!open) {
        return (
            <button type="button" className="report-open" onClick={() => setOpen(true)}>
                <Icon name="flag" /> Something wrong with this word?
            </button>
        );
    }

    return (
        <form className="card report" onSubmit={(event) => void send(event)}>
            <label htmlFor="report">What is wrong?</label>
            <textarea
                id="report"
                required
                autoFocus
                maxLength={500}
                rows={3}
                value={message}
                placeholder="For example: the spelling or the meaning"
                onChange={(event) => setMessage(event.target.value)}
            />
            <input
                className="trap"
                tabIndex={-1}
                autoComplete="off"
                aria-hidden="true"
                name="website"
                value={website}
                onChange={(event) => setWebsite(event.target.value)}
            />
            {answer && <p role="alert">{answer}</p>}
            <div className="report-actions">
                <button type="button" onClick={() => setOpen(false)}>
                    Cancel
                </button>
                <button type="submit" className="send" disabled={sending}>
                    {sending ? 'Sending…' : 'Send to teachers'}
                </button>
            </div>
        </form>
    );
}
