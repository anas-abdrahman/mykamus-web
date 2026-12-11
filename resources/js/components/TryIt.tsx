import { copy } from '../lib/actions';
import Icon from './Icon';

export type Parameter = {
    name: string;
    in: 'query' | 'path';
    description: string;
    required: boolean;
    schema: { type: string; enum?: string[]; minimum?: number; maximum?: number; default?: number };
    example: string | number;
};

export type Result = { status: number; milliseconds: number; remaining: string | null; body: string };

export function initialValues(parameters: Parameter[]): Record<string, string> {
    return Object.fromEntries(
        parameters.map((parameter) => [parameter.name, parameter.required ? String(parameter.example) : '']),
    );
}

export function buildUrl(path: string, parameters: Parameter[], values: Record<string, string>) {
    const query = new URLSearchParams();
    let finalPath = path;

    for (const parameter of parameters) {
        const value = values[parameter.name]?.trim() ?? '';

        if (parameter.in === 'path') {
            finalPath = finalPath.replace(`{${parameter.name}}`, encodeURIComponent(value));
        } else if (value) {
            query.set(parameter.name, value);
        }
    }

    const text = query.toString();

    return text ? `${finalPath}?${text}` : finalPath;
}

/** Sends a real request to the API and reports status, time, remaining allowance and the (pretty) body. */
export async function sendRequest(url: string): Promise<Result> {
    const started = performance.now();

    try {
        const response = await fetch(url);
        const text = await response.text();
        let body = text;

        try {
            body = JSON.stringify(JSON.parse(text), null, 2);
        } catch {
            // not JSON: show it as it came
        }

        return {
            status: response.status,
            milliseconds: Math.round(performance.now() - started),
            remaining: response.headers.get('x-ratelimit-remaining'),
            body,
        };
    } catch {
        return { status: 0, milliseconds: 0, remaining: null, body: 'The request could not be sent.' };
    }
}

type Props = {
    parameters: Parameter[];
    values: Record<string, string>;
    onChange: (values: Record<string, string>) => void;
    url: string;
    baseUrl: string;
    sending: boolean;
    onSend: () => void;
};

/** The inputs for one endpoint's parameters, and the button that sends the request. */
export default function RequestForm({ parameters, values, onChange, url, baseUrl, sending, onSend }: Props) {
    return (
        <div className="tryit">
            <div className="tryit-title">
                <span className="live-dot" /> Try it live
            </div>

            {parameters.length > 0 && (
                <div className="params">
                    {parameters.map((parameter) => (
                        <label key={parameter.name}>
                            <span>
                                {parameter.name}
                                {parameter.required && <em> *</em>}
                            </span>
                            {parameter.schema.enum ? (
                                <select
                                    value={values[parameter.name] ?? ''}
                                    onChange={(event) => onChange({ ...values, [parameter.name]: event.target.value })}
                                >
                                    {!parameter.required && <option value="">(not set)</option>}
                                    {parameter.schema.enum.map((option) => (
                                        <option key={option} value={option}>
                                            {option}
                                        </option>
                                    ))}
                                </select>
                            ) : (
                                <input
                                    value={values[parameter.name] ?? ''}
                                    placeholder={String(parameter.example)}
                                    onChange={(event) => onChange({ ...values, [parameter.name]: event.target.value })}
                                    onKeyDown={(event) => event.key === 'Enter' && onSend()}
                                />
                            )}
                        </label>
                    ))}
                </div>
            )}

            <div className="request-line" dir="ltr">
                <b>GET</b>
                <span>{url}</span>
            </div>

            <div className="try-actions">
                <button type="button" className="send" onClick={onSend} disabled={sending}>
                    {sending ? 'Sending…' : 'Send request'}
                </button>
                <button type="button" className="soft-small" onClick={() => copy(`curl "${baseUrl}${url}"`)}>
                    <Icon name="copy" /> Copy as cURL
                </button>
            </div>
        </div>
    );
}
