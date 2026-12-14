import { speakAloud } from './speech';
import { toast } from './toast';
import { toggleFavorite } from './storage';

export function copy(text: string) {
    const done = () => toast('Copied to clipboard');

    if (navigator.clipboard) {
        void navigator.clipboard.writeText(text).then(done);
        return;
    }

    const textArea = document.createElement('textarea');
    textArea.value = text;
    document.body.appendChild(textArea);
    textArea.select();
    document.execCommand('copy');
    textArea.remove();
    done();
}

export function share(title: string, text: string, url: string) {
    if (navigator.share) {
        navigator.share({ title, text, url }).catch(() => {});
    } else {
        copy(url);
    }
}

export function speak(text: string, lang: string) {
    const spoken = speakAloud(text, lang);
    if (spoken === 'unsupported') toast('Pronunciation is not supported');
    if (spoken === 'no-voice') toast('This device has no voice for this language');
}

export function favorite(id: number) {
    toast(toggleFavorite(id) ? 'Added to favorites' : 'Removed from favorites');
}
