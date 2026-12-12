export const repository = 'https://github.com/anas-abdrahman/mykamus-web';
export const playStore = 'https://play.google.com/store/apps/details?id=com.mynasmah.mykamus';

/** The Play Store page, tagged with where the visitor came from, so Play Console shows which page brings installs. */
export const playStoreFrom = (place: string) =>
    `${playStore}&referrer=utm_source%3Dmykamus-web%26utm_medium%3D${place}`;
