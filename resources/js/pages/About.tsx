import { Link } from '@inertiajs/react';

import Icon, { type IconName } from '../components/Icon';
import { withLayout } from '../components/Layout';
import { repository } from '../lib/links';

type Row = { icon: IconName; title: string; note?: string; href?: string };

const credits: Row[] = [
    { icon: 'person', title: 'Developer', note: 'Anas Abdrahman' },
    { icon: 'globe', title: 'Open the website', note: 'mynasmah.com', href: 'https://www.mynasmah.com' },
    { icon: 'mail', title: 'Send an email', note: 'mynasmah@gmail.com', href: 'mailto:mynasmah@gmail.com' },
    { icon: 'github', title: 'Source code', note: 'Open source on GitHub', href: repository },
    {
        icon: 'phone',
        title: 'Android app',
        note: 'Get it on Google Play',
        href: 'https://play.google.com/store/apps/details?id=com.mynasmah.mykamus',
    },
];

function Group({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="group">
            <h2>{title}</h2>
            <div className="card group-card">{children}</div>
        </section>
    );
}

export default function About() {
    return (
        <section className="page about">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>About</h1>
            </div>

            <div className="about-hero">
                <img src="/img/icon-512.png" alt="" width="96" height="96" />
                <h2>MyKamus</h2>
                <span className="about-version">Web · Arabic · Malay · English</span>
                <p>
                    MyKamus is a bilingual dictionary built to make life easier for people who keep turning to printed
                    dictionaries as a language reference. It has more than 79,000 entries, and works as an Android app,
                    on the web, and as a free API.
                </p>
            </div>

            <Group title="Credits">
                {credits.map((row) => {
                    const content = (
                        <>
                            <span className="row-icon">
                                <Icon name={row.icon} />
                            </span>
                            <span className="row-text">
                                <b>{row.title}</b>
                                {row.note && <small>{row.note}</small>}
                            </span>
                            {row.href && <Icon name="open" className="row-go" />}
                        </>
                    );

                    return row.href ? (
                        <a key={row.title} className="row" href={row.href} target="_blank" rel="noopener noreferrer">
                            {content}
                        </a>
                    ) : (
                        <div key={row.title} className="row">
                            {content}
                        </div>
                    );
                })}
            </Group>

            <Group title="Developers">
                <Link className="row" href="/developers">
                    <span className="row-icon">
                        <Icon name="code" />
                    </span>
                    <span className="row-text">
                        <b>Free public API</b>
                        <small>Documentation and live examples</small>
                    </span>
                    <Icon name="next" className="row-go" />
                </Link>
            </Group>

            <Group title="Legal">
                <p className="legal">
                    MyKamus is a dictionary for learners. The dictionary data is not changed by the app. Your favorites
                    and history are stored in this browser only.
                </p>
                <Link className="row" href="/privacy">
                    <span className="row-icon">
                        <Icon name="open" />
                    </span>
                    <span className="row-text">
                        <b>Privacy Policy</b>
                        <small>What the app and website collect</small>
                    </span>
                    <Icon name="next" className="row-go" />
                </Link>
            </Group>
        </section>
    );
}

About.layout = withLayout;
