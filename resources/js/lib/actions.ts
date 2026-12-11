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
    if (!('speechSynthesis' in window)) {
        toast('Pronunciation is not supported');
        return;
    }

    speechSynthesis.cancel();
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = lang;
    speechSynthesis.speak(utterance);
}

export function favorite(id: number) {
    toast(toggleFavorite(id) ? 'Added to favorites' : 'Removed from favorites');
}
