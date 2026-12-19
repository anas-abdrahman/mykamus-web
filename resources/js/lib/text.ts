import { usePage } from '@inertiajs/react';

// The words on the account and word list pages, which are in Malay. The community pages still speak English; the server
// says which with the "locale" prop. To add English elsewhere, pass "en" from there.

export type Locale = 'ms' | 'en';

const ms = {
    back: 'Kembali',
    signedInAs: 'Log masuk sebagai',
    signIn: 'Log masuk',
    signOut: 'Log keluar',
    deleteAccount: 'Padam akaun',
    deleteAccountAsk: 'Padam akaun anda? Tindakan ini tidak boleh dibatalkan.',
    agreeBefore: 'Sebelum meneruskan, sila baca dan setuju dengan',
    terms: 'terma penggunaan',
    agree: 'Saya setuju',

    continueGoogle: 'Teruskan dengan Google',
    signingIn: 'Sedang log masuk…',
    signInNotReady: 'Log masuk belum disediakan.',
    googleNotLoaded: 'Log masuk Google tidak dapat dimuatkan.',
    googleNotDone: 'Log masuk Google tidak selesai.',
    keptBefore: 'Kami menyimpan nama dan alamat e-mel anda. Orang lain hanya nampak nama pengguna. Lihat',
    privacy: 'dasar privasi',
    and: 'dan',

    lists: 'Senarai perkataan',
    listsIntro:
        'Susun perkataan untuk satu pelajaran dan kongsi satu pautan. Sesiapa yang ada pautan boleh membaca dan berlatih tanpa akaun.',
    newList: 'Nama senarai baharu',
    newListHint: 'Contohnya: Perkataan di rumah',
    note: 'Nota (tidak wajib)',
    makeList: 'Buat senarai',
    words: (n: number) => `${n} perkataan`,
    removedByStaff: ' · disekat oleh pentadbir',
    reportedLists: 'Senarai yang dilaporkan',
    reported: 'Dilaporkan:',
    hidden: ' (disembunyikan)',
    keep: 'Kekalkan',
    remove: 'Buang',

    addWords: 'Tambah perkataan',
    addWordsHint: 'Taip dalam bahasa Arab, Melayu atau Inggeris.',
    add: 'Tambah',
    added: 'Sudah ada',
    listRemoved: 'Pentadbir telah menyekat senarai ini. Pautannya tidak boleh dibuka.',
    linkCopied: 'Pautan disalin',
    copyByHand: 'Sila salin pautan secara manual',
    copyLink: 'Salin pautan',
    wordsOf: (n: number, most: number) => `${n} daripada ${most} perkataan`,
    renameOrDelete: 'Tukar nama atau padam senarai ini',
    name: 'Nama',
    save: 'Simpan',
    deleteListAsk: 'Padam senarai ini? Pautannya akan berhenti berfungsi.',
    deleteList: 'Padam senarai',

    listBy: (owner: string) => `Senarai perkataan oleh ${owner}.`,
    noWords: 'Belum ada perkataan.',
    practise: (n: number) => `Latih ${n} perkataan`,
    levels: { cards: 'Kad', easy: 'Mudah', medium: 'Sederhana', advanced: 'Mahir' },
    showAnswer: 'Tunjuk jawapan',
    notYet: 'Belum tahu',
    known: 'Saya tahu',
    stop: 'Berhenti',
    wellDone: (n: number) => `Syabas! Semua ${n} perkataan sudah dijawab.`,
    masteredMeaning: (n: number, of: number) => `Makna dikuasai: ${n} daripada ${of}`,
    masteredSpelling: (n: number, of: number) => `Ejaan dikuasai: ${n} daripada ${of}`,
    masteryRule: 'Perkataan dikuasai selepas anda menaip atau menyebutnya dengan betul pada dua hari berlainan.',
    keptHere: 'Kemajuan disimpan dalam pelayar ini sahaja.',
    again: 'Latih sekali lagi',
    backToList: 'Kembali ke senarai',
    older: 'Ulang kaji perkataan lama',
    listenAndWrite: 'Dengar dan tulis',
    whichSpelling: 'Ejaan yang mana betul?',
    listen: 'Dengar',
    noSpeech: 'Pelayar ini tidak boleh menyebut perkataan.',
    noArabicVoice: 'Peranti ini tiada suara bahasa Arab. Pasang suara Arab dalam tetapan peranti.',
    writeArabic: 'Tulis dalam bahasa Arab',
    typeMeaning: 'Taip maksudnya (Melayu atau Inggeris)',
    notHeard: 'Tidak dapat mendengar. Cuba sekali lagi, atau taip jawapan.',
    speak: 'Sebut',
    listening: 'Mendengar…',
    check: 'Semak',
    seconds: (n: number) => `${n}s`,
    right: 'Betul!',
    close: 'Hampir betul, diterima!',
    wrong: 'Belum tepat',
    timeUp: 'Masa tamat',
    yourAnswer: 'Jawapan anda:',
    rightAnswer: 'Jawapan betul:',
    next: 'Seterusnya',

    reportList: 'Laporkan senarai ini',
    reasons: {
        spam: 'Spam atau iklan',
        abuse: 'Kasar atau menghina',
        wrong: 'Sengaja disalahkan',
        copyright: 'Disalin daripada karya berhak cipta',
        other: 'Sebab lain',
    },
    reportSent: 'Terima kasih. Pentadbir akan menyemak senarai ini.',
    wait: 'Sila tunggu seminit dan cuba lagi.',
    offline: 'Anda nampaknya di luar talian. Cuba lagi kemudian.',

    /** What the server says in English, as it is read here. */
    server: {
        'Please agree to the terms of use first.': 'Sila setuju dengan terma penggunaan dahulu.',
        'Give the list a name.': 'Sila beri nama kepada senarai.',
        'This name is too long.': 'Nama ini terlalu panjang.',
        'This text is too long.': 'Teks ini terlalu panjang.',
        'You have the most lists one account can keep.': 'Anda telah mencapai had bilangan senarai untuk satu akaun.',
        'This list is full.': 'Senarai ini sudah penuh.',
        'Choose a reason.': 'Sila pilih sebab.',
        'The list is deleted.': 'Senarai telah dipadam.',
        'Google sign-in did not work. Please try again.': 'Log masuk Google tidak berjaya. Sila cuba lagi.',
        'This e-mail belongs to a staff account. Sign in on the admin page.':
            'E-mel ini milik akaun kakitangan. Sila log masuk di halaman admin.',
        'This e-mail already has an account.': 'E-mel ini sudah mempunyai akaun.',
    } as Record<string, string>,
};

export type Text = typeof ms;

const en: Text = {
    ...ms,
    back: 'Back',
    signedInAs: 'Signed in as',
    signIn: 'Sign in',
    signOut: 'Sign out',
    deleteAccount: 'Delete account',
    deleteAccountAsk: 'Delete your account? This cannot be undone.',
    agreeBefore: 'To suggest or vote, please read and agree to the',
    terms: 'terms of use',
    agree: 'I agree',
    continueGoogle: 'Continue with Google',
    signingIn: 'Signing in…',
    signInNotReady: 'Sign-in is not set up yet.',
    googleNotLoaded: 'Google sign-in could not be loaded.',
    googleNotDone: 'Google sign-in was not completed.',
    keptBefore: 'We keep your name and e-mail address. Others see only a user name made from your name. See the',
    privacy: 'privacy policy',
    and: 'and the',
    server: {},
};

const texts: Record<Locale, Text> = { ms, en };

export const textFor = (locale: Locale | undefined) => texts[locale ?? 'ms'];

/** The page's words and its language. */
export function useText() {
    const { locale = 'ms' } = usePage().props as { locale?: Locale };

    return { text: textFor(locale), locale };
}
