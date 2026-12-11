export type Lang = 'ar' | 'ms' | 'en';

export type Entry = {
    id: number;
    arabic: string;
    form: string;
    malay: string;
    english: string;
    slug: string;
};

export const ARABIC = /[؀-ۿ]/;
