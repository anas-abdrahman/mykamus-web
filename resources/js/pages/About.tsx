import { Link } from '@inertiajs/react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';

export default function About() {
    return (
        <section className="page prose">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>About</h1>
            </div>
            <div className="card pad">
                <p>
                    MyKamus is an Arabic · Malay · English dictionary by MyNasmah with more than 79,000 entries,
                    available as an Android app and now online.
                </p>
                <p>
                    Search in any of the three languages. Arabic is matched regardless of diacritics. Your favorites and
                    history are stored in this browser only.
                </p>
                <p>
                    <a href="https://play.google.com/store/apps/details?id=com.mynasmah.mykamus">
                        Get the Android app on Google Play
                    </a>
                </p>
            </div>
        </section>
    );
}

About.layout = withLayout;
