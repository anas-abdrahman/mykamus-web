import { playStoreFrom } from '../lib/links';
import Icon from './Icon';

/** A quiet invitation to get the Android app, with the place it was shown on, for the install report in Play Console. */
export default function AppPromo({ place }: { place: string }) {
    return (
        <a className="promo" href={playStoreFrom(place)} target="_blank" rel="noopener noreferrer">
            <img src="/img/icon-192.png" alt="" width="34" height="34" />
            <span className="promo-text">
                <b>MyKamus for Android</b>
                <small>Free · works offline</small>
            </span>
            <span className="promo-go">
                Get <Icon name="open" />
            </span>
        </a>
    );
}
