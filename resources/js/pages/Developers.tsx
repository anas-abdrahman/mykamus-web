import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import CodeBlock from '../components/CodeBlock';
import CodePanel from '../components/CodePanel';
import Icon from '../components/Icon';
import { withWideLayout } from '../components/Layout';
import LiveDemo from '../components/LiveDemo';
import RequestForm, { type Parameter, type Result, buildUrl, initialValues, sendRequest } from '../components/TryIt';
import { copy } from '../lib/actions';

/** Text with `code` in backticks. */
function Text({ children }: { children: string }) {
    return (
        <>{children.split(/`([^`]+)`/).map((part, index) => (index % 2 ? <code key={index}>{part}</code> : part))}</>
    );
}

type Operation = {
    operationId: string;
    summary: string;
    description: string;
    parameters?: Parameter[];
    responses: { '200': { content: { 'application/json': { example: unknown } } } };
};

type Spec = {
    info: { title: string; description: string };
    paths: Record<string, { get: Operation }>;
};

const reference = [
    { id: 'rate-limits', label: 'Rate limits' },
    { id: 'errors', label: 'Errors' },
    { id: 'caching', label: 'Caching' },
    { id: 'browsers-and-apps', label: 'Browsers and apps' },
    { id: 'versioning', label: 'Versioning' },
    { id: 'openapi', label: 'OpenAPI' },
];

function useScrollSpy(ids: string[]) {
    const [active, setActive] = useState(ids[0]);

    useEffect(() => {
        const visible = new Map<string, number>();

        const observer = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) =>
                    visible.set(entry.target.id, entry.isIntersecting ? entry.boundingClientRect.top : Infinity),
                );
                const current = [...visible.entries()]
                    .filter(([, top]) => top !== Infinity)
                    .sort((a, b) => a[1] - b[1])[0];
                if (current) setActive(current[0]);
            },
            { rootMargin: '-80px 0px -60% 0px' },
        );

        ids.forEach((id) => {
            const element = document.getElementById(id);
            if (element) observer.observe(element);
        });

        return () => observer.disconnect();
    }, [ids]);

    return active;
}

function Endpoint({ path, operation, baseUrl }: { path: string; operation: Operation; baseUrl: string }) {
    const parameters = operation.parameters ?? [];
    const [values, setValues] = useState(() => initialValues(parameters));
    const [result, setResult] = useState<Result | null>(null);
    const [sending, setSending] = useState(false);
    const url = buildUrl(path, parameters, values);
    const example = JSON.stringify(operation.responses['200'].content['application/json'].example, null, 2);

    function send() {
        setSending(true);
        void sendRequest(url)
            .then(setResult)
            .finally(() => setSending(false));
    }

    return (
        <section className="endpoint" id={operation.operationId}>
            <div className="endpoint-text">
                <div className="endpoint-title">
                    <b className="verb">GET</b>
                    <code dir="ltr">{path}</code>
                </div>
                <h3>{operation.summary}</h3>
                <p>
                    <Text>{operation.description}</Text>
                </p>

                {parameters.length > 0 && (
                    <dl className="param-list">
                        {parameters.map((parameter) => (
                            <div key={parameter.name}>
                                <dt>
                                    <code>{parameter.name}</code>
                                    <span>
                                        {parameter.schema.enum
                                            ? parameter.schema.enum.join(' | ')
                                            : parameter.schema.type}
                                    </span>
                                    <small className={parameter.required ? 'req' : ''}>
                                        {parameter.required ? 'required' : 'optional'}
                                    </small>
                                </dt>
                                <dd>
                                    <Text>{parameter.description}</Text>
                                </dd>
                            </div>
                        ))}
                    </dl>
                )}

                <RequestForm
                    parameters={parameters}
                    values={values}
                    onChange={setValues}
                    url={url}
                    baseUrl={baseUrl}
                    sending={sending}
                    onSend={send}
                />
            </div>

            <aside className="endpoint-code">
                <CodePanel baseUrl={baseUrl} url={url} example={example} live={result} />
            </aside>
        </section>
    );
}

export default function Developers({ spec, base_url: baseUrl }: { spec: Spec; base_url: string }) {
    const operations = Object.entries(spec.paths).map(([path, item]) => ({ path, operation: item.get }));
    const ids = [
        'overview',
        'quick-start',
        ...operations.map(({ operation }) => operation.operationId),
        ...reference.map((item) => item.id),
    ];
    const active = useScrollSpy(ids);

    return (
        <div className="dev">
            <header className="dev-hero" id="overview">
                <div className="dev-hero-text">
                    <Link className="back-link" href="/">
                        <Icon name="back" /> MyKamus
                    </Link>
                    <span className="eyebrow">Free public API · v1</span>
                    <h1>
                        The dictionary,
                        <br />
                        <em>as an API.</em>
                    </h1>
                    <p className="lead">
                        <Text>{spec.info.description}</Text>
                    </p>
                    <ul className="badges">
                        <li>Free forever</li>
                        <li>No API key</li>
                        <li>CORS open</li>
                        <li>JSON</li>
                        <li>OpenAPI 3.1</li>
                    </ul>
                    <div className="hero-actions">
                        <a className="cta" href="#quick-start">
                            Get started
                        </a>
                        <a className="ghost-cta" href="/api/v1/openapi.json">
                            OpenAPI spec
                        </a>
                    </div>
                </div>
                <LiveDemo baseUrl={baseUrl} />
            </header>

            <div className="docs">
                <nav className="docs-nav" aria-label="API documentation">
                    <div className="nav-group">
                        <h5>Getting started</h5>
                        <a href="#overview" className={active === 'overview' ? 'on' : ''}>
                            Overview
                        </a>
                        <a href="#quick-start" className={active === 'quick-start' ? 'on' : ''}>
                            Quick start
                        </a>
                    </div>
                    <div className="nav-group">
                        <h5>Endpoints</h5>
                        {operations.map(({ operation }) => (
                            <a
                                key={operation.operationId}
                                href={`#${operation.operationId}`}
                                className={active === operation.operationId ? 'on' : ''}
                            >
                                <b className="mini-verb">GET</b>
                                {operation.summary}
                            </a>
                        ))}
                    </div>
                    <div className="nav-group">
                        <h5>Reference</h5>
                        {reference.map((item) => (
                            <a key={item.id} href={`#${item.id}`} className={active === item.id ? 'on' : ''}>
                                {item.label}
                            </a>
                        ))}
                    </div>
                </nav>

                <div className="docs-main">
                    <section id="quick-start" className="block">
                        <h2>Quick start</h2>
                        <p className="block-lead">
                            Three steps from nothing to results. There is nothing to sign up for.
                        </p>
                        <ol className="steps">
                            <li>
                                <div className="step-no">1</div>
                                <div>
                                    <h3>Make a request</h3>
                                    <p>
                                        The base URL is <code dir="ltr">{baseUrl}/api/v1</code>. Look a word up:
                                    </p>
                                    <CodeBlock
                                        code={`curl "${baseUrl}/api/v1/search?query=kitab&language=ms&limit=2"`}
                                        label="cURL"
                                    />
                                    <button
                                        type="button"
                                        className="inline-copy"
                                        onClick={() => copy(`${baseUrl}/api/v1`)}
                                    >
                                        <Icon name="copy" /> Copy base URL
                                    </button>
                                </div>
                            </li>
                            <li>
                                <div className="step-no">2</div>
                                <div>
                                    <h3>Read the JSON</h3>
                                    <p>
                                        Every entry has the Arabic word (with its diacritics), its Malay and English
                                        meanings, and a link to its page. The <code>total</code> says how many entries
                                        match.
                                    </p>
                                </div>
                            </li>
                            <li>
                                <div className="step-no">3</div>
                                <div>
                                    <h3>Page through the results</h3>
                                    <p>
                                        When there is more, <code>next_offset</code> holds a number. Send it back as{' '}
                                        <code>offset</code> to get the next page. On the last page it is{' '}
                                        <code>null</code>.
                                    </p>
                                    <CodeBlock
                                        code={`let offset = 0;\nwhile (offset !== null) {\n  const page = await (await fetch(\n    \`${baseUrl}/api/v1/search?query=kitab&language=ms&offset=\${offset}\`\n  )).json();\n\n  page.results.forEach((word) => console.log(word.arabic));\n  offset = page.next_offset;\n}`}
                                        label="JavaScript"
                                    />
                                </div>
                            </li>
                        </ol>
                    </section>

                    {operations.map(({ path, operation }) => (
                        <Endpoint key={path} path={path} operation={operation} baseUrl={baseUrl} />
                    ))}

                    <section className="block" id="rate-limits">
                        <h2>Rate limits</h2>
                        <p>
                            <b>600 requests per minute</b> for each IP address. The allowance refills steadily, so short
                            bursts are fine. Every response carries <code>X-RateLimit-Limit</code> and{' '}
                            <code>X-RateLimit-Remaining</code>. Past the limit you get <code>429</code> with a{' '}
                            <code>Retry-After</code> header, the seconds to wait.
                        </p>
                    </section>

                    <section className="block" id="errors">
                        <h2>Errors</h2>
                        <p>Errors are JSON with a human-readable message and the right status code.</p>
                        <CodeBlock code={'{ "message": "The `query` parameter is required." }'} json label="422" />
                        <div className="chips-row">
                            <span>
                                <b>422</b> a parameter is missing or invalid
                            </span>
                            <span>
                                <b>404</b> no such entry
                            </span>
                            <span>
                                <b>429</b> over the rate limit
                            </span>
                        </div>
                    </section>

                    <section className="block" id="caching">
                        <h2>Caching</h2>
                        <p>
                            Answers are cacheable (<code>Cache-Control: public</code>): five minutes for searches and
                            suggestions, an hour for single entries and statistics. <code>/random</code> is never
                            cached. Please cache on your side too, and call <code>/suggest</code> only after the user
                            pauses typing.
                        </p>
                    </section>

                    <section className="block" id="browsers-and-apps">
                        <h2>Browsers and apps</h2>
                        <p>
                            CORS is open, so a web page on any domain can call the API directly. The same endpoints
                            serve this website, and any mobile app can use them in the same way. Entry <code>id</code>s
                            are stable, so you can store them.
                        </p>
                        <CodeBlock
                            code={`// Retrofit + kotlinx.serialization (any HTTP client works the same way)\ninterface MyKamusApi {\n    @GET("api/v1/search")\n    suspend fun search(\n        @Query("query") query: String,\n        @Query("language") language: String? = null,\n        @Query("limit") limit: Int = 20,\n        @Query("offset") offset: Int = 0,\n    ): SearchResponse\n}\n\nval api = Retrofit.Builder()\n    .baseUrl("${baseUrl}/")\n    .addConverterFactory(Json.asConverterFactory("application/json".toMediaType()))\n    .build()\n    .create(MyKamusApi::class.java)`}
                            label="Kotlin · Retrofit"
                        />
                    </section>

                    <section className="block" id="versioning">
                        <h2>Versioning</h2>
                        <p>
                            This is <code>v1</code>. Within <code>v1</code> fields may be added to a response but never
                            renamed or removed, so ignore fields you do not know. Anything that would break a client
                            arrives as <code>v2</code> beside it.
                        </p>
                    </section>

                    <section className="block" id="openapi">
                        <h2>OpenAPI</h2>
                        <p>
                            The whole API is described in a machine-readable file. Import it into Postman or Insomnia,
                            or generate a client in almost any language.
                        </p>
                        <a className="cta" href="/api/v1/openapi.json">
                            Download openapi.json
                        </a>
                    </section>
                </div>
            </div>
        </div>
    );
}

Developers.layout = withWideLayout;
