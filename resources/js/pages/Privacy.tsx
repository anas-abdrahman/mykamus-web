import { Link, usePage } from '@inertiajs/react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';

function Part({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="group">
            <h2>{title}</h2>
            <div className="card group-card legal">{children}</div>
        </section>
    );
}

export default function Privacy() {
    const { community, wordLists } = usePage().props as { community?: boolean; wordLists?: boolean };
    const accounts = community || wordLists;

    return (
        <section className="page privacy">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>Privacy Policy</h1>
            </div>

            <Part title="About this policy">
                <p>
                    This policy covers the MyKamus Android app and the MyKamus website (mykamus.mynasmah.com), made by
                    MyNasmah (Anas Abdrahman). Last updated: 14 December 2026.
                </p>
                <p>
                    {accounts
                        ? 'You can use the dictionary without an account. We never ask for your phone number or a password.'
                        : 'MyKamus has no accounts. We never ask for your name, phone number or password.'}
                </p>
            </Part>

            <Part title="Android app">
                <p>
                    The words you search for are sent to our server to find results, unless the dictionary is on your
                    device: downloaded for offline use, or included with version 7.0 and earlier. The server and hosting
                    may keep technical logs (IP address, time and page requested) for security and fault finding. Your
                    bookmarks, history and settings are kept on your device. If Android backup is turned on, they may be
                    included in the backup of your Google account.
                </p>
                <p>The app uses these Google services, which collect data:</p>
                <ul>
                    <li>
                        <b>Google Analytics for Firebase</b>: how the app is used, device information, approximate
                        location and an app identifier. <b>The words you search for</b>, the search language and whether
                        a result was found are sent to it.
                    </li>
                    <li>
                        <b>Firebase Crashlytics</b>: crash reports and device information, to fix faults.
                    </li>
                    <li>
                        <b>Google AdMob</b>: advertising ID, IP address, device information and how you see and tap ads,
                        to show and measure ads. Where the law requires it, you are asked for consent first, and you can
                        change your choice in Settings, Privacy choices.
                    </li>
                </ul>
                <p>
                    Voice search and pronunciation use the speech services installed on your device (for example
                    Google's), which handle your voice under their own policies. MyKamus does not record or keep your
                    voice.
                </p>
            </Part>

            <Part title="Website">
                <p>
                    Your favorites, history and text size are kept in your browser only.{' '}
                    {accounts ? 'Outside the account pages the' : 'The'} website sets no cookies and shows no ads.
                </p>
                <p>
                    The words you search for are sent to our server to find results. The server and hosting may keep
                    technical logs (IP address, time and page requested) for security and fault finding.
                </p>
                <p>
                    We count visits with Umami, which we host ourselves. It uses no cookies and records the page address
                    (which can include the searched word), the referring site, browser, device type and country.
                </p>
                <p>
                    Voice search uses your browser's speech recognition, which may send audio to the maker of the
                    browser.
                </p>
            </Part>

            {accounts && (
                <Part title="Accounts">
                    <p>
                        An account is only needed to make word lists to share, to suggest corrections and vote, or to
                        carry your practice to another device. You sign in with Google, through Firebase Authentication.
                        We keep your name, e-mail address and a user name made from your name, together with your
                        suggestions, votes, word lists, reports, who you blocked and when you agreed to the terms of
                        use.
                    </p>
                    <p>
                        Others see your user name, not your e-mail address. We keep nothing about who opens or practises
                        a word list. Signing in uses cookies on the account pages. Your practice progress is kept in
                        your browser. Only if you are signed in and press Sync on the Save progress page do we keep a
                        copy of it with your account: for each word, how well you know it and when you last answered it.
                        If you choose to speak a quiz answer, your browser turns the speech into text with its own
                        speech service (for example Google’s); we receive no recording.
                    </p>
                    <p>
                        You can delete your account on the page where you signed in. Your name, e-mail address and
                        synced practice are erased; corrections that became part of the dictionary stay, without your
                        name.
                    </p>
                </Part>
            )}

            <Part title="Sharing">
                <p>
                    We do not sell your personal information. Data is shared only with the services named above, or when
                    the law requires it. Google explains how it uses data at{' '}
                    <a
                        href="https://policies.google.com/technologies/partner-sites"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        policies.google.com/technologies/partner-sites
                    </a>
                    .
                </p>
            </Part>

            <Part title="Your choices">
                <p>
                    You can clear your history and bookmarks in the app, clear this site's data in your browser, reset
                    or delete your advertising ID in your Android settings, or uninstall the app.
                </p>
                <p>
                    To ask about your data or to have it deleted, write to{' '}
                    <a href="mailto:mynasmah@gmail.com">mynasmah@gmail.com</a>.
                </p>
            </Part>

            <Part title="Changes">
                <p>If this policy changes, the new version and its date are published on this page.</p>
            </Part>
        </section>
    );
}

Privacy.layout = withLayout;
